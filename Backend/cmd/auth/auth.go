package auth

import (
	"context"
	"net/http"
	"os"

	"github.com/asriva32/Good-Eats/cmd/db"
	"github.com/asriva32/Good-Eats/cmd/models"
	"github.com/asriva32/Good-Eats/cmd/utils"
	"github.com/gin-gonic/gin"
	"google.golang.org/api/idtoken"
)

var GoogleClientId = os.Getenv("GOOGLE_CLIENT_ID")

type AuthRequest struct {
	IDToken string `json:"id_token"`
}

func verifyGoogleIDToken(idToken string) (*idtoken.Payload, error) {
	ctx := context.Background()
	return idtoken.Validate(ctx, idToken, GoogleClientId)
}

func AuthHandler(c *gin.Context) {
	var req AuthRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	payload, err := verifyGoogleIDToken(req.IDToken)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid request"})
		return
	}

	email := payload.Claims["email"].(string)
	name := payload.Claims["name"].(string)
	user := models.User{
		Email:     email,
		FullName:  name,
	}
	err = db.StoreUser(db.PgInstance.DB, &user)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not store user"})
	}

	// need to understand JWT
	jwtToken, err := utils.GenerateJWT(user)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not generate token"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"token": jwtToken})
}
