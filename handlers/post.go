package handlers

import (
	"database/sql"
	"encoding/json"
	"forum/middleware"
	"forum/models"
	"forum/templates"
	"net/http"
	"strconv"
	"time"
)

func HomeHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		rows, err := db.Query(`
			SELECT p.id, p.title, p.content, p.created_at, u.first_name, u.last_name, c.name,
				(SELECT COUNT(*) FROM replies WHERE post_id = p.id) as reply_count,
				(SELECT COUNT(*) FROM likes WHERE post_id = p.id) as like_count
			FROM posts p
			JOIN users u ON p.user_id = u.id
			JOIN categories c ON p.category_id = c.id
			ORDER BY p.created_at DESC
		`)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		var posts []models.PostWithMeta
		user := getCurrentUser(r)
		for rows.Next() {
			var p models.PostWithMeta
			var createdAt time.Time
			err := rows.Scan(&p.ID, &p.Title, &p.Content, &createdAt, &p.AuthorFirstName, &p.AuthorLastName, &p.CategoryName, &p.ReplyCount, &p.LikeCount)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			p.AuthorName = p.AuthorFirstName + " " + p.AuthorLastName
			p.CreatedAt = createdAt.Format("Jan 2, 2006 15:04")
			p.LikedByCurrentUser = false
			if user != nil {
				var liked int
				err = db.QueryRow("SELECT COUNT(*) FROM likes WHERE post_id = ? AND user_id = ?", p.ID, user.ID).Scan(&liked)
				if err == nil && liked > 0 {
					p.LikedByCurrentUser = true
				}
			}
			posts = append(posts, p)
		}

		data := map[string]interface{}{
			"Posts": posts,
			"User":  user,
		}
		templates.Render(w, "home.html", data)
	}
}

func CreatePostHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user := getCurrentUser(r)
		if user == nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		if r.Method == http.MethodGet {
			rows, err := db.Query("SELECT id, name FROM categories ORDER BY name")
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			defer rows.Close()

			var categories []models.Category
			for rows.Next() {
				var c models.Category
				err := rows.Scan(&c.ID, &c.Name)
				if err != nil {
					http.Error(w, err.Error(), http.StatusInternalServerError)
					return
				}
				categories = append(categories, c)
			}

			data := map[string]interface{}{
				"Categories": categories,
				"User":       user,
			}
			templates.Render(w, "create_post.html", data)
			return
		}

		if r.Method == http.MethodPost {
			title := r.FormValue("title")
			categoryID := r.FormValue("category_id")
			content := r.FormValue("content")

			// Server-side validation
			if title == "" || categoryID == "" || content == "" {
				templates.Render(w, "create_post.html", map[string]interface{}{
					"Error":      "All fields are required",
					"User":       user,
					"Categories": getCategories(db),
				})
				return
			}

			if len(title) < 3 {
				templates.Render(w, "create_post.html", map[string]interface{}{
					"Error":      "Title must be at least 3 characters",
					"User":       user,
					"Categories": getCategories(db),
				})
				return
			}

			if len(content) < 10 {
				templates.Render(w, "create_post.html", map[string]interface{}{
					"Error":      "Content must be at least 10 characters",
					"User":       user,
					"Categories": getCategories(db),
				})
				return
			}

			_, err := db.Exec("INSERT INTO posts (user_id, category_id, title, content) VALUES (?, ?, ?, ?)",
				user.ID, categoryID, title, content)
			if err != nil {
				templates.Render(w, "create_post.html", map[string]interface{}{
					"Error":      "Failed to create post",
					"User":       user,
					"Categories": getCategories(db),
				})
				return
			}

			http.Redirect(w, r, "/", http.StatusSeeOther)
		}
	}
}

func PostHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Handle like/unlike via AJAX
		if r.Method == http.MethodPost && r.URL.Path[len(r.URL.Path)-5:] == "/like" {
			handleLikeAJAX(db, w, r)
			return
		}

		// Handle reply like/unlike via AJAX
		if r.Method == http.MethodPost && r.URL.Path[len(r.URL.Path)-5:] == "/like" && len(r.URL.Path) > 6 && r.URL.Path[:6] == "/reply/" {
			handleReplyLikeAJAX(db, w, r)
			return
		}

		// Handle reply submission
		if r.Method == http.MethodPost && len(r.URL.Path) > 6 && r.URL.Path[len(r.URL.Path)-6:] == "/reply" {
			handleReply(db, w, r)
			return
		}

		// Handle post view
		if r.Method != http.MethodGet {
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}

		idStr := r.URL.Path[len("/post/"):]
		id, err := strconv.Atoi(idStr)
		if err != nil {
			http.NotFound(w, r)
			return
		}

		var post models.PostWithMeta
		var createdAt time.Time
		err = db.QueryRow(`
			SELECT p.id, p.title, p.content, p.created_at, u.first_name, u.last_name, c.name
			FROM posts p
			JOIN users u ON p.user_id = u.id
			JOIN categories c ON p.category_id = c.id
			WHERE p.id = ?
		`, id).Scan(&post.ID, &post.Title, &post.Content, &createdAt, &post.AuthorFirstName, &post.AuthorLastName, &post.CategoryName)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		post.AuthorName = post.AuthorFirstName + " " + post.AuthorLastName
		post.CreatedAt = createdAt.Format("Jan 2, 2006 15:04")

		// Get like count
		err = db.QueryRow("SELECT COUNT(*) FROM likes WHERE post_id = ?", id).Scan(&post.LikeCount)
		if err != nil {
			post.LikeCount = 0
		}

		// Check if current user liked this post
		user := getCurrentUser(r)
		if user != nil {
			err = db.QueryRow("SELECT COUNT(*) FROM likes WHERE post_id = ? AND user_id = ?", id, user.ID).Scan(&post.LikedByCurrentUser)
			if err != nil {
				post.LikedByCurrentUser = false
			}
		} else {
			post.LikedByCurrentUser = false
		}

		rows, err := db.Query(`
			SELECT r.id, r.content, r.created_at, u.first_name, u.last_name,
				(SELECT COUNT(*) FROM reply_likes WHERE reply_id = r.id) as like_count
			FROM replies r
			JOIN users u ON r.user_id = u.id
			WHERE r.post_id = ?
			ORDER BY r.created_at ASC
		`, id)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		var replies []models.Reply
		user = getCurrentUser(r)
		for rows.Next() {
			var reply models.Reply
			var replyCreatedAt time.Time
			err := rows.Scan(&reply.ID, &reply.Content, &replyCreatedAt, &reply.AuthorFirstName, &reply.AuthorLastName, &reply.LikeCount)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			reply.AuthorName = reply.AuthorFirstName + " " + reply.AuthorLastName
			reply.CreatedAt = replyCreatedAt.Format("Jan 2, 2006 15:04")
			reply.LikedByCurrentUser = false
			if user != nil {
				var liked int
				err = db.QueryRow("SELECT COUNT(*) FROM reply_likes WHERE reply_id = ? AND user_id = ?", reply.ID, user.ID).Scan(&liked)
				if err == nil && liked > 0 {
					reply.LikedByCurrentUser = true
				}
			}
			replies = append(replies, reply)
		}

		data := map[string]interface{}{
			"Post":    post,
			"Replies": replies,
			"User":    user,
		}
		templates.Render(w, "post.html", data)
	}
}

func handleLikeAJAX(db *sql.DB, w http.ResponseWriter, r *http.Request) {
	user := getCurrentUser(r)
	if user == nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]interface{}{"error": "Not logged in"})
		return
	}

	path := r.URL.Path
	if len(path) <= 6 {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		return
	}

	postIDStr := path[len("/post/") : len(path)-len("/like")]
	postID, err := strconv.Atoi(postIDStr)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		return
	}

	// Check if user already liked this post
	var existingLike int
	err = db.QueryRow("SELECT id FROM likes WHERE post_id = ? AND user_id = ?", postID, user.ID).Scan(&existingLike)
	if err == nil {
		// Unlike - remove the like
		_, err = db.Exec("DELETE FROM likes WHERE post_id = ? AND user_id = ?", postID, user.ID)
		if err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(map[string]interface{}{"error": err.Error()})
			return
		}
	} else {
		// Like - add the like
		_, err = db.Exec("INSERT INTO likes (post_id, user_id) VALUES (?, ?)", postID, user.ID)
		if err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(map[string]interface{}{"error": err.Error()})
			return
		}
	}

	// Get updated like count
	var likeCount int
	err = db.QueryRow("SELECT COUNT(*) FROM likes WHERE post_id = ?", postID).Scan(&likeCount)
	if err != nil {
		likeCount = 0
	}

	// Check if current user liked this post
	var liked bool
	err = db.QueryRow("SELECT COUNT(*) FROM likes WHERE post_id = ? AND user_id = ?", postID, user.ID).Scan(&liked)
	if err != nil {
		liked = false
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"like_count": likeCount,
		"liked":      liked,
	})
}

