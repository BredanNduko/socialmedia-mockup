package models

import "time"

type User struct {
	ID        int
	FirstName string
	LastName  string
	Email     string
	Password  string
	LastSeen  time.Time
}
