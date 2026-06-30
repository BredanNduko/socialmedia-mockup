package handlers

import (
	"database/sql"
	"fmt"
	"forum/models"
	"forum/templates"
	"net/http"
	"time"

	"golang.org/x/crypto/bcrypt"
)

func RegisterHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			templates.Render(w, "register.html", nil)
			return
		}

		if r.Method == http.MethodPost {
			firstName := r.FormValue("first_name")
			lastName := r.FormValue("last_name")
			email := r.FormValue("email")
			password := r.FormValue("password")

			// Server-side validation
			if firstName == "" || lastName == "" || email == "" || password == "" {
				templates.Render(w, "register.html", map[string]interface{}{"Error": "All fields are required"})
				return
			}

			if len(password) < 6 {
				templates.Render(w, "register.html", map[string]interface{}{"Error": "Password must be at least 6 characters"})
				return
			}

			hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
			if err != nil {
				templates.Render(w, "register.html", map[string]interface{}{"Error": "Failed to hash password"})
				return
			}

			_, err = db.Exec("INSERT INTO users (first_name, last_name, email, password) VALUES (?, ?, ?, ?)",
				firstName, lastName, email, string(hashedPassword))
			if err != nil {
				templates.Render(w, "register.html", map[string]interface{}{"Error": "Email already exists"})
				return
			}

			http.Redirect(w, r, "/login", http.StatusSeeOther)
		}
	}
}

func LoginHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			templates.Render(w, "login.html", nil)
			return
		}

		if r.Method == http.MethodPost {
			email := r.FormValue("email")
			password := r.FormValue("password")

			// Server-side validation
			if email == "" || password == "" {
				templates.Render(w, "login.html", map[string]interface{}{"Error": "Email and password are required"})
				return
			}

			var user models.User
			err := db.QueryRow("SELECT id, first_name, last_name, email, password FROM users WHERE email = ?", email).
				Scan(&user.ID, &user.FirstName, &user.LastName, &user.Email, &user.Password)
			if err != nil {
				templates.Render(w, "login.html", map[string]interface{}{"Error": "Invalid email or password"})
				return
			}

			err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
			if err != nil {
				templates.Render(w, "login.html", map[string]interface{}{"Error": "Invalid email or password"})
				return
			}

			http.SetCookie(w, &http.Cookie{
				Name:    "user_id",
				Value:   fmt.Sprintf("%d", user.ID),
				Expires: time.Now().Add(24 * time.Hour),
				Path:    "/",
			})

			http.Redirect(w, r, "/", http.StatusSeeOther)
		}
	}
}

func LogoutHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		http.SetCookie(w, &http.Cookie{
			Name:    "user_id",
			Value:   "",
			Expires: time.Now().Add(-1 * time.Hour),
			Path:    "/",
		})
		http.Redirect(w, r, "/", http.StatusSeeOther)
	}
}
