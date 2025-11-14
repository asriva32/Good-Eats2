package models

import "time"

type User struct {
	ID         int       `json:"id"`
	FullName   string    `json:"fullname"`
	Email      string    `json:"email"`
	Password   string    `json:"password"`
	ProfilePic string    `json:"profilepic"`
	CreatedAt  time.Time `json:"createdat"`
	UpdatedAt  time.Time `json:"updatedat"`
}

type Post struct {
	ID        int       `json:"id"`
	ImageURl  string    `json:"imageurl"`
	UserID    int       `json:"userid"`
	CreatedAt time.Time `json:"createdat"`
	UpdatedAt time.Time `json:"updatedat"`
}

type Comment struct {
	ID        int       `json:"id"`
	PostID    int       `json:"postid"`
	UserID    int       `json:"userid"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"createdat"`
	UpdatedAt time.Time `json:"updatedat"`
}

type Like struct {
	ID        int       `json:"id"`
	PostID    int       `json:"postid"`
	UserID    int       `json:"userid"`
	CreatedAt time.Time `json:"createdat"`	
	UpdatedAt time.Time `json:"updatedat"`
}
