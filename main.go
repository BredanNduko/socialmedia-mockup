package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"
	"time"

	"forum/app"

	_ "github.com/mattn/go-sqlite3"
)

func main() {
	db, err := sql.Open("sqlite3", "file:forum.db?_foreign_keys=on&_busy_timeout=5000&_journal_mode=WAL")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	site, err := app.New(db)
	if err != nil {
		log.Fatal(err)
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	server := &http.Server{Addr: ":" + port, Handler: site, ReadHeaderTimeout: 10 * time.Second}
	log.Println("Forum running on http://localhost:" + port)
	log.Fatal(server.ListenAndServe())
}
