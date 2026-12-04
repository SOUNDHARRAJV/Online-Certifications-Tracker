package handlers

import (
	"errors"
	"log"
	"math"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"online-certifications-tracker/backend/internal/middleware"
	"online-certifications-tracker/backend/internal/repositories"
	"online-certifications-tracker/backend/internal/services"
)

const (
	defaultEnrollmentPageSize = 20
	maxEnrollmentPageSize     = 100
)

type EnrollmentHandler struct {
	enrollments *services.EnrollmentService
}

func NewEnrollmentHandler(enrollments *services.EnrollmentService) *EnrollmentHandler {
	return &EnrollmentHandler{enrollments: enrollments}
}

type createEnrollmentRequest struct {
	CertificationID uint64 `json:"certification_id"`
}

type enrollmentStatusRequest struct {
	Status string `json:"status"`
}

func (h *EnrollmentHandler) Create(c *gin.Context) {
	var request createEnrollmentRequest
	if err := c.ShouldBindJSON(&request); err != nil || request.CertificationID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "A valid certification_id is required"})
		return
	}
	identity, _ := middleware.CurrentIdentity(c)
	enrollment, err := h.enrollments.Enroll(c.Request.Context(), identity.UserID, request.CertificationID)
	switch {
	case errors.Is(err, services.ErrInvalidEnrollmentInput):
		c.JSON(http.StatusBadRequest, gin.H{"message": "A valid certification_id is required"})
	case errors.Is(err, repositories.ErrCertificationUnavailable):
		c.JSON(http.StatusNotFound, gin.H{"message": "Active certification not found"})
	case errors.Is(err, repositories.ErrEnrollmentAlreadyExists):
		c.JSON(http.StatusConflict, gin.H{"message": "An active enrollment already exists"})
	case err != nil:
		log.Printf("create enrollment failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Internal server error"})
	default:
		c.JSON(http.StatusCreated, gin.H{"enrollment": enrollment})
	}
}

func (h *EnrollmentHandler) ListMe(c *gin.Context) {
	h.list(c, false)
}

func (h *EnrollmentHandler) StudentDashboard(c *gin.Context) {
	identity, _ := middleware.CurrentIdentity(c)
	dashboard, activity, err := h.enrollments.StudentDashboard(c.Request.Context(), identity.UserID)
	if err != nil {
		log.Printf("load student dashboard failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Internal server error"})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"dashboard":       dashboard,
		"recent_activity": activity,
	})
}

func (h *EnrollmentHandler) History(c *gin.Context) {
	h.list(c, true)
}

func (h *EnrollmentHandler) list(c *gin.Context, includeInactive bool) {
	identity, _ := middleware.CurrentIdentity(c)
	page, err := parsePositiveInt64(c.DefaultQuery("page", "1"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Page must be a positive integer"})
		return
	}
	pageSize, err := parsePositiveInt64(c.DefaultQuery("page_size", strconv.Itoa(defaultEnrollmentPageSize)))
	if err != nil || pageSize > maxEnrollmentPageSize {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Page size must be between 1 and 100"})
		return
	}
	if page-1 > math.MaxInt64/pageSize {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Page is too large"})
		return
	}
	result, err := h.enrollments.List(c.Request.Context(), identity.UserID, includeInactive, page, int(pageSize))
	if err != nil {
		log.Printf("list enrollments failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Internal server error"})
		return
	}
	totalPages := int64(0)
	if result.Total > 0 {
		totalPages = (result.Total-1)/pageSize + 1
	}
	c.JSON(http.StatusOK, gin.H{
		"enrollments": result.Enrollments,
		"pagination": gin.H{
			"page":        result.Page,
			"page_size":   result.PageSize,
			"total":       result.Total,
			"total_pages": totalPages,
		},
	})
}

func (h *EnrollmentHandler) GetByID(c *gin.Context) {
	id, ok := enrollmentID(c)
	if !ok {
		return
	}
	identity, _ := middleware.CurrentIdentity(c)
	enrollment, err := h.enrollments.GetAuthorized(c.Request.Context(), id, identity.UserID, identity.Role)
	switch {
	case errors.Is(err, repositories.ErrEnrollmentNotFound):
		c.JSON(http.StatusNotFound, gin.H{"message": "Enrollment not found"})
	case errors.Is(err, services.ErrEnrollmentForbidden):
		c.JSON(http.StatusForbidden, gin.H{"message": "Insufficient permissions"})
	case err != nil:
		log.Printf("get enrollment failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Internal server error"})
	default:
		c.JSON(http.StatusOK, gin.H{"enrollment": enrollment})
	}
}

func (h *EnrollmentHandler) SetStatus(c *gin.Context) {
	id, ok := enrollmentID(c)
	if !ok {
		return
	}
	var request enrollmentStatusRequest
	if err := c.ShouldBindJSON(&request); err != nil || strings.TrimSpace(request.Status) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"message": "A valid status is required"})
		return
	}
	target := strings.ToLower(strings.TrimSpace(request.Status))
	if !validEnrollmentStatus(target) {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Unsupported enrollment status"})
		return
	}
	identity, _ := middleware.CurrentIdentity(c)
	enrollment, err := h.enrollments.ChangeStatus(
		c.Request.Context(), id, identity.UserID, identity.Role, target,
	)
	switch {
	case errors.Is(err, repositories.ErrEnrollmentNotFound):
		c.JSON(http.StatusNotFound, gin.H{"message": "Enrollment not found"})
	case errors.Is(err, services.ErrEnrollmentForbidden):
		c.JSON(http.StatusForbidden, gin.H{"message": "Insufficient permissions"})
	case errors.Is(err, services.ErrInvalidStatusTransition):
		c.JSON(http.StatusConflict, gin.H{"message": "Invalid enrollment status transition"})
	case errors.Is(err, repositories.ErrEnrollmentChanged):
		c.JSON(http.StatusConflict, gin.H{"message": "Enrollment status changed; reload and try again"})
	case err != nil:
		log.Printf("update enrollment status failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Internal server error"})
	default:
		c.JSON(http.StatusOK, gin.H{"enrollment": enrollment})
	}
}

func enrollmentID(c *gin.Context) (uint64, bool) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Enrollment ID must be a positive integer"})
		return 0, false
	}
	return id, true
}

func validEnrollmentStatus(status string) bool {
	switch status {
	case "enrolled", "in_progress", "submitted", "verified", "rejected", "cancelled", "withdrawn":
		return true
	default:
		return false
	}
}
