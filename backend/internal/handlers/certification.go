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
	defaultCertificationPageSize = 20
	maxCertificationPageSize     = 100
)

type CertificationHandler struct {
	certifications *services.CertificationService
}

func NewCertificationHandler(certifications *services.CertificationService) *CertificationHandler {
	return &CertificationHandler{certifications: certifications}
}

type createCertificationRequest struct {
	Title          string   `json:"title"`
	Description    string   `json:"description"`
	Provider       string   `json:"provider"`
	Category       string   `json:"category"`
	Difficulty     string   `json:"difficulty"`
	Duration       float64  `json:"duration"`
	Skills         []string `json:"skills"`
	URL            string   `json:"url"`
	ImageURL       string   `json:"image_url"`
	EnrollmentOpen *uint8   `json:"enrollment_open"`
	Status         *uint8   `json:"status"`
}

type updateCertificationRequest struct {
	Title          *string   `json:"title"`
	Description    *string   `json:"description"`
	Provider       *string   `json:"provider"`
	Category       *string   `json:"category"`
	Difficulty     *string   `json:"difficulty"`
	Duration       *float64  `json:"duration"`
	Skills         *[]string `json:"skills"`
	URL            *string   `json:"url"`
	ImageURL       *string   `json:"image_url"`
	EnrollmentOpen *uint8    `json:"enrollment_open"`
	Status         *uint8    `json:"status"`
}

type certificationStatusRequest struct {
	Status *uint8 `json:"status"`
}

func (h *CertificationHandler) Create(c *gin.Context) {
	identity, ok := middleware.CurrentIdentity(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "Authentication required"})
		return
	}

	var request createCertificationRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid request body"})
		return
	}
	status, enrollmentOpen := uint8(1), uint8(1)
	if request.Status != nil {
		status = *request.Status
	}
	if request.EnrollmentOpen != nil {
		enrollmentOpen = *request.EnrollmentOpen
	}
	certification, err := h.certifications.Create(c.Request.Context(), services.CreateCertificationInput{
		Title:          request.Title,
		Description:    request.Description,
		Provider:       request.Provider,
		Category:       request.Category,
		Difficulty:     request.Difficulty,
		Duration:       request.Duration,
		Skills:         request.Skills,
		URL:            request.URL,
		ImageURL:       request.ImageURL,
		EnrollmentOpen: enrollmentOpen,
		Status:         status,
		CreatedBy:      identity.UserID,
	})
	if errors.Is(err, services.ErrInvalidCertification) {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid certification fields"})
		return
	}
	if err != nil {
		log.Printf("create certification failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Internal server error"})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"certification": certification})
}

func (h *CertificationHandler) List(c *gin.Context) {
	h.listWithScope(c, false)
}

func (h *CertificationHandler) ListCerts(c *gin.Context) {
	h.listWithScope(c, true)
}

func (h *CertificationHandler) listWithScope(c *gin.Context, defaultAllForAdmin bool) {
	filter := repositories.CertificationFilter{Status: 1, SortBy: "created_at", SortOrder: "desc"}
	search := strings.TrimSpace(c.Query("search"))
	if len(search) > 255 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Search must be 255 characters or fewer"})
		return
	}
	filter.Search = search
	filter.Category = strings.TrimSpace(c.Query("category"))
	filter.Provider = strings.TrimSpace(c.Query("provider"))
	filter.Difficulty = strings.ToLower(strings.TrimSpace(c.Query("difficulty")))
	if filter.Difficulty != "" && filter.Difficulty != "beginner" &&
		filter.Difficulty != "intermediate" && filter.Difficulty != "advanced" {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid difficulty filter"})
		return
	}

	identity, authenticated := middleware.CurrentIdentity(c)
	isAdmin := authenticated && identity.Role == models.RoleAdmin

	if rawStatus := strings.TrimSpace(c.Query("status")); rawStatus != "" {
		if strings.EqualFold(rawStatus, "all") {
			if !isAdmin {
				c.JSON(http.StatusForbidden, gin.H{"message": "Insufficient permissions"})
				return
			}
			filter.IncludeAllStatuses = true
		} else {
			status, err := parseCertificationStatus(rawStatus)
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"message": "Status must be active or inactive"})
				return
			}
			if status == 0 && !isAdmin {
				c.JSON(http.StatusForbidden, gin.H{"message": "Insufficient permissions"})
				return
			}
			filter.Status = status
		}
	} else if defaultAllForAdmin && isAdmin {
		filter.IncludeAllStatuses = true
	}

	if !isAdmin {
		open := uint8(1)
		filter.EnrollmentOpen = &open
	} else if rawOpen := strings.TrimSpace(c.Query("enrollment_open")); rawOpen != "" {
		openVal, err := strconv.ParseUint(rawOpen, 10, 8)
		if err != nil || openVal > 1 {
			c.JSON(http.StatusBadRequest, gin.H{"message": "enrollment_open must be 0 or 1"})
			return
		}
		open := uint8(openVal)
		filter.EnrollmentOpen = &open
	}

	if rawSort := strings.TrimSpace(c.Query("sort")); rawSort != "" {
		if rawSort != "name" && rawSort != "created_at" {
			c.JSON(http.StatusBadRequest, gin.H{"message": "Sort must be name or created_at"})
			return
		}
		filter.SortBy = rawSort
	}
	if rawOrder := strings.TrimSpace(c.Query("order")); rawOrder != "" {
		order := strings.ToLower(rawOrder)
		if order != "asc" && order != "desc" {
			c.JSON(http.StatusBadRequest, gin.H{"message": "Order must be asc or desc"})
			return
		}
		filter.SortOrder = order
	}

	page, err := parsePositiveInt64(c.DefaultQuery("page", "1"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Page must be a positive integer"})
		return
	}
	pageSize, err := parsePositiveInt64(c.DefaultQuery("page_size", strconv.Itoa(defaultCertificationPageSize)))
	if err != nil || pageSize > maxCertificationPageSize {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Page size must be between 1 and 100"})
		return
	}
	if page-1 > math.MaxInt64/pageSize {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Page is too large"})
		return
	}
	filter.Limit = int(pageSize)
	filter.Offset = (page - 1) * pageSize

	result, err := h.certifications.List(c.Request.Context(), filter, page)
	if err != nil {
		log.Printf("list certifications failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Internal server error"})
		return
	}
	totalPages := int64(0)
	if result.Total > 0 {
		totalPages = (result.Total-1)/pageSize + 1
	}
	c.JSON(http.StatusOK, gin.H{
		"certifications": result.Certifications,
		"pagination": gin.H{
			"page":        result.Page,
			"page_size":   result.PageSize,
			"total":       result.Total,
			"total_pages": totalPages,
		},
	})
}

