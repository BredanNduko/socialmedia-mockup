//go:build js && wasm

package main

import (
	"database/sql"
	"strings"
	"time"
)

type sampleReply struct {
	by      int
	minutes int // after the post
	text    string
	likedBy []int
}

type samplePost struct {
	by       int
	category string
	ago      time.Duration
	title    string
	text     string
	likedBy  []int
	replies  []sampleReply
}

const (
	amina = iota + 1
	brian
	carol
	david
)

// The people and posts in the demo are invented. Nobody can log in to these accounts with a
// password; the page has a button for each.
var people = []string{"Amina Hassan", "Brian Otieno", "Carol Wanjiru", "David Kiptoo"}

var samples = []samplePost{
	{brian, "Sports", 40 * time.Minute, "Five-a-side on Saturday, we need two more",
		"We have the pitch from four and eight people so far. Bring one light shirt and one dark one.\n\nThe first two to reply get the places.",
		[]int{carol, david}, []sampleReply{
			{carol, 6, "I’m in. I’ll play at the back.", []int{brian}},
			{david, 14, "Count me in if it doesn’t rain.", nil},
		}},
	{amina, "Technology", 3 * time.Hour, "How do you take notes while you learn to code?",
		"I copy everything into one long file and never open it again. What works for you, and do you ever go back and read it?",
		[]int{brian}, []sampleReply{
			{brian, 25, "I write down only the errors I got and what fixed them. That page I do go back to.", []int{amina, carol, david}},
			{david, 70, "On paper. I remember it better, and I can’t paste.", []int{amina}},
			{amina, 95, "The error list is a good idea. Starting one tonight.", nil},
		}},
	{david, "Music", 7 * time.Hour, "Songs for a long matatu ride",
		"Nothing with words while I’m reading, please. Something slow with a good bass line. What’s on your list?",
		[]int{amina, carol}, []sampleReply{
			{carol, 45, "Old benga guitar. Two hours go by before you notice.", []int{david}},
		}},
	{carol, "Movies", 26 * time.Hour, "Film night on Friday: comedy, thriller or animation?",
		"Same place as last time, and we start at seven sharp. Reply with your choice and I’ll count them on Thursday.",
		nil, []sampleReply{
			{amina, 30, "Animation. We had a thriller last time and nobody slept.", []int{carol, david}},
			{brian, 80, "Comedy.", nil},
			{david, 300, "Animation for me too.", nil},
		}},
	{brian, "Technology", 2 * 24 * time.Hour, "My Go server crashed when two people posted at once",
		"It worked perfectly alone and fell over with two browsers open.\n\nTwo requests were writing to the same map at the same time. Putting a mutex around it fixed it, and running the tests with -race would have told me on day one. I’m leaving this here in case it saves someone an evening.",
		[]int{amina, carol, david}, []sampleReply{
			{amina, 50, "It just saved me one. Thank you.", []int{brian}},
		}},
	{carol, "General", 3 * 24 * time.Hour, "Lost: black umbrella with a wooden handle",
		"I left it in the study room, near the window. It isn’t worth much, but it was my grandmother’s.",
		[]int{amina}, []sampleReply{
			{david, 120, "There’s one like that at the front desk. I saw it this morning.", []int{carol, amina}},
			{carol, 150, "Found it. Thank you, David!", []int{david}},
		}},
	{david, "General", 5 * 24 * time.Hour, "Which room is quiet in the afternoon?",
		"The big one is full of people on calls after lunch. Is there anywhere you can hear yourself think?",
		nil, nil},
	{amina, "Sports", 6 * 24 * time.Hour, "Morning runs, easy pace",
		"I go out at six on Tuesdays and Thursdays, about five kilometres. Nobody gets left behind, and we stop for tea at the end.",
		[]int{brian}, []sampleReply{
			{brian, 200, "The tea convinced me.", []int{amina, carol}},
		}},
}

func addSamples(db *sql.DB) error {
	var used bool
	if err := db.QueryRow("SELECT EXISTS (SELECT 1 FROM users)").Scan(&used); err != nil || used {
		return err
	}
	now := time.Now().UTC()
	add := func(query string, args ...any) (int64, error) {
		result, err := db.Exec(query, args...)
		if err != nil {
			return 0, err
		}
		return result.LastInsertId()
	}

	for i, name := range people {
		first, last, _ := strings.Cut(name, " ")
		if _, err := add("INSERT INTO users (first_name, last_name, email, password, last_seen) VALUES (?, ?, ?, ?, ?)",
			first, last, strings.ToLower(first)+"@forum.demo", "none", now.Add(-time.Duration(i*17+4)*time.Minute)); err != nil {
			return err
		}
	}
	// Oldest first, so the numbers in the addresses grow with time.
	for i := len(samples) - 1; i >= 0; i-- {
		p := samples[i]
		written := now.Add(-p.ago)
		post, err := add("INSERT INTO posts (user_id, category_id, title, content, created_at) VALUES (?, (SELECT id FROM categories WHERE name = ?), ?, ?, ?)",
			p.by, p.category, p.title, p.text, written)
		if err != nil {
			return err
		}
		for _, person := range p.likedBy {
			if _, err := add("INSERT INTO likes (post_id, user_id) VALUES (?, ?)", post, person); err != nil {
				return err
			}
		}
		for _, r := range p.replies {
			reply, err := add("INSERT INTO replies (post_id, user_id, content, created_at) VALUES (?, ?, ?, ?)",
				post, r.by, r.text, written.Add(time.Duration(r.minutes)*time.Minute))
			if err != nil {
				return err
			}
			for _, person := range r.likedBy {
				if _, err := add("INSERT INTO reply_likes (reply_id, user_id) VALUES (?, ?)", reply, person); err != nil {
					return err
				}
			}
		}
	}
	return nil
}
