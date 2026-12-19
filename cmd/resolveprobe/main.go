package main

import (
	"context"
	"fmt"
	"os"

	"javboss/internal/jav/scrape"
	"javboss/internal/util"
)

func main() {
	for _, code := range os.Args[1:] {
		info, err := scrape.ResolveJavByCodes(context.Background(), util.JavCodeCandidates{Censored: []string{code}})
		if err != nil {
			fmt.Printf("%-14s ERR %v\n", code, err)
			continue
		}
		if info == nil {
			fmt.Printf("%-14s nil(not found)\n", code)
			continue
		}
		fmt.Printf("%-14s HIT provider=%v title=%v unc=%v\n", code, info.Provider, info.Title, info.IsUncensored)
	}
}
