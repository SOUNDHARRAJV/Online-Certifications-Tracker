package routes

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/gin-gonic/gin"

	"online-certifications-tracker/backend/internal/config"
	"online-certifications-tracker/backend/internal/handlers"
	"online-certifications-tracker/backend/internal/middleware"
	"online-certifications-tracker/backend/internal/models"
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
	api.Use(middleware.SecurityHeaders(), middleware.MaxBodyBytes(1<<20))
	api.GET("/health", handlers.Health(db))
	authRateLimiter := middleware.NewIPRateLimiter(20, time.Minute)
	auth := api.Group("/auth")
	auth.POST("/register", middleware.RateLimit(authRateLimiter), authHandler.Register)
	auth.POST("/login", middleware.RateLimit(authRateLimiter), authHandler.Login)
	auth.GET("/me", middleware.Authenticate(authService), authHandler.Me)
	auth.PATCH("/me", middleware.Authenticate(authService), authHandler.UpdateMe)
	auth.POST("/change-password", middleware.Authenticate(authService), authHandler.ChangePassword)

	certificationService := services.NewCertificationService(repositories.NewCertificationRepository(db))
	certificationHandler := handlers.NewCertificationHandler(certificationService)
	certifications := api.Group("/certifications")
	certifications.Use(middleware.OptionalAuthenticate(authService))
	certifications.GET("", certificationHandler.List)
	certifications.GET("/:id", certificationHandler.GetByID)
	adminCertifications := api.Group("/certifications")
	adminCertifications.Use(middleware.Authenticate(authService), middleware.RequireRoles(models.RoleAdmin))
	adminCertifications.POST("", certificationHandler.Create)
	adminCertifications.PUT("/:id", certificationHandler.Update)
	adminCertifications.PATCH("/:id/status", certificationHandler.SetStatus)
	adminCertifications.DELETE("/:id", certificationHandler.Delete)

	enrollmentRepository := repositories.NewEnrollmentRepository(db)
	enrollmentService := services.NewEnrollmentService(enrollmentRepository)
	enrollmentHandler := handlers.NewEnrollmentHandler(enrollmentService)
	progressVerificationService := services.NewProgressVerificationService(enrollmentRepository, enrollmentService)
	progressVerificationHandler := handlers.NewProgressVerificationHandler(progressVerificationService)
	enrollments := api.Group("/enrollments")
	enrollments.Use(middleware.Authenticate(authService))
	enrollments.POST("", middleware.RequireRoles(models.RoleStudent), enrollmentHandler.Create)
	enrollments.GET("/me", middleware.RequireRoles(models.RoleStudent), enrollmentHandler.ListMe)
	enrollments.GET("/history", middleware.RequireRoles(models.RoleStudent), enrollmentHandler.History)
	enrollments.GET("/:id", middleware.RequireRoles(models.RoleStudent, models.RoleMentor, models.RoleAdmin), enrollmentHandler.GetByID)
	enrollments.PATCH("/:id/status", middleware.RequireRoles(models.RoleStudent, models.RoleMentor, models.RoleAdmin), enrollmentHandler.SetStatus)
	enrollments.POST("/:id/progress", middleware.RequireRoles(models.RoleStudent), progressVerificationHandler.UpdateProgress)
	enrollments.GET("/:id/progress", middleware.RequireRoles(models.RoleStudent, models.RoleMentor, models.RoleAdmin), progressVerificationHandler.ProgressHistory)
	enrollments.POST("/:id/proof", middleware.RequireRoles(models.RoleStudent), progressVerificationHandler.SubmitProof)
	enrollments.GET("/:id/verifications", middleware.RequireRoles(models.RoleStudent, models.RoleMentor, models.RoleAdmin), progressVerificationHandler.EnrollmentVerifications)

	student := api.Group("/student")
	student.Use(middleware.Authenticate(authService), middleware.RequireRoles(models.RoleStudent))
	student.GET("/dashboard", enrollmentHandler.StudentDashboard)

	verifications := api.Group("/verifications")
	verifications.Use(middleware.Authenticate(authService))
	verifications.GET("/pending", middleware.RequireRoles(models.RoleMentor, models.RoleAdmin), progressVerificationHandler.Pending)
	verifications.GET("/history", middleware.RequireRoles(models.RoleMentor, models.RoleAdmin), progressVerificationHandler.History)
	verifications.GET("/:id", middleware.RequireRoles(models.RoleStudent, models.RoleMentor, models.RoleAdmin), progressVerificationHandler.GetVerification)
	verifications.POST("/:id/approve", middleware.RequireRoles(models.RoleMentor, models.RoleAdmin), progressVerificationHandler.Approve)
	verifications.POST("/:id/reject", middleware.RequireRoles(models.RoleMentor, models.RoleAdmin), progressVerificationHandler.Reject)

	managementService := services.NewManagementService(repositories.NewManagementRepository(db))
	managementHandler := handlers.NewManagementHandler(managementService)
	admin := api.Group("/admin")
	admin.Use(middleware.Authenticate(authService), middleware.RequireRoles(models.RoleAdmin))
	admin.GET("/dashboard", managementHandler.AdminDashboard)
	admin.GET("/users", managementHandler.ListUsers)
	admin.GET("/users/:id", managementHandler.GetUser)
	admin.PATCH("/users/:id/status", managementHandler.SetUserStatus)
	admin.PATCH("/users/:id/role", managementHandler.SetUserRole)
	admin.POST("/mentor-assignments", managementHandler.CreateAssignment)
	admin.GET("/mentor-assignments", managementHandler.ListAssignments)
	admin.DELETE("/mentor-assignments/:id", managementHandler.EndAssignment)

	mentor := api.Group("/mentor")
	mentor.Use(middleware.Authenticate(authService), middleware.RequireRoles(models.RoleMentor))
	mentor.GET("/dashboard", managementHandler.MentorDashboard)
	mentor.GET("/students", managementHandler.MentorStudents)
	mentor.GET("/students/:id", managementHandler.MentorStudent)
	return nil
}
