package controllers

import (
	"net/http"
	"strconv"

	"github.com/asriva32/Good-Eats/cmd/S3"
	"github.com/asriva32/Good-Eats/cmd/db"
	"github.com/asriva32/Good-Eats/cmd/models"
	"github.com/gin-gonic/gin"
)

// need to figure out how to do get posts

func CreatePost(c *gin.Context) {
	var post models.Post
	err := c.Request.ParseMultipartForm(10 << 20)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	post.UserID, err = strconv.Atoi(c.PostForm("user_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "invalid user_id"})
		return
	}
	file, header, err := c.Request.FormFile("image")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to get image file"})
		return
	}
	defer file.Close()

	ObjectKey, err := S3.UploadFile(file, header)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Failed to upload file"})
		return
	}
	post.ImageURl = ObjectKey
	err = db.AddPost(db.PgInstance.DB, &post)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Failed to add post"})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"post": post})
}

func DeletePost(c *gin.Context) {
	var post models.Post
	if err := c.ShouldBindJSON(&post); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := S3.DeleteImage(post.ImageURl); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Failed to delete image"})
		return
	}
	if err := db.DeletePost(db.PgInstance.DB, post); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Failed to delete post"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Post deleted"})
}

