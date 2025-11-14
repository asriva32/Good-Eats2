package controllers

import (
	"net/http"

	"github.com/asriva32/Good-Eats/cmd/db"
	"github.com/asriva32/Good-Eats/cmd/models"
	"github.com/gin-gonic/gin"
)

// need to figure out how to do get comments

func NewComment(c *gin.Context) {
	var comment models.Comment
	if err := c.ShouldBindJSON(&comment); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := db.CreateComment(db.PgInstance.DB, &comment); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Failed to create comment"})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"comment": comment})
}

func DeleteComment(c *gin.Context) {
	var comment models.Comment
	if err := c.ShouldBindJSON(&comment); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := db.DeleteComment(db.PgInstance.DB, comment); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Failed to delete comment"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Comment deleted"})
}