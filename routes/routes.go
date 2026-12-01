package routes

import "github.com/gin-gonic/gin"

func SetupRoutes(server *gin.Engine) {
	server.GET("/health", HealthCheck)
	server.GET("/menus", GetAllMenus)
	server.GET("/menus/:id", GetMenu)
	server.POST("/menus", AuthMiddleware(), AdminMiddleware(), AddMenu)
	server.PUT("/menus/:id", AuthMiddleware(), AdminMiddleware(), UpdateMenu)
	server.DELETE("/menus/:id", AuthMiddleware(), AdminMiddleware(), DeleteMenu)
	server.POST("/uploads", AuthMiddleware(), AdminMiddleware(), UploadMenuImage)
	server.POST("/signup", signup)
	server.POST("/admin/signup", adminSignup)
	server.POST("/login", Login)
	server.GET("/profile", AuthMiddleware(), UserMiddleware(), GetProfile)
	server.POST("/orders", AuthMiddleware(), UserMiddleware(), CreateOrder)
	server.POST("/guest-orders", CreateGuestOrder)
}
