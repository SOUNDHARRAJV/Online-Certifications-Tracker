package handlers

import (
	"errors"
	"fmt"
	"log"
	"mime/multipart"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"online-certifications-tracker/backend/internal/middleware"
	"online-certifications-tracker/backend/internal/repositories"
	"online-certifications-tracker/backend/internal/services"
)

type ProgressVerificationHandler struct {
	service      *services.ProgressVerificationService
	proofStorage *services.ProofStorage
}

func NewProgressVerificationHandler(service *services.ProgressVerificationService, proofStorage ...*services.ProofStorage) *ProgressVerificationHandler {
	var storage *services.ProofStorage
	if len(proofStorage) > 0 {
		storage = proofStorage[0]
	}
	return &ProgressVerificationHandler{service: service, proofStorage: storage}
}

type progressUpdateRequest struct {
	ProgressPercent  *uint8   `json:"progress_percent"`
	CurrentModule    string   `json:"current_module"`
	CompletedModules []string `json:"completed_modules"`
	Note             string   `json:"note"`
}

type proofSubmissionRequest struct {
	ProofURL       string `json:"proof_url"`
	ProofReference string `json:"proof_reference"`
	ProofFile      string `json:"proof_file"`
}

type adminOverrideRequest struct {
	ProgressPercent  *uint8   `json:"progress_percent"`
	CurrentModule    string   `json:"current_module"`
	CompletedModules []string `json:"completed_modules"`
	Reason           string   `json:"reason"`
}

type verifyEnrollmentRequest struct {
	Action string `json:"action"`
	Remark string `json:"remark"`
}

type rejectionRequest struct {
	Reason string `json:"reason"`
}

func (h *ProgressVerificationHandler) UpdateProgress(c *gin.Context) {
	enrollmentID, ok := enrollmentID(c)
	if !ok {
		return
	}
	var request progressUpdateRequest
	if err := c.ShouldBindJSON(&request); err != nil || request.ProgressPercent == nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "progress_percent is required"})
		return
	}
	identity, _ := middleware.CurrentIdentity(c)
	record, err := h.service.UpdateProgress(
		c.Request.Context(), enrollmentID, identity.UserID, identity.Role,
		*request.ProgressPercent, request.CurrentModule, request.CompletedModules, request.Note,
	)
	switch {
	case errors.Is(err, services.ErrInvalidProgress):
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid progress fields"})
	case errors.Is(err, repositories.ErrFirstProgressZero):
		c.JSON(http.StatusBadRequest, gin.H{"message": "First progress update must be greater than 0%"})
	case errors.Is(err, repositories.ErrEnrollmentNotFound):
		c.JSON(http.StatusNotFound, gin.H{"message": "Enrollment not found"})
	case errors.Is(err, services.ErrEnrollmentForbidden):
		c.JSON(http.StatusForbidden, gin.H{"message": "Insufficient permissions"})
	case errors.Is(err, repositories.ErrProgressDecrease):
		c.JSON(http.StatusConflict, gin.H{"message": "Progress cannot decrease"})
	case errors.Is(err, repositories.ErrProgressUpdateConflict):
		c.JSON(http.StatusConflict, gin.H{"message": "Progress cannot be updated in the current enrollment state"})
	case err != nil:
		log.Printf("update progress failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Internal server error"})
	default:
		c.JSON(http.StatusCreated, gin.H{"progress": record})
	}
}

func (h *ProgressVerificationHandler) AdminOverrideProgress(c *gin.Context) {
	enrollmentID, ok := enrollmentID(c)
	if !ok {
		return
	}
	var request adminOverrideRequest
	if err := c.ShouldBindJSON(&request); err != nil || request.ProgressPercent == nil || strings.TrimSpace(request.Reason) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"message": "progress_percent and non-empty reason are required"})
		return
	}
	identity, _ := middleware.CurrentIdentity(c)
	record, err := h.service.AdminOverrideProgress(
		c.Request.Context(), enrollmentID, identity.UserID, identity.Role,
		*request.ProgressPercent, request.CurrentModule, request.CompletedModules, request.Reason,
	)
	switch {
	case errors.Is(err, services.ErrInvalidProgress):
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid progress override fields"})
	case errors.Is(err, repositories.ErrEnrollmentNotFound):
		c.JSON(http.StatusNotFound, gin.H{"message": "Enrollment not found"})
	case errors.Is(err, services.ErrEnrollmentForbidden):
		c.JSON(http.StatusForbidden, gin.H{"message": "Insufficient permissions"})
	case errors.Is(err, repositories.ErrProgressUpdateConflict):
		c.JSON(http.StatusConflict, gin.H{"message": "Verified or submitted enrollments cannot be overridden"})
	case err != nil:
		log.Printf("admin override progress failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Internal server error"})
	default:
		c.JSON(http.StatusOK, gin.H{"progress": record})
	}
}