func handleReply(db *sql.DB, w http.ResponseWriter, r *http.Request) {
	user := getCurrentUser(r)
	if user == nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	path := r.URL.Path
	if len(path) <= 6 {
		http.NotFound(w, r)
		return
	}

	postIDStr := path[len("/post/") : len(path)-len("/reply")]
	postID, err := strconv.Atoi(postIDStr)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	content := r.FormValue("content")
	if content == "" {
		http.Error(w, "Content is required", http.StatusBadRequest)
		return
	}

	_, err = db.Exec("INSERT INTO replies (post_id, user_id, content) VALUES (?, ?, ?)",
		postID, user.ID, content)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/post/"+postIDStr, http.StatusSeeOther)
}

func handleReplyLikeAJAX(db *sql.DB, w http.ResponseWriter, r *http.Request) {
	user := getCurrentUser(r)
	if user == nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]interface{}{"error": "Not logged in"})
		return
	}

	path := r.URL.Path
	if len(path) <= 6 {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		return
	}

	replyIDStr := path[len("/reply/") : len(path)-len("/like")]
	replyID, err := strconv.Atoi(replyIDStr)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		return
	}

	// Check if user already liked this reply
	var existingLike int
	err = db.QueryRow("SELECT id FROM reply_likes WHERE reply_id = ? AND user_id = ?", replyID, user.ID).Scan(&existingLike)
	if err == nil {
		// Unlike - remove the like
		_, err = db.Exec("DELETE FROM reply_likes WHERE reply_id = ? AND user_id = ?", replyID, user.ID)
		if err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(map[string]interface{}{"error": err.Error()})
			return
		}
	} else {
		// Like - add the like
		_, err = db.Exec("INSERT INTO reply_likes (reply_id, user_id) VALUES (?, ?)", replyID, user.ID)
		if err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(map[string]interface{}{"error": err.Error()})
			return
		}
	}

	// Get updated like count
	var likeCount int
	err = db.QueryRow("SELECT COUNT(*) FROM reply_likes WHERE reply_id = ?", replyID).Scan(&likeCount)
	if err != nil {
		likeCount = 0
	}

	// Check if current user liked this reply
	var liked bool
	err = db.QueryRow("SELECT COUNT(*) FROM reply_likes WHERE reply_id = ? AND user_id = ?", replyID, user.ID).Scan(&liked)
	if err != nil {
		liked = false
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"like_count": likeCount,
		"liked":      liked,
	})
}

func getCurrentUser(r *http.Request) *models.User {
	return middleware.GetUserFromContext(r.Context())
}

func getCategories(db *sql.DB) []models.Category {
	rows, err := db.Query("SELECT id, name FROM categories ORDER BY name")
	if err != nil {
		return nil
	}
	defer rows.Close()

	var categories []models.Category
	for rows.Next() {
		var c models.Category
		err := rows.Scan(&c.ID, &c.Name)
		if err != nil {
			continue
		}
		categories = append(categories, c)
	}
	return categories
}

func MyPostsHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user := getCurrentUser(r)
		if user == nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		rows, err := db.Query(`
			SELECT p.id, p.title, p.content, p.created_at, u.first_name, u.last_name, c.name,
				(SELECT COUNT(*) FROM replies WHERE post_id = p.id) as reply_count,
				(SELECT COUNT(*) FROM likes WHERE post_id = p.id) as like_count
			FROM posts p
			JOIN users u ON p.user_id = u.id
			JOIN categories c ON p.category_id = c.id
			WHERE p.user_id = ?
			ORDER BY p.created_at DESC
		`, user.ID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		var posts []models.PostWithMeta
		for rows.Next() {
			var p models.PostWithMeta
			var createdAt time.Time
			err := rows.Scan(&p.ID, &p.Title, &p.Content, &createdAt, &p.AuthorFirstName, &p.AuthorLastName, &p.CategoryName, &p.ReplyCount, &p.LikeCount)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			p.AuthorName = p.AuthorFirstName + " " + p.AuthorLastName
			p.CreatedAt = createdAt.Format("Jan 2, 2006 15:04")
			p.LikedByCurrentUser = false
			posts = append(posts, p)
		}

		data := map[string]interface{}{
			"Posts": posts,
			"User":  user,
			"Title": "My Posts",
		}
		templates.Render(w, "home.html", data)
	}
}

func LikedPostsHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user := getCurrentUser(r)
		if user == nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		rows, err := db.Query(`
			SELECT p.id, p.title, p.content, p.created_at, u.first_name, u.last_name, c.name,
				(SELECT COUNT(*) FROM replies WHERE post_id = p.id) as reply_count,
				(SELECT COUNT(*) FROM likes WHERE post_id = p.id) as like_count
			FROM posts p
			JOIN users u ON p.user_id = u.id
			JOIN categories c ON p.category_id = c.id
			JOIN likes l ON l.post_id = p.id
			WHERE l.user_id = ?
			ORDER BY p.created_at DESC
		`, user.ID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		var posts []models.PostWithMeta
		for rows.Next() {
			var p models.PostWithMeta
			var createdAt time.Time
			err := rows.Scan(&p.ID, &p.Title, &p.Content, &createdAt, &p.AuthorFirstName, &p.AuthorLastName, &p.CategoryName, &p.ReplyCount, &p.LikeCount)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			p.AuthorName = p.AuthorFirstName + " " + p.AuthorLastName
			p.CreatedAt = createdAt.Format("Jan 2, 2006 15:04")
			p.LikedByCurrentUser = true
			posts = append(posts, p)
		}

		data := map[string]interface{}{
			"Posts": posts,
			"User":  user,
			"Title": "Liked Posts",
		}
		templates.Render(w, "home.html", data)
	}
}

func CategoryHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		categoryName := r.URL.Path[len("/category/"):]
		if categoryName == "" {
			http.NotFound(w, r)
			return
		}

		rows, err := db.Query(`
			SELECT p.id, p.title, p.content, p.created_at, u.first_name, u.last_name, c.name,
				(SELECT COUNT(*) FROM replies WHERE post_id = p.id) as reply_count,
				(SELECT COUNT(*) FROM likes WHERE post_id = p.id) as like_count
			FROM posts p
			JOIN users u ON p.user_id = u.id
			JOIN categories c ON p.category_id = c.id
			WHERE c.name = ?
			ORDER BY p.created_at DESC
		`, categoryName)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		var posts []models.PostWithMeta
		user := getCurrentUser(r)
		for rows.Next() {
			var p models.PostWithMeta
			var createdAt time.Time
			err := rows.Scan(&p.ID, &p.Title, &p.Content, &createdAt, &p.AuthorFirstName, &p.AuthorLastName, &p.CategoryName, &p.ReplyCount, &p.LikeCount)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			p.AuthorName = p.AuthorFirstName + " " + p.AuthorLastName
			p.CreatedAt = createdAt.Format("Jan 2, 2006 15:04")
			p.LikedByCurrentUser = false
			if user != nil {
				var liked int
				err = db.QueryRow("SELECT COUNT(*) FROM likes WHERE post_id = ? AND user_id = ?", p.ID, user.ID).Scan(&liked)
				if err == nil && liked > 0 {
					p.LikedByCurrentUser = true
				}
			}
			posts = append(posts, p)
		}

		data := map[string]interface{}{
			"Posts": posts,
			"User":  user,
			"Title": "Category: " + categoryName,
		}
		templates.Render(w, "home.html", data)
	}
}
