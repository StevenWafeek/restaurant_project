package routes

import (
	"net/http"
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
	if users.Role == "" {
		users.Role = "user"
	}
	err = users.Save()
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
	}
	context.JSON(http.StatusCreated, gin.H{"message": "user created successfully"})
}
