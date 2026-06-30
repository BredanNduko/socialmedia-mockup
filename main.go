package main

import (
	"database/sql"
	"forum/database"
	"forum/handlers"
	"forum/middleware"
	"forum/templates"
	"log"
	"net/http"
<<<<<<< HEAD
	
=======

	"github.com/joho/godotenv"
	_ "github.com/mattn/go-sqlite3"
>>>>>>> gavnyabera
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	database.InitSupabase()

	db, err := sql.Open("sqlite3", "./forum.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	// Create tables if they don't exist
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS users (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			first_name TEXT NOT NULL,
			last_name TEXT NOT NULL,
			email TEXT UNIQUE NOT NULL,
			password TEXT NOT NULL,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			last_seen DATETIME DEFAULT CURRENT_TIMESTAMP
		);
		CREATE TABLE IF NOT EXISTS categories (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT UNIQUE NOT NULL
		);
		CREATE TABLE IF NOT EXISTS posts (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			category_id INTEGER NOT NULL REFERENCES categories(id) ON DELETE CASCADE,
			title TEXT NOT NULL,
			content TEXT NOT NULL,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		);
		CREATE TABLE IF NOT EXISTS replies (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			post_id INTEGER NOT NULL REFERENCES posts(id) ON DELETE CASCADE,
			user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			content TEXT NOT NULL,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		);
		CREATE TABLE IF NOT EXISTS likes (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			post_id INTEGER NOT NULL REFERENCES posts(id) ON DELETE CASCADE,
			user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			UNIQUE(post_id, user_id)
		);
		CREATE TABLE IF NOT EXISTS reply_likes (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			reply_id INTEGER NOT NULL REFERENCES replies(id) ON DELETE CASCADE,
			user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			UNIQUE(reply_id, user_id)
		);
		INSERT OR IGNORE INTO categories (name) VALUES ('General'), ('Technology'), ('Sports'), ('Music'), ('Movies');
	`)
	if err != nil {
		log.Fatal(err)
	}

	// Migration: add last_seen column to existing users table if it doesn't exist
	_, err = db.Exec("ALTER TABLE users ADD COLUMN last_seen DATETIME DEFAULT CURRENT_TIMESTAMP")
	if err != nil {
		// Column already exists, ignore error
	}

	mux := http.NewServeMux()

	// Public routes
	mux.HandleFunc("/", handlers.HomeHandler(db))
	mux.HandleFunc("/login", handlers.LoginHandler(db))
	mux.HandleFunc("/register", handlers.RegisterHandler(db))
	mux.HandleFunc("/logout", handlers.LogoutHandler())
	mux.HandleFunc("/post/", handlers.PostHandler(db))

	// Protected routes
	mux.HandleFunc("/create-post", handlers.CreatePostHandler(db))
	mux.HandleFunc("/my-posts", handlers.MyPostsHandler(db))
	mux.HandleFunc("/liked-posts", handlers.LikedPostsHandler(db))
	mux.HandleFunc("/category/", handlers.CategoryHandler(db))

	// Static files
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	// 404 handler
	mux.HandleFunc("/404", func(w http.ResponseWriter, r *http.Request) {
		templates.Render(w, "404.html", nil)
	})

	// Apply middleware
	handler := middleware.AuthMiddleware(db)(mux)

	log.Println("Server running on :8080")
	err = http.ListenAndServe(":8080", handler)
	if err != nil {
		log.Fatal(err)
	}
}
