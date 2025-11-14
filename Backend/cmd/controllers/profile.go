package controllers

import (
	"github.com/asriva32/Good-Eats/cmd/db"
	"github.com/asriva32/Good-Eats/cmd/models"
	"github.com/gin-gonic/gin"
	"net/http"
)

func UpdateProfile(c *gin.Context) {
	var user models.User

	if err := c.ShouldBindJSON(&user); err != nil {
		c.AbortWithStatus(http.StatusBadRequest)
		return
	}

	dbPool := db.PgInstance.DB
	err := db.UpdateUser(dbPool, user)
	if err != nil {
		c.AbortWithStatus(http.StatusBadRequest)
		return
	}
	c.JSON(http.StatusOK, gin.H{"Message": "Profile updated successfully!"})
}
