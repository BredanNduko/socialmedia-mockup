package middleware

import (
	"database/sql"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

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
	`)
	if err != nil {
		t.Fatalf("Failed to create tables: %v", err)
	}

	return db
}

func TestAuthMiddleware(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	// Insert a test user
	_, err := db.Exec("INSERT INTO users (first_name, last_name, email, password) VALUES (?, ?, ?, ?)",
		"Test", "User", "test@example.com", "hashedpassword")
	if err != nil {
		t.Fatalf("Failed to insert test user: %v", err)
	}

	middleware := AuthMiddleware(db)

	signIn := func(userID int) string {
		w := httptest.NewRecorder()
		StartSession(w, httptest.NewRequest(http.MethodPost, "/login", nil), userID)
		return w.Result().Cookies()[0].Value
	}

	tests := []struct {
		name           string
		cookieValue    string
		expectedUserID int
		expectUser     bool
	}{
		{
			name:           "no cookie",
			cookieValue:    "",
			expectedUserID: 0,
			expectUser:     false,
		},
		{
			name:           "invalid cookie",
			cookieValue:    "invalid",
			expectedUserID: 0,
			expectUser:     false,
		},
		{
			name:           "valid cookie",
			cookieValue:    signIn(1),
			expectedUserID: 1,
			expectUser:     true,
		},
		{
			name:           "non-existent user",
			cookieValue:    signIn(999),
			expectedUserID: 0,
			expectUser:     false,
		},
		{
			name:           "a user number is not a session",
			cookieValue:    "1",
			expectedUserID: 0,
			expectUser:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			if tt.cookieValue != "" {
				req.AddCookie(&http.Cookie{
					Name:  "session",
					Value: tt.cookieValue,
				})
			}

			w := httptest.NewRecorder()
			nextCalled := false
			next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				nextCalled = true
				user := GetUserFromContext(r.Context())
				if tt.expectUser && user == nil {
					t.Errorf("Expected user in context, got nil")
				}
				if !tt.expectUser && user != nil {
					t.Errorf("Expected no user in context, got %v", user)
				}
			})

			middleware(next).ServeHTTP(w, req)

			if !nextCalled {
				t.Errorf("Next handler was not called")
			}
		})
	}
}

func TestFormatLastSeen(t *testing.T) {
	tests := []struct {
		name     string
		lastSeen time.Time
		expected string
	}{
		{
			name:     "active now",
			lastSeen: time.Now().Add(-30 * time.Second),
			expected: "Active now",
		},
		{
			name:     "active 5 mins ago",
			lastSeen: time.Now().Add(-5 * time.Minute),
			expected: "Active 5 mins ago",
		},
		{
			name:     "active 1 hour ago",
			lastSeen: time.Now().Add(-1 * time.Hour),
			expected: "Active 1 hour ago",
		},
		{
			name:     "active 3 hours ago",
			lastSeen: time.Now().Add(-3 * time.Hour),
			expected: "Active 3 hours ago",
		},
		{
			name:     "last seen yesterday",
			lastSeen: time.Now().Add(-25 * time.Hour),
			expected: "Last seen " + time.Now().Add(-25*time.Hour).Format("Jan 2, 2006"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := FormatLastSeen(tt.lastSeen)
			if result != tt.expected {
				t.Errorf("FormatLastSeen() = %v, want %v", result, tt.expected)
			}
		})
	}
}
