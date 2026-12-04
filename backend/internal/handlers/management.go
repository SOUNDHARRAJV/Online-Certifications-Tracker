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
	"online-certifications-tracker/backend/internal/models"
	"online-certifications-tracker/backend/internal/repositories"
	"online-certifications-tracker/backend/internal/services"
)

const (
	defaultManagementPageSize = 20
	maxManagementPageSize     = 100
)

type ManagementHandler struct {
	management *services.ManagementService
}

func NewManagementHandler(management *services.ManagementService) *ManagementHandler {
	return &ManagementHandler{management: management}
}

type assignmentRequest struct {
	MentorID  uint64 `json:"mentor_id"`
	StudentID uint64 `json:"student_id"`
}

type userStatusRequest struct {
	Status *uint8 `json:"status"`
}

type userRoleRequest struct {
	Role models.UserRole `json:"role"`
}

func (h *ManagementHandler) AdminDashboard(c *gin.Context) {
	dashboard, err := h.management.AdminDashboard(c.Request.Context())
	if err != nil {
		log.Printf("load admin dashboard failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Internal server error"})
		return
	}
	activity, err := h.management.RecentPlatformActivity(c.Request.Context(), 10)
	if err != nil {
		log.Printf("load platform activity failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Internal server error"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"dashboard": dashboard, "recent_activity": activity})
}

func (h *ManagementHandler) ListUsers(c *gin.Context) {
	page, pageSize, offset, ok := managementPagination(c)
	if !ok {
		return
	}
	role := models.UserRole(strings.TrimSpace(c.Query("role")))
	if role != "" && !models.IsValidRole(role) {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Role filter must be student, mentor, or admin"})
		return
	}
	search := strings.TrimSpace(c.Query("search"))
	if len(search) > 254 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Search must be at most 254 characters"})
		return
	}
	users, total, err := h.management.ListUsers(c.Request.Context(), search, role, pageSize, offset)
	if err != nil {
		log.Printf("list users failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Internal server error"})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"users":      users,
		"pagination": managementPaginationResponse(page, pageSize, total),
	})
}

func (h *ManagementHandler) GetUser(c *gin.Context) {
	id, ok := positivePathID(c, "id")
	if !ok {
		return
	}
	user, err := h.management.GetUser(c.Request.Context(), id)
	if errors.Is(err, repositories.ErrUserNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"message": "User not found"})
		return
	}
	if err != nil {
		log.Printf("get user failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Internal server error"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"user": user})
}

func (h *ManagementHandler) SetUserStatus(c *gin.Context) {
	id, ok := positivePathID(c, "id")
	if !ok {
		return
	}
	var request userStatusRequest
	if err := c.ShouldBindJSON(&request); err != nil || request.Status == nil || *request.Status > 1 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Status must be 0 or 1"})
		return
	}
	identity, _ := middleware.CurrentIdentity(c)
	err := h.management.SetUserStatus(c.Request.Context(), identity.UserID, id, *request.Status)
	switch {
	case errors.Is(err, services.ErrSelfModification):
		c.JSON(http.StatusConflict, gin.H{"message": "Administrators cannot deactivate their own account"})
	case errors.Is(err, repositories.ErrLastAdmin):
		c.JSON(http.StatusConflict, gin.H{"message": "The last active administrator cannot be deactivated"})
	case errors.Is(err, repositories.ErrUserNotFound):
		c.JSON(http.StatusNotFound, gin.H{"message": "User not found"})
	case err != nil:
		log.Printf("update user status failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Internal server error"})
	default:
		c.Status(http.StatusNoContent)
	}
}

func (h *ManagementHandler) SetUserRole(c *gin.Context) {
	id, ok := positivePathID(c, "id")
	if !ok {
		return
	}
	var request userRoleRequest
	if err := c.ShouldBindJSON(&request); err != nil || !models.IsValidRole(request.Role) {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Role must be student, mentor, or admin"})
		return
	}
	identity, _ := middleware.CurrentIdentity(c)
	err := h.management.SetUserRole(c.Request.Context(), identity.UserID, id, request.Role)
	switch {
	case errors.Is(err, services.ErrSelfModification):
		c.JSON(http.StatusConflict, gin.H{"message": "Administrators cannot change their own role"})
	case errors.Is(err, repositories.ErrLastAdmin):
		c.JSON(http.StatusConflict, gin.H{"message": "The last active administrator cannot lose administrator privileges"})
	case errors.Is(err, repositories.ErrUserHasAssignment):
		c.JSON(http.StatusConflict, gin.H{"message": "End active mentor assignments before changing this user's role"})
	case errors.Is(err, repositories.ErrUserNotFound):
		c.JSON(http.StatusNotFound, gin.H{"message": "User not found"})
	case err != nil:
		log.Printf("update user role failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Internal server error"})
	default:
		c.Status(http.StatusNoContent)
	}
}

