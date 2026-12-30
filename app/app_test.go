package app

import (
	"database/sql"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"

	_ "github.com/mattn/go-sqlite3"
)

// browser is a visitor with their own cookies.
type browser struct {
	t    *testing.T
	site string
	http.Client
}

func open(t *testing.T) (string, *sql.DB) {
	t.Helper()
	db, err := sql.Open("sqlite3", "file:"+filepath.Join(t.TempDir(), "forum.db")+"?_foreign_keys=on&_busy_timeout=5000")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	site, err := New(db)
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(site)
	t.Cleanup(server.Close)
	return server.URL, db
}

func visitor(t *testing.T, site string) *browser {
	jar, _ := cookiejar.New(nil)
	return &browser{t, site, http.Client{Jar: jar}}
}

func (b *browser) read(res *http.Response, err error) (int, string, string) {
	b.t.Helper()
	if err != nil {
		b.t.Fatal(err)
	}
	defer res.Body.Close()
	body, _ := io.ReadAll(res.Body)
	return res.StatusCode, res.Request.URL.RequestURI(), string(body)
}

func (b *browser) get(path string) (int, string, string) {
	b.t.Helper()
	return b.read(b.Get(b.site + path))
}

func (b *browser) send(path string, fields ...string) (int, string, string) {
	b.t.Helper()
	form := url.Values{}
	for i := 0; i < len(fields); i += 2 {
		form.Set(fields[i], fields[i+1])
	}
	return b.read(b.PostForm(b.site+path, form))
}

func (b *browser) like(path string) (int, string) {
	b.t.Helper()
	req, _ := http.NewRequest(http.MethodPost, b.site+path, nil)
	req.Header.Set("Accept", "application/json")
	status, _, body := b.read(b.Do(req))
	return status, strings.TrimSpace(body)
}

func member(t *testing.T, site, name string) *browser {
	t.Helper()
	b := visitor(t, site)
	if _, at, body := b.send("/register", "first_name", name, "last_name", "Test", "email", name+"@example.com", "password", "forum-pass"); at != "/" || !strings.Contains(body, "Log out "+name) {
		t.Fatalf("%s should be signed in on the front page, got %s", name, at)
	}
	return b
}

func want(t *testing.T, body string, parts ...string) {
	t.Helper()
	for _, part := range parts {
		if !strings.Contains(body, part) {
			t.Errorf("the page should contain %q", part)
		}
	}
}

func TestPostReplyAndLike(t *testing.T) {
	site, _ := open(t)
	ada, ben := member(t, site, "Ada"), member(t, site, "Ben")

	_, at, body := ada.send("/create-post", "title", "Five-a-side on Saturday", "category_id", "3", "content", "We need two more <b>players</b>.")
	if at != "/post/1" {
		t.Fatalf("a new post should open, got %s", at)
	}
	want(t, body, "Five-a-side on Saturday", "&lt;b&gt;players&lt;/b&gt;", `data-category="Sports"`, "No replies yet")

	_, at, body = ben.send("/post/1/reply", "content", "I’m in.")
	if at != "/post/1" {
		t.Errorf("a reply should lead back to the post, got %s", at)
	}
	want(t, body, "I’m in.", "1 reply")

	for _, path := range []string{"/post/1/like", "/reply/1/like"} {
		for _, expected := range []string{`{"like_count":1,"liked":true}`, `{"like_count":0,"liked":false}`, `{"like_count":1,"liked":true}`} {
			if status, answer := ben.like(path); status != 200 || answer != expected {
				t.Errorf("%s: got %d %s, want %s", path, status, answer, expected)
			}
		}
	}
	if _, answer := ada.like("/reply/1/like"); answer != `{"like_count":2,"liked":true}` {
		t.Errorf("two people like the reply, got %s", answer)
	}
	if _, at, _ := ada.send("/reply/1/like"); at != "/post/1" {
		t.Errorf("without JavaScript a like should lead back to the post, got %s", at)
	}

	_, _, body = ben.get("/liked-posts")
	want(t, body, "Five-a-side on Saturday", "one is yours")
	_, _, body = ada.get("/liked-posts")
	want(t, body, "Posts you like are kept here.")
	_, _, body = ada.get("/my-posts")
	want(t, body, "Five-a-side on Saturday")
	_, _, body = ada.get("/category/Sports")
	want(t, body, "Five-a-side on Saturday")
	_, _, body = ada.get("/category/Music")
	want(t, body, "Nothing in Music yet", "/create-post?category=Music")
}

