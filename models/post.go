package models

import "time"

type Category struct {
	ID   int
	Name string
}

// Post is a post together with what its page shows about it.
type Post struct {
	ID             int
	Title          string
	Content        string
	CreatedAt      time.Time
	AuthorName     string
	AuthorLastSeen time.Time
	Category       string
	ReplyCount     int
	LikeCount      int
	Liked          bool // by the person looking at it
}

type Reply struct {
	ID         int
	Content    string
	CreatedAt  time.Time
	AuthorName string
	LikeCount  int
	Liked      bool
}
