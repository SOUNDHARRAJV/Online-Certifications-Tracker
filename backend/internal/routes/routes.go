package routes

import (
	"database/sql"
	"fmt"
	"net/http"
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
	authService.SetProductionMode(cfg.AppEnv == "production")
	authHandler := handlers.NewAuthHandler(authService)

	uploadLimit := cfg.ProofMaxBytes + (1 << 20)
	if cfg.ProofMaxBytes <= 0 {
		uploadLimit = 6 << 20
	}
	proofStorage, err := services.NewProofStorage(cfg.ProofUploadDir, cfg.ProofMaxBytes)
	if err != nil {
		return fmt.Errorf("initialize proof storage: %w", err)
	}

	api := router.Group("/api")
	api.Use(middleware.SecurityHeaders(), middleware.MaxBodyBytesForPaths(1<<20, uploadLimit, "/proof", "/submit"))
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
	progressVerificationHandler := handlers.NewProgressVerificationHandler(progressVerificationService, proofStorage)

	certEnroll := api.Group("/certifications")
	certEnroll.Use(middleware.Authenticate(authService), middleware.RequireRoles(models.RoleStudent, models.RoleAdmin))
	certEnroll.POST("/:id/enroll", enrollmentHandler.EnrollForCert)
	enrollments := api.Group("/enrollments")
	enrollments.Use(middleware.Authenticate(authService))
	enrollments.POST("", middleware.RequireRoles(models.RoleStudent), enrollmentHandler.Create)
	enrollments.GET("/me", middleware.RequireRoles(models.RoleStudent), enrollmentHandler.ListMe)
	enrollments.GET("/history", middleware.RequireRoles(models.RoleStudent), enrollmentHandler.History)
	enrollments.GET("/:id", middleware.RequireRoles(models.RoleStudent, models.RoleMentor, models.RoleAdmin), enrollmentHandler.GetByID)
	enrollments.PATCH("/:id/status", middleware.RequireRoles(models.RoleStudent, models.RoleMentor, models.RoleAdmin), enrollmentHandler.SetStatus)
	enrollments.POST("/:id/progress", middleware.RequireRoles(models.RoleStudent), progressVerificationHandler.UpdateProgress)
	enrollments.PUT("/:id/progress", middleware.RequireRoles(models.RoleStudent), progressVerificationHandler.UpdateProgress)
	enrollments.GET("/:id/progress", middleware.RequireRoles(models.RoleStudent, models.RoleMentor, models.RoleAdmin), progressVerificationHandler.ProgressHistory)
	enrollments.GET("/:id/logs", middleware.RequireRoles(models.RoleStudent, models.RoleMentor, models.RoleAdmin), progressVerificationHandler.ProgressHistory)
	enrollments.POST("/:id/proof", middleware.RequireRoles(models.RoleStudent), progressVerificationHandler.SubmitProof)
	enrollments.POST("/:id/submit", middleware.RequireRoles(models.RoleStudent), progressVerificationHandler.SubmitProof)
	enrollments.GET("/:id/verifications", middleware.RequireRoles(models.RoleStudent, models.RoleMentor, models.RoleAdmin), progressVerificationHandler.EnrollmentVerifications)

	student := api.Group("/student")
	student.Use(middleware.Authenticate(authService), middleware.RequireRoles(models.RoleStudent))
	student.GET("/dashboard", enrollmentHandler.StudentDashboard)

	verifications := api.Group("/verifications")
	verifications.Use(middleware.Authenticate(authService))
	verifications.GET("/pending", middleware.RequireRoles(models.RoleMentor, models.RoleAdmin), progressVerificationHandler.Pending)
	verifications.GET("/history", middleware.RequireRoles(models.RoleMentor, models.RoleAdmin), progressVerificationHandler.History)
	verifications.GET("/:id", middleware.RequireRoles(models.RoleStudent, models.RoleMentor, models.RoleAdmin), progressVerificationHandler.GetVerification)
	verifications.GET("/:id/proof", middleware.RequireRoles(models.RoleStudent, models.RoleMentor, models.RoleAdmin), progressVerificationHandler.DownloadProof)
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
	admin.GET("/enrollments", enrollmentHandler.AdminListEnrollments)
	admin.PUT("/enrollments/:id/progress", progressVerificationHandler.AdminOverrideProgress)
	admin.POST("/mentor-assignments", managementHandler.CreateAssignment)
	admin.GET("/mentor-assignments", managementHandler.ListAssignments)
	admin.DELETE("/mentor-assignments/:id", managementHandler.EndAssignment)

	mentor := api.Group("/mentor")
	mentor.Use(middleware.Authenticate(authService), middleware.RequireRoles(models.RoleMentor))
	mentor.GET("/dashboard", managementHandler.MentorDashboard)
	mentor.GET("/students", managementHandler.MentorStudents)
	mentor.GET("/students/:id", managementHandler.MentorStudent)

	registerCertAliases(api, authService, certificationHandler, enrollmentHandler, progressVerificationHandler)
	return nil
}

