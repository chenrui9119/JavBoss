package enrichment

import (
	"context"
	"errors"
	"math/rand"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"javboss/internal/common/logging"
	"javboss/internal/db"
	"javboss/internal/jav/scrape"
	"javboss/internal/jav/scrape/metadata"
	"javboss/internal/jav/translation"
	"javboss/internal/util"
)

// StartIdolProfileEnrichment periodically fills missing JAV idol profile fields.
func StartIdolProfileEnrichment(ctx context.Context, interval time.Duration) {
	startPeriodicJob(ctx, interval, "idol profile", EnrichIdolProfiles)
}

// EnrichIdolProfiles fills missing profile fields on jav_idol rows.
// For each idol, it tries to find a solo work code, queries AV Wiki, JavDatabase, and JavModel
// concurrently, merges details in that priority order, normalizes Chinese names, and writes the
// completed profile fields back to the database.
func EnrichIdolProfiles(ctx context.Context) error {
	idols, err := db.Default().ListIdolsMissingProfile(ctx)
	if err != nil {
		return err
	}
	rand.New(rand.NewSource(time.Now().UnixNano())).Shuffle(len(idols), func(i, j int) {
		idols[i], idols[j] = idols[j], idols[i]
	})
	logging.Info("found %d idols missing profile info", len(idols))
	// Budget per tick: translations are cheap (local LLM) while the rest of the
	// tick is bounded by network lookups, so a large budget keeps the backlog
	// shrinking without noticeably extending the tick.
	llmBudget := 250
	for _, idol := range idols {
		if err := ctx.Err(); err != nil {
			return err
		}
		names := idolLookupNames(idol.Name, idol.Aliases)
		var (
			javDatabaseInfo *scrape.ActressInfo
			avWikiInfo      *scrape.ActressInfo
			javModelInfo    *scrape.ActressInfo
			code            string
		)
		code, err = db.Default().FindIdolSoloCode(ctx, idol.ID)
		if err != nil {
			logging.Error("find solo code failed idol=%s err=%v", idol.Name, err)
		}

		var javDatabaseLookup idolActressLookup
		if code != "" {
			javDatabaseLookup = func() (*scrape.ActressInfo, error) {
				return scrape.LookupActressByCode(ctx, code, scrape.ProviderJavDatabase)
			}
		}

		lookupByName := func(provider scrape.Provider) idolActressLookup {
			return func() (*scrape.ActressInfo, error) {
				for _, name := range names {
					info, err := scrape.LookupActressByJapaneseName(ctx, name, provider)
					if !errors.Is(err, scrape.ErrNotFound) {
						return info, err
					}
				}
				return nil, scrape.ErrNotFound
			}
		}
		lookupResults := lookupActressProfilesConcurrently(lookupByName(scrape.ProviderAVWiki), javDatabaseLookup, lookupByName(scrape.ProviderJavModel))
		avWikiInfo = lookupResults[0].info
		javDatabaseInfo = lookupResults[1].info
		javModelInfo = lookupResults[2].info
		if lookupErr := lookupResults[0].err; lookupErr != nil && !errors.Is(lookupErr, scrape.ErrNotFound) {
			logging.Error("lookup actress (avwiki) failed idol=%d name=%s err=%v", idol.ID, idol.Name, lookupErr)
		}
		if lookupErr := lookupResults[1].err; lookupErr != nil && !errors.Is(lookupErr, scrape.ErrNotFound) {
			logging.Error("lookup actress (javdatabase) failed idol=%s code=%s err=%v", idol.Name, code, lookupErr)
		}
		if lookupErr := lookupResults[2].err; lookupErr != nil && !errors.Is(lookupErr, scrape.ErrNotFound) {
			logging.Error("lookup actress (javmodel) failed idol=%d name=%s err=%v", idol.ID, idol.Name, lookupErr)
		}

		info := mergeActressInfosByPriority(avWikiInfo, javDatabaseInfo, javModelInfo)
		if info == nil {
			info = &metadata.ActressInfo{}
		}
		if info.ChineseName != "" {
			info.ChineseName = util.SimplifyChineseName(info.ChineseName)
		}
		// Only spend an LLM call when the database itself still lacks a
		// Chinese name; idols re-listed for other missing fields keep theirs.
		if info.ChineseName == "" && idol.ChineseName == "" {
			// Providers have no Chinese name for this idol. Settle the field
			// locally first (simplification), then LLM only for kana names;
			// writing any settled value stops the per-tick retry loop.
			settle := func(zh, source string) {
				if _, uerr := db.Default().UpdateIdolProfile(ctx, idol.ID, &metadata.ActressInfo{ChineseName: zh}); uerr != nil {
					logging.Error("idol name update failed (%s) idol=%d err=%v", source, idol.ID, uerr)
					return
				}
				logging.Info("idol name settled (%s) idol=%d %s -> %s", source, idol.ID, idol.Name, zh)
			}
			if simp := util.SimplifyChineseName(idol.Name); simp != idol.Name {
				settle(simp, "simplify")
			} else if containsKana(idol.Name) {
				if llmBudget > 0 {
					llmBudget--
					if zh, terr := translateIdolNameZh(ctx, idol.Name); terr == nil && zh != "" {
						settle(zh, "llm")
					}
				}
			} else {
				settle(idol.Name, "settle")
			}
		}
		updated, err := db.Default().UpdateIdolProfile(ctx, idol.ID, info)
		if err != nil {
			logging.Error("update idol profile failed idol=%d name=%s err=%v", idol.ID, idol.Name, err)
			continue
		}
		if updated {
			logging.Info("idol profile updated idol=%d name=%s code=%s", idol.ID, idol.Name, code)
		}
	}
	return nil
}

