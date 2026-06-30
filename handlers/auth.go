package middleware

import (
	"context"
	"database/sql"
	"forum/models"
	"net/http"
	"strconv"
	"time"
)

type contextKey string

const userKey contextKey = "user"

func AuthMiddleware(db *sql.DB) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			cookie, err := r.Cookie("user_id")
			if err != nil {
				next.ServeHTTP(w, r)
				return
			}

			userID, err := strconv.Atoi(cookie.Value)
			if err != nil {
				next.ServeHTTP(w, r)
				return
			}

			var user models.User
			err = db.QueryRow("SELECT id, first_name, last_name, email, last_seen FROM users WHERE id = ?", userID).
				Scan(&user.ID, &user.FirstName, &user.LastName, &user.Email, &user.LastSeen)
			if err != nil {
				// Fallback for databases without last_seen column
				err = db.QueryRow("SELECT id, first_name, last_name, email FROM users WHERE id = ?", userID).
					Scan(&user.ID, &user.FirstName, &user.LastName, &user.Email)
				if err != nil {
					next.ServeHTTP(w, r)
					return
				}
			}

			// Update last_seen
			_, _ = db.Exec("UPDATE users SET last_seen = ? WHERE id = ?", time.Now(), userID)

			ctx := context.WithValue(r.Context(), userKey, &user)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func GetUserFromContext(ctx context.Context) *models.User {
	if user, ok := ctx.Value(userKey).(*models.User); ok {
		return user
	}
	return nil
}

func FormatLastSeen(lastSeen time.Time) string {
	now := time.Now()
	diff := now.Sub(lastSeen)

	if diff < time.Minute {
		return "Active now"
	}
	if diff < time.Hour {
		minutes := int(diff.Minutes())
		if minutes == 1 {
			return "Active 1 min ago"
		}
		return "Active " + strconv.Itoa(minutes) + " mins ago"
	}
	if diff < 24*time.Hour {
		hours := int(diff.Hours())
		if hours == 1 {
			return "Active 1 hour ago"
		}
		return "Active " + strconv.Itoa(hours) + " hours ago"
	}
	return "Last seen " + lastSeen.Format("Jan 2, 2006")
}
