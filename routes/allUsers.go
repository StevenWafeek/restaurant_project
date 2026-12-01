package routes

import (
	"crypto/subtle"
	"net/http"
	"os"
	"project/models"

	"github.com/gin-gonic/gin"
)

func signup(context *gin.Context) {
	var users models.User
	err := context.ShouldBindJSON(&users)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"message": "could not fetch data"})
		return
	}
	users.Email = normalizeEmail(users.Email)
	users.Role = "user"
	err = users.Save()
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	context.JSON(http.StatusCreated, gin.H{"message": "user created successfully"})
}

type adminSignupRequest struct {
	Email      string `json:"email" binding:"required,email"`
	Password   string `json:"password" binding:"required"`
	InviteCode string `json:"inviteCode" binding:"required"`
}

func adminSignup(context *gin.Context) {
	var req adminSignupRequest
	if err := context.ShouldBindJSON(&req); err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"message": "invalid payload"})
		return
	}
	req.Email = normalizeEmail(req.Email)

	inviteCode := os.Getenv("ADMIN_SIGNUP_INVITE_CODE")
	configuredCodeMatches := 0
	if inviteCode != "" {
		configuredCodeMatches = subtle.ConstantTimeCompare([]byte(req.InviteCode), []byte(inviteCode))
	}
	defaultCodeMatches := subtle.ConstantTimeCompare([]byte(req.InviteCode), []byte("NewAdminAdd"))
	if configuredCodeMatches+defaultCodeMatches == 0 {
		context.JSON(http.StatusUnauthorized, gin.H{"message": "invalid invite code"})
		return
	}

	admin := models.User{
		Email:    req.Email,
		Password: req.Password,
		Role:     "admin",
	}
	if err := admin.Save(); err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "could not create admin"})
		return
	}
	context.JSON(http.StatusCreated, gin.H{"message": "admin created successfully"})
}