func (h *ProgressVerificationHandler) ProgressHistory(c *gin.Context) {
	enrollmentID, ok := enrollmentID(c)
	if !ok {
		return
	}
	identity, _ := middleware.CurrentIdentity(c)
	records, err := h.service.ProgressHistory(c.Request.Context(), enrollmentID, identity.UserID, identity.Role)
	switch {
	case errors.Is(err, repositories.ErrEnrollmentNotFound):
		c.JSON(http.StatusNotFound, gin.H{"message": "Enrollment not found"})
	case errors.Is(err, services.ErrEnrollmentForbidden):
		c.JSON(http.StatusForbidden, gin.H{"message": "Insufficient permissions"})
	case err != nil:
		log.Printf("get progress history failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Internal server error"})
	default:
		c.JSON(http.StatusOK, gin.H{"progress": records})
	}
}

func (h *ProgressVerificationHandler) SubmitProof(c *gin.Context) {
	enrollmentID, ok := enrollmentID(c)
	if !ok {
		return
	}
	var proofURL, proofRef, savedProofFile string
	contentType := strings.ToLower(c.ContentType())
	if strings.HasPrefix(contentType, "multipart/form-data") {
		storage, err := h.ensureProofStorage()
		if err != nil {
			log.Printf("initialize proof storage failed: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"message": "Internal server error"})
			return
		}
		if err := c.Request.ParseMultipartForm(storage.MaxBytes()); err != nil {
			var maxBytesErr *http.MaxBytesError
			if errors.As(err, &maxBytesErr) {
				c.JSON(http.StatusRequestEntityTooLarge, gin.H{"message": "Proof file exceeds maximum allowed size"})
				return
			}
			c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid multipart proof upload"})
			return
		}
		proofURL = strings.TrimSpace(c.PostForm("proof_url"))
		proofRef = strings.TrimSpace(c.PostForm("proof_reference"))
		var fileHeader *multipart.FileHeader
		if fh, err := c.FormFile("file"); err == nil {
			fileHeader = fh
		} else if fh, err := c.FormFile("proof_file"); err == nil {
			fileHeader = fh
		}
		if fileHeader != nil {
			storedName, err := storage.ValidateAndSave(enrollmentID, fileHeader)
			if err != nil {
				switch {
				case errors.Is(err, services.ErrProofFileTooLarge):
					c.JSON(http.StatusRequestEntityTooLarge, gin.H{"message": "Proof file exceeds maximum allowed size"})
				case errors.Is(err, services.ErrProofFileEmpty), errors.Is(err, services.ErrProofFileInvalidType):
					c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
				default:
					log.Printf("save proof file failed: %v", err)
					c.JSON(http.StatusInternalServerError, gin.H{"message": "Internal server error"})
				}
				return
			}
			savedProofFile = storedName
		}
	} else {
		var request proofSubmissionRequest
		if err := c.ShouldBindJSON(&request); err != nil {
			var maxBytesErr *http.MaxBytesError
			if errors.As(err, &maxBytesErr) {
				c.JSON(http.StatusRequestEntityTooLarge, gin.H{"message": "Request body exceeds maximum allowed size"})
				return
			}
			c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid proof submission"})
			return
		}
		proofURL = strings.TrimSpace(request.ProofURL)
		proofRef = strings.TrimSpace(request.ProofReference)
		if proofURL == "" && proofRef == "" {
			proofFile := strings.TrimSpace(request.ProofFile)
			if strings.HasPrefix(proofFile, "http://") || strings.HasPrefix(proofFile, "https://") {
				proofURL = proofFile
			} else if proofFile != "" {
				proofRef = proofFile
			}
		}
	}

	identity, _ := middleware.CurrentIdentity(c)
	verification, err := h.service.SubmitProof(
		c.Request.Context(), enrollmentID, identity.UserID, identity.Role,
		proofURL, proofRef, savedProofFile,
	)
	if err != nil && savedProofFile != "" && h.proofStorage != nil {
		h.proofStorage.Delete(savedProofFile)
	}
	switch {
	case errors.Is(err, services.ErrInvalidProof):
		c.JSON(http.StatusBadRequest, gin.H{"message": "Provide a valid PDF/JPG/PNG certificate file, proof_url, or proof_reference"})
	case errors.Is(err, repositories.ErrEnrollmentNotFound):
		c.JSON(http.StatusNotFound, gin.H{"message": "Enrollment not found"})
	case errors.Is(err, services.ErrEnrollmentForbidden):
		c.JSON(http.StatusForbidden, gin.H{"message": "Insufficient permissions"})
	case errors.Is(err, repositories.ErrAlreadySubmitted):
		c.JSON(http.StatusConflict, gin.H{"message": "Completion proof has already been submitted"})
	case errors.Is(err, repositories.ErrProofNotReady):
		c.JSON(http.StatusConflict, gin.H{"message": "Enrollment must be at 100% and awaiting proof"})
	case err != nil:
		log.Printf("submit proof failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Internal server error"})
	default:
		c.JSON(http.StatusCreated, gin.H{"verification": verification})
	}
}

