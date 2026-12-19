package main

import (
	"database/sql"
	"fmt"
	"os"

	_ "github.com/mattn/go-sqlite3"
)

func main() {
	db, err := sql.Open("sqlite3", os.Args[1])
	if err != nil {
		panic(err)
	}
	defer db.Close()
	res, err := db.Exec(`UPDATE config SET value = replace(value, 'http://127.0.0.1:52743/v1', 'http://10.16.129.14:52743/v1') WHERE key='jav_title_translation_profiles'`)
	if err != nil {
		panic(err)
	}
	n, _ := res.RowsAffected()
	var v string
	db.QueryRow(`SELECT value FROM config WHERE key='jav_title_translation_profiles'`).Scan(&v)
	fmt.Printf("updated=%d value=%s\n", n, v[:min(len(v), 110)])
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