func (h *CertificationHandler) GetByID(c *gin.Context) {
	id, ok := certificationID(c)
	if !ok {
		return
	}
	certification, err := h.certifications.GetByID(c.Request.Context(), id)
	if errors.Is(err, repositories.ErrCertificationNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"message": "Certification not found"})
		return
	}
	if err != nil {
		log.Printf("get certification failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Internal server error"})
		return
	}
	identity, authenticated := middleware.CurrentIdentity(c)
	if certification.Status == 0 && (!authenticated || identity.Role != models.RoleAdmin) {
		c.JSON(http.StatusNotFound, gin.H{"message": "Certification not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"certification": certification})
}

func (h *CertificationHandler) Update(c *gin.Context) {
	id, ok := certificationID(c)
	if !ok {
		return
	}
	var request updateCertificationRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid request body"})
		return
	}
	certification, err := h.certifications.Update(c.Request.Context(), id, repositories.CertificationUpdate{
		Title:          request.Title,
		Description:    request.Description,
		Provider:       request.Provider,
		Category:       request.Category,
		Difficulty:     request.Difficulty,
		Duration:       request.Duration,
		Skills:         request.Skills,
		URL:            request.URL,
		ImageURL:       request.ImageURL,
		EnrollmentOpen: request.EnrollmentOpen,
		Status:         request.Status,
	})
	if errors.Is(err, services.ErrInvalidCertification) {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid certification fields"})
		return
	}
	if errors.Is(err, repositories.ErrCertificationNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"message": "Certification not found"})
		return
	}
	if err != nil {
		log.Printf("update certification failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Internal server error"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"certification": certification})
}

func (h *CertificationHandler) SetStatus(c *gin.Context) {
	id, ok := certificationID(c)
	if !ok {
		return
	}
	var request certificationStatusRequest
	if err := c.ShouldBindJSON(&request); err != nil || request.Status == nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "A valid status is required"})
		return
	}
	certification, err := h.certifications.SetStatus(c.Request.Context(), id, *request.Status)
	if errors.Is(err, services.ErrInvalidCertification) {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Status must be 0 or 1"})
		return
	}
	if errors.Is(err, repositories.ErrCertificationNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"message": "Certification not found"})
		return
	}
	if err != nil {
		log.Printf("change certification status failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Internal server error"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"certification": certification})
}

func (h *CertificationHandler) Delete(c *gin.Context) {
	id, ok := certificationID(c)
	if !ok {
		return
	}
	if _, err := h.certifications.SetStatus(c.Request.Context(), id, 0); errors.Is(err, repositories.ErrCertificationNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"message": "Certification not found"})
		return
	} else if err != nil {
		log.Printf("deactivate certification failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Internal server error"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Certification deactivated"})
}

func certificationID(c *gin.Context) (uint64, bool) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Certification ID must be a positive integer"})
		return 0, false
	}
	return id, true
}

func parsePositiveInt64(value string) (int64, error) {
	parsed, err := strconv.ParseInt(value, 10, 64)
	if err != nil || parsed < 1 {
		return 0, errors.New("value must be a positive integer")
	}
	return parsed, nil
}

func parseCertificationStatus(value string) (uint8, error) {
	switch strings.ToLower(value) {
	case "active", "1":
		return 1, nil
	case "inactive", "0":
		return 0, nil
	default:
		return 0, errors.New("invalid certification status")
	}
}
