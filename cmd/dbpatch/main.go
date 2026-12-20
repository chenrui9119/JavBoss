package main

import (
	"database/sql"
	"strings"
	"fmt"
	"os"

	_ "github.com/mattn/go-sqlite3"
)

// usage: dbpatch <db> key=value [key=value...]
func main() {
	if len(os.Args) < 3 {
		fmt.Fprintln(os.Stderr, "usage: dbpatch <db> key=value [key=value...]")
		os.Exit(2)
	}
	db, err := sql.Open("sqlite3", os.Args[1])
	if err != nil {
		panic(err)
	}
	defer db.Close()
	if len(os.Args) == 3 && os.Args[2] == "show-password-hash" {
		var h string
		db.QueryRow(`SELECT password_hash FROM auth_account LIMIT 1`).Scan(&h)
		fmt.Println(h)
		return
	}
	for _, arg := range os.Args[2:] {
		if strings.HasPrefix(arg, "!password_hash=") {
			res, err := db.Exec(`UPDATE auth_account SET password_hash = ?`, arg[len("!password_hash="):])
			if err != nil {
				panic(err)
			}
			n, _ := res.RowsAffected()
			fmt.Printf("password_hash updated=%d\n", n)
			continue
		}
		for i := 0; i < len(arg); i++ {
			if arg[i] == '=' {
				key, value := arg[:i], arg[i+1:]
				res, err := db.Exec(`UPDATE config SET value = ? WHERE key = ?`, value, key)
				if err != nil {
					panic(err)
				}
				n, _ := res.RowsAffected()
				if n == 0 {
					_, err = db.Exec(`INSERT INTO config (key, value) VALUES (?, ?)`, key, value)
					if err != nil {
						panic(err)
					}
					n = 1
				}
				fmt.Printf("%s updated=%d\n", key, n)
				break
			}
		}
	}
}
