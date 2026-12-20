package main

import (
	"fmt"
	"golang.org/x/crypto/bcrypt"
)

func main() {
	h, _ := bcrypt.GenerateFromPassword([]byte("scan-tmp-2026"), 10)
	fmt.Println(string(h))
}
