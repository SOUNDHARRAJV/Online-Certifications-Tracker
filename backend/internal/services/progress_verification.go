package services

import (
	"context"
	"errors"
	"net/url"
	"strings"

	"online-certifications-tracker/backend/internal/models"
	"online-certifications-tracker/backend/internal/repositories"
)

var (
	ErrInvalidProgress     = errors.New("invalid progress input")
	ErrInvalidProof        = errors.New("invalid proof input")
	ErrInvalidVerification = errors.New("invalid verification decision")
)

type ProgressVerificationStore interface {
	UpdateProgress(context.Context, uint64, uint64, uint8, string, []string, string) (*models.ProgressRecord, error)
	AdminOverrideProgress(context.Context, uint64, uint64, uint8, string, []string, string) (*models.ProgressRecord, error)
	ProgressHistory(context.Context, uint64) ([]models.ProgressRecord, error)
	SubmitProof(context.Context, uint64, uint64, string, string, string) (*models.Verification, error)
	ListPendingVerifications(context.Context, uint64, bool) ([]models.Verification, error)
	GetVerification(context.Context, uint64) (*models.Verification, error)
	DecideVerification(context.Context, uint64, uint64, bool, bool, string) error
	DecideVerificationByEnrollment(context.Context, uint64, uint64, bool, bool, string) (uint64, error)
	ListEnrollmentVerifications(context.Context, uint64) ([]models.VerificationHistoryItem, error)
	ListVerificationHistory(context.Context, uint64, bool) ([]models.VerificationHistoryItem, error)
}

type ProgressVerificationService struct {
	store       ProgressVerificationStore
	enrollments *EnrollmentService
}

func NewProgressVerificationService(store ProgressVerificationStore, enrollments *EnrollmentService) *ProgressVerificationService {
	return &ProgressVerificationService{store: store, enrollments: enrollments}
}

func (s *ProgressVerificationService) UpdateProgress(
	ctx context.Context,
	enrollmentID, actorID uint64,
	role models.UserRole,
	progress uint8,
	currentModule string,
	completedModules []string,
	note string,
) (*models.ProgressRecord, error) {
	if role != models.RoleStudent || progress > 100 || len(currentModule) > 255 ||
		len(note) > 5000 || len(completedModules) > 200 {
		return nil, ErrInvalidProgress
	}
	for _, module := range completedModules {
		if strings.TrimSpace(module) == "" || len(module) > 255 {
			return nil, ErrInvalidProgress
		}
	}
	if _, err := s.enrollments.GetAuthorized(ctx, enrollmentID, actorID, role); err != nil {
		return nil, err
	}
	if completedModules == nil {
		completedModules = []string{}
	}
	return s.store.UpdateProgress(ctx, enrollmentID, actorID, progress,
		strings.TrimSpace(currentModule), completedModules, strings.TrimSpace(note))
}

func (s *ProgressVerificationService) AdminOverrideProgress(
	ctx context.Context,
	enrollmentID, adminID uint64,
	role models.UserRole,
	progress uint8,
	currentModule string,
	completedModules []string,
	reason string,
) (*models.ProgressRecord, error) {
	if role != models.RoleAdmin {
		return nil, ErrEnrollmentForbidden
	}
	trimmedReason := strings.TrimSpace(reason)
	if progress > 100 || trimmedReason == "" || len(trimmedReason) > 5000 ||
		len(currentModule) > 255 || len(completedModules) > 200 {
		return nil, ErrInvalidProgress
	}
	for _, module := range completedModules {
		if strings.TrimSpace(module) == "" || len(module) > 255 {
			return nil, ErrInvalidProgress
		}
	}
	if completedModules == nil {
		completedModules = []string{}
	}
	return s.store.AdminOverrideProgress(
		ctx, enrollmentID, adminID, progress,
		strings.TrimSpace(currentModule), completedModules, trimmedReason,
	)
}

func (s *ProgressVerificationService) ProgressHistory(
	ctx context.Context,
	enrollmentID, actorID uint64,
	role models.UserRole,
) ([]models.ProgressRecord, error) {
	if _, err := s.enrollments.GetAuthorized(ctx, enrollmentID, actorID, role); err != nil {
		return nil, err
	}
	return s.store.ProgressHistory(ctx, enrollmentID)
}

func (s *ProgressVerificationService) SubmitProof(
	ctx context.Context,
	enrollmentID, actorID uint64,
	role models.UserRole,
	proofURL, proofReference, proofFile string,
) (*models.Verification, error) {
	proofURL = strings.TrimSpace(proofURL)
	proofReference = strings.TrimSpace(proofReference)
	proofFile = strings.TrimSpace(proofFile)
	if role != models.RoleStudent || len(proofURL) > 2048 || len(proofReference) > 255 || len(proofFile) > 512 ||
		(proofURL == "" && proofReference == "" && proofFile == "") ||
		(proofURL != "" && !isHTTPURL(proofURL)) ||
		(proofFile != "" && !safeStoredProofNameRegex.MatchString(proofFile)) {
		return nil, ErrInvalidProof
	}
	if _, err := s.enrollments.GetAuthorized(ctx, enrollmentID, actorID, role); err != nil {
		return nil, err
	}
	return s.store.SubmitProof(ctx, enrollmentID, actorID, proofURL, proofReference, proofFile)
}

