package models

import "time"

type Post struct {
	ID        int
	Title     string
	Content   string
	userID    int
	CreatedAt time.Time
}

type PostCategory struct {
	PostID   int
	Category string
}

type User struct {
	ID       int
	Name     string
	Email    string
	Password string
}
