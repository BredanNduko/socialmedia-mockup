package handlers

import (
	"database/sql"
	"net/http"
	"net/http/httptest"
	"testing"

	"golang.org/x/crypto/bcrypt"
	_ "github.com/mattn/go-sqlite3"
)

func setupTestDB(t *testing.T) *sql.DB {
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatalf("Failed to open test database: %v", err)
	}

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
		INSERT OR IGNORE INTO categories (name) VALUES ('General'), ('Technology'), ('Sports'), ('Music'), ('Movies');
	`)
	if err != nil {
		t.Fatalf("Failed to create tables: %v", err)
	}

	return db
}

func TestRegisterHandler(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	handler := RegisterHandler(db)

	tests := []struct {
		name           string
		method         string
		email          string
		password       string
		expectedStatus int
	}{
		{
			name:           "GET request returns form",
			method:         http.MethodGet,
			expectedStatus: http.StatusOK,
		},
		{
			name:           "POST with valid data",
			method:         http.MethodPost,
			email:          "test@example.com",
			password:       "password123",
			expectedStatus: http.StatusSeeOther,
		},
		{
			name:           "POST with empty fields",
			method:         http.MethodPost,
			email:          "",
			password:       "",
			expectedStatus: http.StatusOK,
		},
		{
			name:           "POST with duplicate email",
			method:         http.MethodPost,
			email:          "test@example.com",
			password:       "password123",
			expectedStatus: http.StatusOK,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, "/register", nil)
			if tt.method == http.MethodPost {
				req.PostForm = map[string][]string{
					"first_name": {"Test"},
					"last_name":  {"User"},
					"email":      {tt.email},
					"password":   {tt.password},
				}
			}
			w := httptest.NewRecorder()

			handler.ServeHTTP(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("Status = %v, want %v", w.Code, tt.expectedStatus)
			}
		})
	}
}

func TestLoginHandler(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	// First register a user
	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)
	db.Exec("INSERT INTO users (first_name, last_name, email, password) VALUES (?, ?, ?, ?)",
		"Test", "User", "test@example.com", string(hashedPassword))

	handler := LoginHandler(db)

	tests := []struct {
		name           string
		method         string
		email          string
		password       string
		expectedStatus int
		expectCookie   bool
	}{
		{
			name:           "GET request returns form",
			method:         http.MethodGet,
			expectedStatus: http.StatusOK,
		},
		{
			name:           "POST with valid credentials",
			method:         http.MethodPost,
			email:          "test@example.com",
			password:       "password123",
			expectedStatus: http.StatusSeeOther,
			expectCookie:   true,
		},
		{
			name:           "POST with wrong password",
			method:         http.MethodPost,
			email:          "test@example.com",
			password:       "wrongpassword",
			expectedStatus: http.StatusOK,
			expectCookie:   false,
		},
		{
			name:           "POST with empty fields",
			method:         http.MethodPost,
			email:          "",
			password:       "",
			expectedStatus: http.StatusOK,
			expectCookie:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, "/login", nil)
			if tt.method == http.MethodPost {
				req.PostForm = map[string][]string{
					"email":    {tt.email},
					"password": {tt.password},
				}
			}
			w := httptest.NewRecorder()

			handler.ServeHTTP(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("Status = %v, want %v", w.Code, tt.expectedStatus)
			}

			cookies := w.Result().Cookies()
			foundCookie := false
			for _, cookie := range cookies {
				if cookie.Name == "user_id" {
					foundCookie = true
					break
				}
			}

			if foundCookie != tt.expectCookie {
				t.Errorf("Cookie found = %v, want %v", foundCookie, tt.expectCookie)
			}
		})
	}
}
