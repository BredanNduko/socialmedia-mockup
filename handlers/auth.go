package handlers

import (
	"database/sql"
	"net/http"
	"net/url"
	"strings"
	"sync"

	"forum/middleware"
	"forum/templates"

	"golang.org/x/crypto/bcrypt"
)

func loginAddress(back string) string {
	return "/login?next=" + url.QueryEscape(back)
}

// nextPage is where to go after signing in. Only addresses on this site are allowed, so a link
// can't use the login page to send someone to another one.
func nextPage(r *http.Request) string {
	next := r.FormValue("next")
	if !strings.HasPrefix(next, "/") || strings.HasPrefix(next, "//") || strings.ContainsAny(next, "\\\r\n\t") {
		return "/"
	}
	return next
}

func cleanEmail(r *http.Request) string {
	return strings.ToLower(strings.TrimSpace(r.FormValue("email")))
}

func RegisterHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		data := page{"Next": nextPage(r)}
		if r.Method != http.MethodPost {
			templates.Render(w, "register.html", data)
			return
		}

		firstName, lastName := strings.TrimSpace(r.FormValue("first_name")), strings.TrimSpace(r.FormValue("last_name"))
		email, password := cleanEmail(r), r.FormValue("password")
		data["FirstName"], data["LastName"], data["Email"] = firstName, lastName, email
		fail := func(message string) {
			data["Error"] = message
			templates.Render(w, "register.html", data)
		}

		switch {
		case firstName == "" || lastName == "" || email == "" || password == "":
			fail("Fill in every field.")
			return
		case !strings.Contains(email, "@"):
			fail("That email address is missing an @.")
			return
		case len(password) < 6:
			fail("Use a password of at least 6 characters.")
			return
		case len(password) > 72: // the most bcrypt can take
			fail("Use a shorter password, up to 72 characters.")
			return
		}

		var taken bool
		if err := db.QueryRow("SELECT EXISTS (SELECT 1 FROM users WHERE lower(email) = ?)", email).Scan(&taken); err != nil {
			serverError(w, err)
			return
		}
		if taken {
			fail("There is already an account with that email. Log in instead.")
			return
		}

		hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
		if err != nil {
			serverError(w, err)
			return
		}
		result, err := db.Exec("INSERT INTO users (first_name, last_name, email, password) VALUES (?, ?, ?, ?)",
			firstName, lastName, email, string(hash))
		if err != nil {
			serverError(w, err)
			return
		}
		id, err := result.LastInsertId()
		if err != nil {
			serverError(w, err)
			return
		}
		middleware.StartSession(w, r, int(id))
		http.Redirect(w, r, nextPage(r), http.StatusSeeOther)
	}
}

// noAccount is compared when the email is unknown, so both kinds of failure take as long.
var noAccount = sync.OnceValue(func() string {
	hash, _ := bcrypt.GenerateFromPassword([]byte("no account uses this"), bcrypt.DefaultCost)
	return string(hash)
})

func LoginHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		data := page{"Next": nextPage(r)}
		if r.Method != http.MethodPost {
			templates.Render(w, "login.html", data)
			return
		}

		email := cleanEmail(r)
		id, hash := 0, noAccount()
		err := db.QueryRow("SELECT id, password FROM users WHERE lower(email) = ?", email).Scan(&id, &hash)
		if err != nil && err != sql.ErrNoRows {
			serverError(w, err)
			return
		}
		if bcrypt.CompareHashAndPassword([]byte(hash), []byte(r.FormValue("password"))) != nil || id == 0 {
			data["Email"], data["Error"] = email, "Wrong email or password."
			templates.Render(w, "login.html", data)
			return
		}
		middleware.StartSession(w, r, id)
		http.Redirect(w, r, nextPage(r), http.StatusSeeOther)
	}
}

func LogoutHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		middleware.EndSession(w, r)
		http.Redirect(w, r, "/", http.StatusSeeOther)
	}
}
