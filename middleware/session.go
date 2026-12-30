package middleware

import (
	"crypto/rand"
	"net/http"
	"sync"
	"time"
)

const (
	sessionCookie = "session"
	sessionLength = 24 * time.Hour
)

type session struct {
	userID  int
	expires time.Time
}

// sessions maps a random code to the person who signed in with it. The cookie only holds the
// code, so nobody can become someone else by editing it. Restarting the server signs everyone out.
var (
	sessions   = make(map[string]session)
	sessionsMu sync.Mutex
)

// StartSession signs the user in on this browser.
func StartSession(w http.ResponseWriter, r *http.Request, userID int) {
	code := rand.Text()
	expires := time.Now().Add(sessionLength)

	sessionsMu.Lock()
	for old, s := range sessions {
		if time.Now().After(s.expires) {
			delete(sessions, old)
		}
	}
	sessions[code] = session{userID, expires}
	sessionsMu.Unlock()

	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    code,
		Expires:  expires,
		Path:     "/",
		HttpOnly: true,
		Secure:   r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https",
		SameSite: http.SameSiteLaxMode,
	})
}

// EndSession signs the user out, here and for anyone holding a copy of the cookie.
func EndSession(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(sessionCookie); err == nil {
		sessionsMu.Lock()
		delete(sessions, cookie.Value)
		sessionsMu.Unlock()
	}
	http.SetCookie(w, &http.Cookie{Name: sessionCookie, Path: "/", MaxAge: -1, HttpOnly: true})
}

func signedInUser(r *http.Request) (int, bool) {
	cookie, err := r.Cookie(sessionCookie)
	if err != nil {
		return 0, false
	}
	sessionsMu.Lock()
	defer sessionsMu.Unlock()
	s, ok := sessions[cookie.Value]
	return s.userID, ok && time.Now().Before(s.expires)
}