// Prefer Japanese script when the primary name is romanized.
func idolLookupNames(name string, aliases []string) []string {
	var preferred, other []string
	for _, n := range append([]string{name}, aliases...) {
		n = strings.TrimSpace(n)
		if n == "" {
			continue
		}
		if strings.IndexFunc(n, func(r rune) bool { return unicode.In(r, unicode.Hiragana, unicode.Katakana, unicode.Han) }) >= 0 {
			preferred = append(preferred, n)
		} else {
			other = append(other, n)
		}
	}
	return append(preferred, other...)
}

const idolNameTranslatePrompt = "You are a JAV actress name converter. Convert the Japanese actress name below into its commonly used Simplified Chinese form: simplify kanji and transliterate kana into common kanji readings. Reply with ONLY the Chinese name, no explanation. If no common Chinese form exists, reply with the original name."

// translateIdolNameZh asks the configured LLM translation provider for a
// Simplified Chinese name; empty result means "no better name known".
func translateIdolNameZh(ctx context.Context, name string) (string, error) {
	cfg, err := db.Default().ListConfig(ctx)
	if err != nil {
		return "", err
	}
	out, err := translation.Translate(ctx, translation.ActiveProvider(cfg), translation.ActiveProfile(cfg), idolNameTranslatePrompt, name, nil)
	if err != nil {
		return "", err
	}
	out = strings.TrimSpace(strings.SplitN(out, "\n", 2)[0])
	out = strings.Trim(out, "\"「」『』。*` ")
	// Reject model garbage: arrows/annotations, mojibake, absurd length.
	if out == "" ||
		strings.ContainsAny(out, "→<-|") || utf8.RuneCountInString(out) > 24 ||
		strings.ContainsRune(out, utf8.RuneError) {
		return "", nil
	}
	return util.SimplifyChineseName(out), nil
}

// containsKana reports whether the name contains hiragana or katakana, i.e.
// needs transliteration rather than plain simplification.
func containsKana(s string) bool {
	for _, r := range s {
		if (r >= 0x3040 && r <= 0x309F) || (r >= 0x30A0 && r <= 0x30FF) {
			return true
		}
	}
	return false
}