func (h *ManagementHandler) CreateAssignment(c *gin.Context) {
	var request assignmentRequest
	if err := c.ShouldBindJSON(&request); err != nil || request.MentorID == 0 || request.StudentID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Valid mentor_id and student_id are required"})
		return
	}
	assignment, err := h.management.CreateAssignment(
		c.Request.Context(), request.MentorID, request.StudentID,
	)
	switch {
	case errors.Is(err, services.ErrInvalidManagementInput):
		c.JSON(http.StatusBadRequest, gin.H{"message": "Mentor and student must be different users"})
	case errors.Is(err, repositories.ErrAssignmentExists):
		c.JSON(http.StatusConflict, gin.H{"message": "Mentor is already assigned to this student"})
	case errors.Is(err, repositories.ErrUserNotFound):
		c.JSON(http.StatusUnprocessableEntity, gin.H{"message": "Active mentor and student accounts with matching roles are required"})
	case err != nil:
		log.Printf("create mentor assignment failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Internal server error"})
	default:
		c.JSON(http.StatusCreated, gin.H{"assignment": assignment})
	}
}

func (h *ManagementHandler) ListAssignments(c *gin.Context) {
	page, pageSize, offset, ok := managementPagination(c)
	if !ok {
		return
	}
	assignments, total, err := h.management.ListAssignments(c.Request.Context(), pageSize, offset)
	if err != nil {
		log.Printf("list mentor assignments failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Internal server error"})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"assignments": assignments,
		"pagination":  managementPaginationResponse(page, pageSize, total),
	})
}

func (h *ManagementHandler) EndAssignment(c *gin.Context) {
	id, ok := positivePathID(c, "id")
	if !ok {
		return
	}
	err := h.management.EndAssignment(c.Request.Context(), id)
	switch {
	case errors.Is(err, repositories.ErrAssignmentNotFound):
		c.JSON(http.StatusNotFound, gin.H{"message": "Active mentor assignment not found"})
	case err != nil:
		log.Printf("end mentor assignment failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Internal server error"})
	default:
		c.Status(http.StatusNoContent)
	}
}

func (h *ManagementHandler) MentorDashboard(c *gin.Context) {
	identity, _ := middleware.CurrentIdentity(c)
	dashboard, err := h.management.MentorDashboard(c.Request.Context(), identity.UserID)
	if err != nil {
		log.Printf("load mentor dashboard failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Internal server error"})
		return
	}
	progress, err := h.management.MentorRecentProgress(c.Request.Context(), identity.UserID, 10)
	if err != nil {
		log.Printf("load recent mentor progress failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Internal server error"})
		return
	}
	attention, err := h.management.StudentsNeedingAttention(c.Request.Context(), identity.UserID, 10)
	if err != nil {
		log.Printf("load students requiring attention failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Internal server error"})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"dashboard":                    dashboard,
		"recent_student_progress":      progress,
		"students_requiring_attention": attention,
	})
}

func (h *ManagementHandler) MentorStudents(c *gin.Context) {
	identity, _ := middleware.CurrentIdentity(c)
	page, pageSize, offset, ok := managementPagination(c)
	if !ok {
		return
	}
	students, total, err := h.management.MentorStudents(
		c.Request.Context(), identity.UserID, pageSize, offset,
	)
	if err != nil {
		log.Printf("list assigned students failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Internal server error"})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"students":   students,
		"pagination": managementPaginationResponse(page, pageSize, total),
	})
}

func (h *ManagementHandler) MentorStudent(c *gin.Context) {
	studentID, ok := positivePathID(c, "id")
	if !ok {
		return
	}
	identity, _ := middleware.CurrentIdentity(c)
	student, err := h.management.MentorStudent(c.Request.Context(), identity.UserID, studentID)
	if errors.Is(err, repositories.ErrUserNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"message": "Assigned student not found"})
		return
	}
	if err != nil {
		log.Printf("get assigned student failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Internal server error"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"student": student})
}

func managementPagination(c *gin.Context) (int64, int, int64, bool) {
	page, err := parsePositiveInt64(c.DefaultQuery("page", "1"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Page must be a positive integer"})
		return 0, 0, 0, false
	}
	pageSize, err := parsePositiveInt64(c.DefaultQuery("page_size", strconv.Itoa(defaultManagementPageSize)))
	if err != nil || pageSize > maxManagementPageSize {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Page size must be between 1 and 100"})
		return 0, 0, 0, false
	}
	if page-1 > math.MaxInt64/pageSize {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Page is too large"})
		return 0, 0, 0, false
	}
	return page, int(pageSize), (page - 1) * pageSize, true
}

func managementPaginationResponse(page int64, pageSize int, total int64) gin.H {
	pageCount := int64(0)
	if total > 0 {
		pageCount = (total-1)/int64(pageSize) + 1
	}
	return gin.H{"page": page, "page_size": pageSize, "total": total, "total_pages": pageCount}
}

func positivePathID(c *gin.Context, parameter string) (uint64, bool) {
	id, err := strconv.ParseUint(c.Param(parameter), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": parameter + " must be a positive integer"})
		return 0, false
	}
	return id, true
}
