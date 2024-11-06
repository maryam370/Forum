package models

import "time"

type Post struct {
	ID        int
	Title     string
	Content   string
	userID    int //added a new parameter to store the user's ID
	CreatedAt time.Time
}

type User struct {
	ID       int
	Name     string
	Email    string
	Password string
}
