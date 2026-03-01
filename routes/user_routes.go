package routes

import (
	"smart-contract-api/controllers"
	"smart-contract-api/middlewares"

	"github.com/gin-gonic/gin"
)

func SetupUserRoutes(r *gin.Engine) {
	userGroup := r.Group("/api")
	{
		userGroup.POST("/register", controllers.RegisterController)
		userGroup.POST("/login", controllers.LoginController)

		userGroup.POST("/logout", middlewares.AuthMiddleware(), controllers.LogoutController)
	}
}
