package middleware

import (
	"github.com/asriva32/Good-Eats/cmd/utils"
	"github.com/gin-gonic/gin"
	"net/http"
)

func ProtectedHandler(c *gin.Context) {
	tokenString, exists := c.Get("Authorization")
	if !exists {
		c.AbortWithStatus(http.StatusUnauthorized)
		return
	}

	err := utils.VerifyJWT(tokenString.(string))
	if err != nil {
		c.AbortWithStatus(http.StatusUnauthorized)
		return
	}
	c.Next()
}