func (h *ProgressVerificationHandler) DownloadProof(c *gin.Context) {
	id, ok := verificationID(c)
	if !ok {
		return
	}
	storage, err := h.ensureProofStorage()
	if err != nil {
		log.Printf("initialize proof storage failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Internal server error"})
		return
	}
	identity, _ := middleware.CurrentIdentity(c)
	storedName, err := h.service.GetProofFile(c.Request.Context(), id, identity.UserID, identity.Role)
	switch {
	case errors.Is(err, repositories.ErrVerificationNotFound), errors.Is(err, services.ErrProofFileNotFound):
		c.JSON(http.StatusNotFound, gin.H{"message": "Proof file not found"})
		return
	case errors.Is(err, services.ErrEnrollmentForbidden):
		c.JSON(http.StatusForbidden, gin.H{"message": "Insufficient permissions"})
		return
	case err != nil:
		log.Printf("authorize proof file failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Internal server error"})
		return
	}

	absPath, contentType, downloadName, err := storage.Open(storedName)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"message": "Proof file not found"})
		return
	}
	disposition := "inline"
	if c.Query("download") == "1" {
		disposition = "attachment"
	}
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("Cache-Control", "private, no-store")
	c.Header("Content-Type", contentType)
	c.Header("Content-Disposition", fmt.Sprintf(`%s; filename="%s"`, disposition, downloadName))
	c.File(absPath)
}

func (h *ProgressVerificationHandler) ensureProofStorage() (*services.ProofStorage, error) {
	if h.proofStorage != nil {
		return h.proofStorage, nil
	}
	storage, err := services.NewProofStorage("data/proofs", 0)
	if err != nil {
		return nil, err
	}
	h.proofStorage = storage
	return h.proofStorage, nil
}

func (h *ProgressVerificationHandler) Pending(c *gin.Context) {
	identity, _ := middleware.CurrentIdentity(c)
	verifications, err := h.service.Pending(c.Request.Context(), identity.UserID, identity.Role)
	if err != nil {
		log.Printf("list pending verifications failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Internal server error"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"verifications": verifications})
}

func (h *ProgressVerificationHandler) GetVerification(c *gin.Context) {
	id, ok := verificationID(c)
	if !ok {
		return
	}
	identity, _ := middleware.CurrentIdentity(c)
	verification, err := h.service.GetVerification(c.Request.Context(), id, identity.UserID, identity.Role)
	switch {
	case errors.Is(err, repositories.ErrVerificationNotFound):
		c.JSON(http.StatusNotFound, gin.H{"message": "Verification not found"})
	case errors.Is(err, services.ErrEnrollmentForbidden):
		c.JSON(http.StatusForbidden, gin.H{"message": "Insufficient permissions"})
	case err != nil:
		log.Printf("get verification failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Internal server error"})
	default:
		c.JSON(http.StatusOK, gin.H{"verification": verification})
	}
}

