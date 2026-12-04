package routes

import (
	"database/sql"
	"fmt"

	"github.com/gin-gonic/gin"

	"online-certifications-tracker/backend/internal/config"
	"online-certifications-tracker/backend/internal/handlers"
	"online-certifications-tracker/backend/internal/middleware"
	"online-certifications-tracker/backend/internal/repositories"
	"online-certifications-tracker/backend/internal/services"
)

func Register(router *gin.Engine, db *sql.DB, cfg config.Config) error {
	authService, err := services.NewAuthService(repositories.NewUserRepository(db), cfg.JWTSecret)
	if err != nil {
		return fmt.Errorf("initialize authentication service: %w", err)
	}
	authHandler := handlers.NewAuthHandler(authService)

	api := router.Group("/api")
	api.GET("/health", handlers.Health(db))
	auth := api.Group("/auth")
	auth.POST("/register", authHandler.Register)
	auth.POST("/login", authHandler.Login)
	auth.GET("/me", middleware.Authenticate(authService), authHandler.Me)
	return nil
}