func registerCertAliases(
	api *gin.RouterGroup,
	authService *services.AuthService,
	certificationHandler *handlers.CertificationHandler,
	enrollmentHandler *handlers.EnrollmentHandler,
	progressVerificationHandler *handlers.ProgressVerificationHandler,
) {
	certsPublic := api.Group("/certs")
	certsPublic.Use(middleware.OptionalAuthenticate(authService))
	certsPublic.GET("", certificationHandler.ListCerts)
	certsPublic.GET("/:id", certificationHandler.GetByID)

	certsAdmin := api.Group("/certs")
	certsAdmin.Use(middleware.Authenticate(authService), middleware.RequireRoles(models.RoleAdmin))
	certsAdmin.POST("", certificationHandler.Create)
	certsAdmin.PUT("/:id", certificationHandler.Update)
	certsAdmin.DELETE("/:id", certificationHandler.Delete)

	certsAuth := api.Group("/certs")
	certsAuth.Use(middleware.Authenticate(authService))
	certsAuth.POST("/:id/:sub", func(c *gin.Context) {
		if c.Param("sub") != "enroll" {
			c.JSON(http.StatusNotFound, gin.H{"message": "Route not found"})
			return
		}
		if !middleware.CheckRoles(c, models.RoleStudent, models.RoleAdmin) {
			return
		}
		enrollmentHandler.EnrollForCert(c)
	})
	certsAuth.GET("/:id/:sub", func(c *gin.Context) {
		if c.Param("id") != "enrollments" {
			c.JSON(http.StatusNotFound, gin.H{"message": "Route not found"})
			return
		}
		switch c.Param("sub") {
		case "mine":
			if !middleware.CheckRoles(c, models.RoleStudent) {
				return
			}
			enrollmentHandler.ListMe(c)
		case "pending":
			if !middleware.CheckRoles(c, models.RoleMentor, models.RoleAdmin) {
				return
			}
			progressVerificationHandler.Pending(c)
		default:
			if !middleware.CheckRoles(c, models.RoleStudent, models.RoleMentor, models.RoleAdmin) {
				return
			}
			withIDParam(c, c.Param("sub"), enrollmentHandler.GetByID)
		}
	})
	certsAuth.PUT("/:id/:sub/:action", func(c *gin.Context) {
		if c.Param("id") != "enrollments" {
			c.JSON(http.StatusNotFound, gin.H{"message": "Route not found"})
			return
		}
		switch c.Param("action") {
		case "progress":
			if !middleware.CheckRoles(c, models.RoleStudent) {
				return
			}
			withIDParam(c, c.Param("sub"), progressVerificationHandler.UpdateProgress)
		case "override":
			if !middleware.CheckRoles(c, models.RoleAdmin) {
				return
			}
			withIDParam(c, c.Param("sub"), progressVerificationHandler.AdminOverrideProgress)
		default:
			c.JSON(http.StatusNotFound, gin.H{"message": "Route not found"})
		}
	})
	certsAuth.POST("/:id/:sub/:action", func(c *gin.Context) {
		if c.Param("id") != "enrollments" {
			c.JSON(http.StatusNotFound, gin.H{"message": "Route not found"})
			return
		}
		switch c.Param("action") {
		case "submit":
			if !middleware.CheckRoles(c, models.RoleStudent) {
				return
			}
			withIDParam(c, c.Param("sub"), progressVerificationHandler.SubmitProof)
		case "verify":
			if !middleware.CheckRoles(c, models.RoleMentor, models.RoleAdmin) {
				return
			}
			withIDParam(c, c.Param("sub"), progressVerificationHandler.VerifyEnrollment)
		default:
			c.JSON(http.StatusNotFound, gin.H{"message": "Route not found"})
		}
	})
	certsAuth.GET("/:id/:sub/:action", func(c *gin.Context) {
		if c.Param("id") != "enrollments" || c.Param("action") != "logs" {
			c.JSON(http.StatusNotFound, gin.H{"message": "Route not found"})
			return
		}
		if !middleware.CheckRoles(c, models.RoleStudent, models.RoleMentor, models.RoleAdmin) {
			return
		}
		withIDParam(c, c.Param("sub"), progressVerificationHandler.ProgressHistory)
	})
}

func withIDParam(c *gin.Context, value string, next gin.HandlerFunc) {
	for i := range c.Params {
		if c.Params[i].Key == "id" {
			c.Params[i].Value = value
			next(c)
			return
		}
	}
	c.Params = append(c.Params, gin.Param{Key: "id", Value: value})
	next(c)
}
