package models

import (
	"encoding/json"
	"fmt"
)

// CensorState classifies a JAV release:
//
//	0 = censored (mosaic intact)
//	1 = uncensored (native, e.g. n-codes or decensored originals)
//	2 = decrypted (mosaic removed from a censored original, a.k.a. 破解)
type CensorState int8

const (
	CensorCensored   CensorState = 0
	CensorUncensored CensorState = 1
	CensorDecrypted  CensorState = 2
)

// Valid reports whether the value is one of the three known states.
func (s CensorState) Valid() bool { return s >= CensorCensored && s <= CensorDecrypted }

// UncensoredLike reports whether the release shows no mosaic, whether
// natively (1) or after decryption (2).
func (s CensorState) UncensoredLike() bool { return s == CensorUncensored || s == CensorDecrypted }

func (s CensorState) String() string {
	switch s {
	case CensorCensored:
		return "censored"
	case CensorUncensored:
		return "uncensored"
	case CensorDecrypted:
		return "decrypted"
	}
	return fmt.Sprintf("unknown(%d)", int8(s))
}

// CensorFromBool maps a scrape-source boolean onto a state pointer; sources
// only ever report censored or uncensored.
func CensorFromBool(b bool) *CensorState {
	v := CensorCensored
	if b {
		v = CensorUncensored
	}
	return &v
}

// CensorFromBoolPtr preserves an unknown classification from sources that
// report a nil pointer instead of a boolean.
func CensorFromBoolPtr(b *bool) *CensorState {
	if b == nil {
		return nil
	}
	return CensorFromBool(*b)
}

func (s CensorState) MarshalJSON() ([]byte, error) {
	return []byte(fmt.Sprintf("%d", int8(s))), nil
}

// UnmarshalJSON accepts the numeric states plus legacy booleans so old
// clients and request bodies keep working during the transition.
func (s *CensorState) UnmarshalJSON(data []byte) error {
	var v any
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}
	switch t := v.(type) {
	case bool:
		if t {
			*s = CensorUncensored
		} else {
			*s = CensorCensored
		}
		return nil
	case float64:
		if t == float64(int(t)) && t >= 0 && t <= 2 {
			*s = CensorState(t)
			return nil
		}
	}
	return fmt.Errorf("invalid censor state %s", data)
}
