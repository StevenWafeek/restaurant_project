package main

import (
	"project/db"
	"project/routes"

	"github.com/gin-gonic/gin"
)

func main() {
	db.InitDB()

	server := gin.Default()
	routes.SetupRoutes(server)

	server.Run(":3000")
}
