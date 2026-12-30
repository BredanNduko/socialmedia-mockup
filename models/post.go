package models

import "time"

type Category struct {
	ID   int
	Name string
}

type Post struct {
	ID         int
	UserID     int
	CategoryID int
	Title      string
	Content    string
	CreatedAt  time.Time
}

type PostWithMeta struct {
	ID                 int
	Title              string
	Content            string
	CreatedAt          string
	AuthorFirstName    string
	AuthorLastName     string
	AuthorName         string
	CategoryName       string
	ReplyCount         int
	LikeCount          int
	LikedByCurrentUser bool
}

type Reply struct {
	ID                 int
	PostID             int
	UserID             int
	Content            string
	CreatedAt          string
	AuthorFirstName    string
	AuthorLastName     string
	AuthorName         string
	LikeCount          int
	LikedByCurrentUser bool
}