func TestVisitorsMustLogIn(t *testing.T) {
	site, _ := open(t)
	member(t, site, "Ada").send("/create-post", "title", "Hello", "category_id", "1", "content", "A first post to read.")

	guest := visitor(t, site)
	for _, path := range []string{"/create-post", "/my-posts", "/liked-posts"} {
		if _, at, _ := guest.get(path); at != "/login?next="+url.QueryEscape(path) {
			t.Errorf("%s should ask for a login, got %s", path, at)
		}
	}
	if status, answer := guest.like("/post/1/like"); status != 401 || !strings.Contains(answer, "/login?next=") {
		t.Errorf("a guest can't like, got %d %s", status, answer)
	}
	if _, at, _ := guest.send("/post/1/reply", "content", "Hi"); !strings.HasPrefix(at, "/login") {
		t.Errorf("a guest can't reply, got %s", at)
	}
	if _, at, _ := guest.send("/login", "email", " ADA@example.com", "password", "forum-pass", "next", "/post/1"); at != "/post/1" {
		t.Errorf("login should lead back to the post, got %s", at)
	}
	if _, _, body := guest.send("/logout"); strings.Contains(body, "Log out") {
		t.Error("still signed in after logging out")
	}
}

func TestLoginStaysOnThisSite(t *testing.T) {
	site, _ := open(t)
	member(t, site, "Ada")
	for _, next := range []string{"https://example.org", "//example.org", "/\\example.org", "/\t/example.org", ""} {
		b := visitor(t, site)
		if _, at, body := b.send("/login", "email", "ada@example.com", "password", "forum-pass", "next", next); at != "/" || !strings.Contains(body, "Log out Ada") {
			t.Errorf("next=%q led to %s", next, at)
		}
	}
}

func TestMistakesKeepWhatWasWritten(t *testing.T) {
	site, _ := open(t)
	ada := member(t, site, "Ada")

	_, _, body := ada.send("/create-post", "title", "A fine title", "category_id", "4", "content", "short")
	want(t, body, "Write at least 10 characters", `value="A fine title"`, ">short</textarea>", `<option value="4" selected>`)
	_, _, body = ada.send("/create-post", "title", "A fine title", "category_id", "99", "content", "Long enough to post.")
	want(t, body, "Choose a category.")

	guest := visitor(t, site)
	_, _, body = guest.send("/register", "first_name", "Ada", "last_name", "Again", "email", "Ada@Example.com", "password", "forum-pass")
	want(t, body, "already an account", `value="Again"`)
	_, _, body = guest.send("/register", "first_name", "Cy", "last_name", "T", "email", "cy@example.com", "password", strings.Repeat("a", 73))
	want(t, body, "shorter password")
	_, _, body = guest.send("/login", "email", "nobody@example.com", "password", "forum-pass")
	want(t, body, "Wrong email or password.", `value="nobody@example.com"`)
}

func TestUnknownAddresses(t *testing.T) {
	site, _ := open(t)
	ada := member(t, site, "Ada")
	for _, path := range []string{"/nothing", "/post/99", "/post/abc", "/category/Cooking", "/reply/1"} {
		status, _, body := ada.get(path)
		if status != 404 {
			t.Errorf("%s gave %d", path, status)
		}
		want(t, body, "Page not found", "Log out Ada")
	}
	for _, path := range []string{"/post/99/like", "/reply/99/like"} {
		if status, _ := ada.like(path); status != 404 {
			t.Errorf("liking %s gave %d", path, status)
		}
	}
	if status, _, _ := ada.send("/post/99/reply", "content", "Hello?"); status != 404 {
		t.Errorf("replying to a missing post gave %d", status)
	}
}

func TestOldDatabase(t *testing.T) {
	db, err := sql.Open("sqlite3", "file:"+filepath.Join(t.TempDir(), "old.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`
		CREATE TABLE users (id INTEGER PRIMARY KEY AUTOINCREMENT, first_name TEXT NOT NULL, last_name TEXT NOT NULL,
			email TEXT UNIQUE NOT NULL, password TEXT NOT NULL, created_at DATETIME DEFAULT CURRENT_TIMESTAMP);
		INSERT INTO users (first_name, last_name, email, password) VALUES ('Old', 'Member', 'old@example.com', 'x');`); err != nil {
		t.Fatal(err)
	}
	site, err := New(db)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec("INSERT INTO posts (user_id, category_id, title, content) VALUES (1, 1, 'From before', 'Written long ago.')"); err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	site.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/post/1", nil))
	want(t, w.Body.String(), "From before", "Old Member")
	if strings.Contains(w.Body.String(), "0001") {
		t.Error("a member who was never seen should have no date")
	}
}