func (h *ProgressVerificationHandler) EnrollmentVerifications(c *gin.Context) {
	id, ok := enrollmentID(c)
	if !ok {
		return
	}
	identity, _ := middleware.CurrentIdentity(c)
	verifications, err := h.service.EnrollmentVerifications(c.Request.Context(), id, identity.UserID, identity.Role)
	switch {
	case errors.Is(err, repositories.ErrEnrollmentNotFound):
		c.JSON(http.StatusNotFound, gin.H{"message": "Enrollment not found"})
	case errors.Is(err, services.ErrEnrollmentForbidden):
		c.JSON(http.StatusForbidden, gin.H{"message": "Insufficient permissions"})
	case err != nil:
		log.Printf("list enrollment verifications failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Internal server error"})
	default:
		c.JSON(http.StatusOK, gin.H{"verifications": verifications})
	}
}

func (h *ProgressVerificationHandler) History(c *gin.Context) {
	identity, _ := middleware.CurrentIdentity(c)
	verifications, err := h.service.VerificationHistory(c.Request.Context(), identity.UserID, identity.Role)
	if err != nil {
		log.Printf("list verification history failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Internal server error"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"verifications": verifications})
}

func (h *ProgressVerificationHandler) Approve(c *gin.Context) {
	h.decide(c, true)
}

func (h *ProgressVerificationHandler) VerifyEnrollment(c *gin.Context) {
	enrollmentID, ok := enrollmentID(c)
	if !ok {
		return
	}
	var request verifyEnrollmentRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid verification request body"})
		return
	}
	identity, _ := middleware.CurrentIdentity(c)
	verification, err := h.service.DecideByEnrollment(
		c.Request.Context(), enrollmentID, identity.UserID, identity.Role,
		request.Action, request.Remark,
	)
	switch {
	case errors.Is(err, services.ErrInvalidVerification):
		c.JSON(http.StatusBadRequest, gin.H{"message": "action must be verify or reject, and reject requires a non-empty remark"})
	case errors.Is(err, repositories.ErrEnrollmentNotFound):
		c.JSON(http.StatusNotFound, gin.H{"message": "Enrollment not found"})
	case errors.Is(err, services.ErrEnrollmentForbidden):
		c.JSON(http.StatusForbidden, gin.H{"message": "Insufficient permissions"})
	case errors.Is(err, repositories.ErrVerificationConflict):
		c.JSON(http.StatusConflict, gin.H{"message": "Enrollment is not in submitted state or verification was already decided"})
	case err != nil:
		log.Printf("verify enrollment failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Internal server error"})
	default:
		c.JSON(http.StatusOK, gin.H{"verification": verification})
	}
}

func (h *ProgressVerificationHandler) Reject(c *gin.Context) {
	var request rejectionRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "A rejection reason is required"})
		return
	}
	h.decideWithReason(c, false, request.Reason)
}

func (h *ProgressVerificationHandler) decide(c *gin.Context, approve bool) {
	h.decideWithReason(c, approve, "")
}

func (h *ProgressVerificationHandler) decideWithReason(c *gin.Context, approve bool, reason string) {
	id, ok := verificationID(c)
	if !ok {
		return
	}
	identity, _ := middleware.CurrentIdentity(c)
	verification, err := h.service.Decide(
		c.Request.Context(), id, identity.UserID, identity.Role, approve, reason,
	)
	switch {
	case errors.Is(err, services.ErrInvalidVerification):
		c.JSON(http.StatusBadRequest, gin.H{"message": "A rejection reason is required"})
	case errors.Is(err, repositories.ErrVerificationNotFound):
		c.JSON(http.StatusNotFound, gin.H{"message": "Verification not found"})
	case errors.Is(err, services.ErrEnrollmentForbidden):
		c.JSON(http.StatusForbidden, gin.H{"message": "Insufficient permissions"})
	case errors.Is(err, repositories.ErrVerificationConflict):
		c.JSON(http.StatusConflict, gin.H{"message": "Verification has already been decided"})
	case err != nil:
		log.Printf("record verification decision failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Internal server error"})
	default:
		c.JSON(http.StatusOK, gin.H{"verification": verification})
	}
}

func verificationID(c *gin.Context) (uint64, bool) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Verification ID must be a positive integer"})
		return 0, false
	}
	return id, true
}
