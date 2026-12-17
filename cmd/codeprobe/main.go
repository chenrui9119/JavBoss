package main

import (
	"bufio"
	"fmt"
	"os"

	"javboss/internal/util"
)

func main() {
	sc := bufio.NewScanner(os.Stdin)
	for sc.Scan() {
		n := sc.Text()
		if n == "" {
			continue
		}
		fmt.Printf("%s\t=>\t%v\n", n, util.ExtractCodeFromName(n))
	}
}
