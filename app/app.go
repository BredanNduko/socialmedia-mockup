// Package app puts the forum together: its tables, its pages and who is signed in.
// Both the server (main.go) and the browser demo (cmd/web) use it.
package app

import (
	"database/sql"
	"net/http"

	"forum/handlers"
	"forum/middleware"
	"forum/static"
)

const schema = `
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
	CREATE INDEX IF NOT EXISTS replies_by_post ON replies(post_id);
	INSERT OR IGNORE INTO categories (name) VALUES ('General'), ('Technology'), ('Sports'), ('Music'), ('Movies');
`

// New creates any missing tables and returns the whole site.
func New(db *sql.DB) (http.Handler, error) {
	if _, err := db.Exec(schema); err != nil {
		return nil, err
	}
	// Databases from before last_seen existed. This fails when the column is already there.
	_, _ = db.Exec("ALTER TABLE users ADD COLUMN last_seen DATETIME")

	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", handlers.HomeHandler(db))
	mux.HandleFunc("GET /category/{name}", handlers.CategoryHandler(db))
	mux.HandleFunc("GET /post/{id}", handlers.PostHandler(db))
	mux.HandleFunc("POST /post/{id}/reply", handlers.ReplyHandler(db))
	mux.HandleFunc("POST /post/{id}/like", handlers.LikePostHandler(db))
	mux.HandleFunc("POST /reply/{id}/like", handlers.LikeReplyHandler(db))
	mux.HandleFunc("/create-post", handlers.CreatePostHandler(db))
	mux.HandleFunc("GET /my-posts", handlers.MyPostsHandler(db))
	mux.HandleFunc("GET /liked-posts", handlers.LikedPostsHandler(db))
	mux.HandleFunc("/login", handlers.LoginHandler(db))
	mux.HandleFunc("/register", handlers.RegisterHandler(db))
	mux.HandleFunc("POST /logout", handlers.LogoutHandler())
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServerFS(static.Files)))
	mux.HandleFunc("/", handlers.NotFound)

	return middleware.AuthMiddleware(db)(mux), nil
}
