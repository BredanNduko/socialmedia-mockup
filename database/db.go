package database

import (
	"database/sql"
	"log"

	_ "github.com/mattn/go-sqlite3"
)

var DB *sql.DB

func InitDB() {

	var err error

	DB, err = sql.Open("sqlite3", "./forum.db")

	if err != nil {
		log.Fatal(err)
	}

	createUsersTable()
}

func createUsersTable() {

	query := `
	CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		first_name TEXT,
		last_name TEXT,
		email TEXT UNIQUE,
		password TEXT
	);`

	_, err := DB.Exec(query)

	if err != nil {
		log.Fatal(err)
	}
}