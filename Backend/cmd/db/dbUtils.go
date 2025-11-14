package db

import (
	"context"
	"errors"

	"github.com/asriva32/Good-Eats/cmd/models"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func userExists(DB *pgxpool.Pool, email string) (int, error) {
	var ID int
	err := DB.QueryRow(context.Background(), "SELECT id FROM users WHERE email = $1", email).Scan(&ID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, nil
		} else {
			return 0, err
		}
	}
	return ID, nil
}

// TODO: Handle case where user doesn't already have Profile Picture
func UpdateUser(DB *pgxpool.Pool, user models.User) error {
	query := "UPDATE users SET full_name=$1, email=$2, password=$3, profile_pic=$4 WHERE id=$5"
	_, err := DB.Exec(context.Background(), query, user.FullName, user.Email, user.Password, user.ProfilePic, user.ID)
	if err != nil {
		return err
	}
	return nil
}
// fix logic
func StoreUser(DB *pgxpool.Pool, user *models.User) error {
	ID, err := userExists(DB, user.Email)
	if err != nil {
		return err
	}
	if ID != 0 {
		user.ID = ID
		return nil
	}

	query := "INSERT INTO users (email, full_name) VALUES ($1, $2)"
	err = DB.QueryRow(context.Background(), query, user.Email, user.FullName).Scan(&user.ID)
	if err != nil {
		return err
	}
	return nil
}

func AddPost(DB *pgxpool.Pool, post *models.Post) error {
	query := "INSERT INTO posts (user_id, img_key) VALUES ($1, $2)"
	err := DB.QueryRow(context.Background(), query, post.UserID, post.ImageURl).Scan(&post.ID)
	if err != nil {
		return err
	}
	return nil
}

func DeletePost(DB *pgxpool.Pool, post models.Post) error {
	query := "DELETE FROM posts WHERE ID = $1"
	_, err := DB.Exec(context.Background(), query, post.UserID)
	if err != nil {
		return err
	}
	return nil
}

func CreateComment(DB *pgxpool.Pool, comment *models.Comment) error {
	query := "INSERT INTO comments (user_id, post_id, comment) VALUES ($1, $2, $3)"
	err := DB.QueryRow(context.Background(), query, comment.UserID, comment.PostID, comment.Content).Scan(&comment.ID);
	if err != nil {
		return err
	}
	return  nil
}
// need to get id
func DeleteComment(DB *pgxpool.Pool, comment models.Comment) error {
	query := "DELETE FROM comments WHERE id = $1"
	_, err := DB.Exec(context.Background(), query, comment.ID)
	if err != nil {
		return err
	}
	return nil
}
