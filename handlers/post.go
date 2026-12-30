package handlers

import (
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"forum/middleware"
	"forum/models"
	"forum/templates"
)

type page = map[string]any

func getCurrentUser(r *http.Request) *models.User {
	return middleware.GetUserFromContext(r.Context())
}

// userID is 0 for a visitor who isn't signed in. No account has that number.
func userID(r *http.Request) int {
	if user := getCurrentUser(r); user != nil {
		return user.ID
	}
	return 0
}

// NotFound is the page for an address the forum doesn't have.
func NotFound(w http.ResponseWriter, r *http.Request) {
	templates.RenderStatus(w, http.StatusNotFound, "404.html", page{"User": getCurrentUser(r)})
}

func serverError(w http.ResponseWriter, err error) {
	log.Println("error:", err)
	http.Error(w, "Something went wrong here. Please try again.", http.StatusInternalServerError)
}

// needsLogin sends visitors to the login page, and brings them back afterwards.
func needsLogin(w http.ResponseWriter, r *http.Request, back string) bool {
	if getCurrentUser(r) != nil {
		return false
	}
	http.Redirect(w, r, loginAddress(back), http.StatusSeeOther)
	return true
}

func pathID(r *http.Request) (int, bool) {
	id, err := strconv.Atoi(r.PathValue("id"))
	return id, err == nil && id > 0
}

const selectPosts = `
	SELECT p.id, p.title, p.content, p.created_at,
		u.first_name || ' ' || u.last_name, u.last_seen, c.name,
		(SELECT COUNT(*) FROM replies WHERE post_id = p.id),
		(SELECT COUNT(*) FROM likes WHERE post_id = p.id),
		EXISTS (SELECT 1 FROM likes WHERE post_id = p.id AND user_id = ?)
	FROM posts p
	JOIN users u ON u.id = p.user_id
	JOIN categories c ON c.id = p.category_id
`

// findPosts returns the newest posts first. The condition is written here in the code, never
// taken from a visitor.
func findPosts(db *sql.DB, viewer int, condition string, args ...any) ([]models.Post, error) {
	rows, err := db.Query(selectPosts+condition+" ORDER BY p.created_at DESC, p.id DESC", append([]any{viewer}, args...)...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []models.Post
	for rows.Next() {
		var p models.Post
		var lastSeen sql.NullTime
		if err := rows.Scan(&p.ID, &p.Title, &p.Content, &p.CreatedAt, &p.AuthorName, &lastSeen, &p.Category,
			&p.ReplyCount, &p.LikeCount, &p.Liked); err != nil {
			return nil, err
		}
		p.AuthorLastSeen = lastSeen.Time
		posts = append(posts, p)
	}
	return posts, rows.Err()
}

func findReplies(db *sql.DB, viewer, postID int) ([]models.Reply, error) {
	rows, err := db.Query(`
		SELECT r.id, r.content, r.created_at, u.first_name || ' ' || u.last_name,
			(SELECT COUNT(*) FROM reply_likes WHERE reply_id = r.id),
			EXISTS (SELECT 1 FROM reply_likes WHERE reply_id = r.id AND user_id = ?)
		FROM replies r
		JOIN users u ON u.id = r.user_id
		WHERE r.post_id = ?
		ORDER BY r.created_at, r.id`, viewer, postID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var replies []models.Reply
	for rows.Next() {
		var reply models.Reply
		if err := rows.Scan(&reply.ID, &reply.Content, &reply.CreatedAt, &reply.AuthorName, &reply.LikeCount, &reply.Liked); err != nil {
			return nil, err
		}
		replies = append(replies, reply)
	}
	return replies, rows.Err()
}

func getCategories(db *sql.DB) ([]models.Category, error) {
	rows, err := db.Query("SELECT id, name FROM categories ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var categories []models.Category
	for rows.Next() {
		var c models.Category
		if err := rows.Scan(&c.ID, &c.Name); err != nil {
			return nil, err
		}
		categories = append(categories, c)
	}
	return categories, rows.Err()
}

// showList is the page every list of posts uses.
func showList(db *sql.DB, w http.ResponseWriter, r *http.Request, data page, condition string, args ...any) {
	posts, err := findPosts(db, userID(r), condition, args...)
	if err != nil {
		serverError(w, err)
		return
	}
	categories, err := getCategories(db)
	if err != nil {
		serverError(w, err)
		return
	}
	data["User"], data["Posts"], data["Categories"] = getCurrentUser(r), posts, categories
	templates.Render(w, "home.html", data)
}

func HomeHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		showList(db, w, r, page{"Title": "Latest posts", "Empty": "No posts yet. Write the first one."}, "")
	}
}

func CategoryHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var name string
		err := db.QueryRow("SELECT name FROM categories WHERE name = ?", r.PathValue("name")).Scan(&name)
		if errors.Is(err, sql.ErrNoRows) {
			NotFound(w, r)
			return
		}
		if err != nil {
			serverError(w, err)
			return
		}
		showList(db, w, r, page{"Title": name, "Category": name, "Empty": "Nothing in " + name + " yet. Write the first post."},
			"WHERE c.name = ?", name)
	}
}

func MyPostsHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if needsLogin(w, r, r.URL.Path) {
			return
		}
		showList(db, w, r, page{"Title": "My posts", "Mine": true, "Empty": "You haven’t posted anything yet."},
			"WHERE p.user_id = ?", userID(r))
	}
}

func LikedPostsHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if needsLogin(w, r, r.URL.Path) {
			return
		}
		showList(db, w, r, page{"Title": "Liked posts", "LikedOnly": true, "Empty": "Posts you like are kept here."},
			"WHERE EXISTS (SELECT 1 FROM likes WHERE post_id = p.id AND user_id = ?)", userID(r))
	}
}

func PostHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := pathID(r)
		if !ok {
			NotFound(w, r)
			return
		}
		posts, err := findPosts(db, userID(r), "WHERE p.id = ?", id)
		if err != nil {
			serverError(w, err)
			return
		}
		if len(posts) == 0 {
			NotFound(w, r)
			return
		}
		replies, err := findReplies(db, userID(r), id)
		if err != nil {
			serverError(w, err)
			return
		}
		templates.Render(w, "post.html", page{
			"User":     getCurrentUser(r),
			"Post":     posts[0],
			"Category": posts[0].Category,
			"Replies":  replies,
			"Login":    loginAddress(r.URL.Path),
		})
	}
}

func CreatePostHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if needsLogin(w, r, r.URL.Path) {
			return
		}
		categories, err := getCategories(db)
		if err != nil {
			serverError(w, err)
			return
		}
		data := page{"User": getCurrentUser(r), "Categories": categories, "Chosen": r.URL.Query().Get("category")}
		if r.Method != http.MethodPost {
			templates.Render(w, "create_post.html", data)
			return
		}

		title, content := strings.TrimSpace(r.FormValue("title")), strings.TrimSpace(r.FormValue("content"))
		category := models.Category{}
		for _, c := range categories {
			if strconv.Itoa(c.ID) == r.FormValue("category_id") {
				category = c
			}
		}

		problem := ""
		switch {
		case utf8.RuneCountInString(title) < 3:
			problem = "Write a title of at least 3 characters."
		case utf8.RuneCountInString(title) > 150:
			problem = "Keep the title under 150 characters."
		case category.ID == 0:
			problem = "Choose a category."
		case utf8.RuneCountInString(content) < 10:
			problem = "Write at least 10 characters in the post."
		}
		if problem != "" {
			// Everything already written comes back with the message.
			data["Error"], data["TitleText"], data["Content"], data["Chosen"] = problem, title, content, category.Name
			templates.Render(w, "create_post.html", data)
			return
		}

		result, err := db.Exec("INSERT INTO posts (user_id, category_id, title, content) VALUES (?, ?, ?, ?)",
			userID(r), category.ID, title, content)
		if err != nil {
			serverError(w, err)
			return
		}
		id, err := result.LastInsertId()
		if err != nil {
			serverError(w, err)
			return
		}
		http.Redirect(w, r, "/post/"+strconv.FormatInt(id, 10), http.StatusSeeOther)
	}
}

func exists(db *sql.DB, query string, id int) (found bool, err error) {
	err = db.QueryRow("SELECT EXISTS ("+query+")", id).Scan(&found)
	return found, err
}

func ReplyHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := pathID(r)
		if !ok {
			NotFound(w, r)
			return
		}
		back := "/post/" + strconv.Itoa(id)
		if needsLogin(w, r, back) {
			return
		}
		found, err := exists(db, "SELECT 1 FROM posts WHERE id = ?", id)
		if err != nil {
			serverError(w, err)
			return
		}
		if !found {
			NotFound(w, r)
			return
		}
		if content := strings.TrimSpace(r.FormValue("content")); content != "" {
			if _, err := db.Exec("INSERT INTO replies (post_id, user_id, content) VALUES (?, ?, ?)", id, userID(r), content); err != nil {
				serverError(w, err)
				return
			}
		}
		http.Redirect(w, r, back, http.StatusSeeOther)
	}
}

// LikePostHandler likes a post, or takes the like back.
func LikePostHandler(db *sql.DB) http.HandlerFunc {
	return like(db, "likes", "post_id", "SELECT id FROM posts WHERE id = ?")
}

// LikeReplyHandler does the same for a reply.
func LikeReplyHandler(db *sql.DB) http.HandlerFunc {
	return like(db, "reply_likes", "reply_id", "SELECT post_id FROM replies WHERE id = ?")
}

// like handles both kinds. findPost gives the post to go back to, for browsers without JavaScript.
func like(db *sql.DB, table, column, findPost string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		wantsJSON := strings.Contains(r.Header.Get("Accept"), "application/json")
		id, ok := pathID(r)
		post := 0
		if ok {
			err := db.QueryRow(findPost, id).Scan(&post)
			if err != nil && !errors.Is(err, sql.ErrNoRows) {
				serverError(w, err)
				return
			}
		}
		if post == 0 {
			NotFound(w, r)
			return
		}
		back := "/post/" + strconv.Itoa(post)
		if getCurrentUser(r) == nil && wantsJSON {
			sendJSON(w, http.StatusUnauthorized, page{"login": loginAddress(back)})
			return
		}
		if needsLogin(w, r, back) {
			return
		}

		result, err := db.Exec("DELETE FROM "+table+" WHERE "+column+" = ? AND user_id = ?", id, userID(r))
		if err != nil {
			serverError(w, err)
			return
		}
		removed, err := result.RowsAffected()
		if err == nil && removed == 0 {
			_, err = db.Exec("INSERT OR IGNORE INTO "+table+" ("+column+", user_id) VALUES (?, ?)", id, userID(r))
		}
		if err != nil {
			serverError(w, err)
			return
		}
		if !wantsJSON {
			http.Redirect(w, r, back, http.StatusSeeOther)
			return
		}

		var count int
		if err := db.QueryRow("SELECT COUNT(*) FROM "+table+" WHERE "+column+" = ?", id).Scan(&count); err != nil {
			serverError(w, err)
			return
		}
		sendJSON(w, http.StatusOK, page{"like_count": count, "liked": removed == 0})
	}
}

func sendJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