func (s *ProgressVerificationService) GetProofFile(
	ctx context.Context,
	verificationID, actorID uint64,
	role models.UserRole,
) (string, error) {
	verification, err := s.GetVerification(ctx, verificationID, actorID, role)
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(verification.ProofFile) == "" {
		return "", ErrProofFileNotFound
	}
	return verification.ProofFile, nil
}

func (s *ProgressVerificationService) Pending(
	ctx context.Context,
	actorID uint64,
	role models.UserRole,
) ([]models.Verification, error) {
	if role != models.RoleMentor && role != models.RoleAdmin {
		return nil, ErrEnrollmentForbidden
	}
	return s.store.ListPendingVerifications(ctx, actorID, role == models.RoleAdmin)
}

func (s *ProgressVerificationService) GetVerification(
	ctx context.Context,
	id, actorID uint64,
	role models.UserRole,
) (*models.Verification, error) {
	verification, err := s.store.GetVerification(ctx, id)
	if err != nil {
		return nil, err
	}
	switch role {
	case models.RoleAdmin:
		return verification, nil
	case models.RoleStudent:
		if verification.StudentID != actorID {
			return nil, ErrEnrollmentForbidden
		}
	case models.RoleMentor:
		assigned, err := s.enrollments.IsMentorAssigned(ctx, actorID, verification.StudentID)
		if err != nil {
			return nil, err
		}
		if !assigned {
			return nil, ErrEnrollmentForbidden
		}
	default:
		return nil, ErrEnrollmentForbidden
	}
	return verification, nil
}

func (s *ProgressVerificationService) Decide(
	ctx context.Context,
	id, reviewerID uint64,
	role models.UserRole,
	approve bool,
	rejectionReason string,
) (*models.Verification, error) {
	rejectionReason = strings.TrimSpace(rejectionReason)
	if (role != models.RoleMentor && role != models.RoleAdmin) ||
		(!approve && (rejectionReason == "" || len(rejectionReason) > 5000)) ||
		(approve && rejectionReason != "") {
		return nil, ErrInvalidVerification
	}
	if err := s.store.DecideVerification(
		ctx, id, reviewerID, role == models.RoleAdmin, approve, rejectionReason,
	); err != nil {
		if errors.Is(err, repositories.ErrMentorNotAssigned) {
			return nil, ErrEnrollmentForbidden
		}
		return nil, err
	}
	return s.store.GetVerification(ctx, id)
}

func (s *ProgressVerificationService) DecideByEnrollment(
	ctx context.Context,
	enrollmentID, reviewerID uint64,
	role models.UserRole,
	action, remark string,
) (*models.Verification, error) {
	if role != models.RoleMentor && role != models.RoleAdmin {
		return nil, ErrEnrollmentForbidden
	}
	normalizedAction := strings.ToLower(strings.TrimSpace(action))
	trimmedRemark := strings.TrimSpace(remark)
	var approve bool
	switch normalizedAction {
	case "verify":
		approve = true
		trimmedRemark = ""
	case "reject":
		approve = false
		if trimmedRemark == "" || len(trimmedRemark) > 5000 {
			return nil, ErrInvalidVerification
		}
	default:
		return nil, ErrInvalidVerification
	}

	verificationID, err := s.store.DecideVerificationByEnrollment(
		ctx, enrollmentID, reviewerID, role == models.RoleAdmin, approve, trimmedRemark,
	)
	if err != nil {
		if errors.Is(err, repositories.ErrMentorNotAssigned) {
			return nil, ErrEnrollmentForbidden
		}
		return nil, err
	}
	return s.store.GetVerification(ctx, verificationID)
}

func (s *ProgressVerificationService) EnrollmentVerifications(
	ctx context.Context,
	enrollmentID, actorID uint64,
	role models.UserRole,
) ([]models.VerificationHistoryItem, error) {
	if _, err := s.enrollments.GetAuthorized(ctx, enrollmentID, actorID, role); err != nil {
		return nil, err
	}
	return s.store.ListEnrollmentVerifications(ctx, enrollmentID)
}

func (s *ProgressVerificationService) VerificationHistory(
	ctx context.Context,
	actorID uint64,
	role models.UserRole,
) ([]models.VerificationHistoryItem, error) {
	if role != models.RoleMentor && role != models.RoleAdmin {
		return nil, ErrEnrollmentForbidden
	}
	return s.store.ListVerificationHistory(ctx, actorID, role == models.RoleAdmin)
}

func isHTTPURL(value string) bool {
	parsed, err := url.ParseRequestURI(value)
	return err == nil && (parsed.Scheme == "http" || parsed.Scheme == "https") && parsed.Host != ""
}
