package routes

import (
	"tipes/internal/config"
	"tipes/internal/handler"
	"tipes/internal/repository"
	"tipes/internal/service"

	"github.com/gin-gonic/gin"
)

func AuthRoute(r *gin.Engine) {
	authRepo := repository.NewAuthRepository(config.DB)
	authService := service.NewAuthService(authRepo)
	authHandler := handler.NewAuthHandler(authService)

	r.POST("/register", authHandler.Register)
	r.POST("/login", authHandler.Login)

	// r.GET("/test-midlleware", middleware.JWTAuthMiddleware())

}
