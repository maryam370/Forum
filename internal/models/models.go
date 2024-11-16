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

type Like struct {
	ID     int
	PostID string
	UserID string
	IsLike string
}

type Comment struct {
	ID         int
	Content    string
	User_ID    string
	Author     string
	Created_at string
}

type CommentLike struct {
	ID     int
	CommentID string
	UserID string
	IsLike string
}