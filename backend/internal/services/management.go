package services

import (
	"context"
	"errors"
	"strings"

	"online-certifications-tracker/backend/internal/models"
	"online-certifications-tracker/backend/internal/repositories"
)

var (
	ErrInvalidManagementInput = errors.New("invalid management input")
	ErrSelfModification       = errors.New("administrators cannot change their own status or role")
)

type ManagementStore interface {
	ListUsers(context.Context, string, models.UserRole, int, int64) ([]models.User, int64, error)
	GetUser(context.Context, uint64) (*models.User, error)
	SetUserStatus(context.Context, uint64, uint8) error
	SetUserRole(context.Context, uint64, models.UserRole) error
	CreateAssignment(context.Context, uint64, uint64) (*models.MentorAssignment, error)
	EndAssignment(context.Context, uint64) error
	ListAssignments(context.Context, int, int64) ([]models.MentorAssignment, int64, error)
	AdminDashboard(context.Context) (*repositories.AdminDashboard, error)
	RecentPlatformActivity(context.Context, int) ([]repositories.PlatformActivity, error)
	MentorDashboard(context.Context, uint64) (*repositories.MentorDashboard, error)
	MentorRecentProgress(context.Context, uint64, int) ([]models.ProgressActivity, error)
	MentorStudents(context.Context, uint64, int, int64) ([]models.MentorStudentListItem, int64, error)
	MentorStudent(context.Context, uint64, uint64) (*models.MentorStudent, error)
	StudentNeedsAttention(context.Context, uint64, int) ([]models.MentorStudentListItem, error)
}

type ManagementService struct {
	store ManagementStore
}

func NewManagementService(store ManagementStore) *ManagementService {
	return &ManagementService{store: store}
}

func (s *ManagementService) ListUsers(
	ctx context.Context,
	search string,
	role models.UserRole,
	limit int,
	offset int64,
) ([]models.User, int64, error) {
	if !models.IsValidRole(role) && role != "" {
		return nil, 0, ErrInvalidManagementInput
	}
	return s.store.ListUsers(ctx, strings.TrimSpace(search), role, limit, offset)
}

func (s *ManagementService) GetUser(ctx context.Context, id uint64) (*models.User, error) {
	if id == 0 {
		return nil, ErrInvalidManagementInput
	}
	return s.store.GetUser(ctx, id)
}

func (s *ManagementService) SetUserStatus(ctx context.Context, actorID, userID uint64, status uint8) error {
	if userID == 0 || status > 1 {
		return ErrInvalidManagementInput
	}
	if actorID == userID && status == 0 {
		return ErrSelfModification
	}
	return s.store.SetUserStatus(ctx, userID, status)
}

func (s *ManagementService) SetUserRole(
	ctx context.Context,
	actorID, userID uint64,
	role models.UserRole,
) error {
	if userID == 0 || !models.IsValidRole(role) {
		return ErrInvalidManagementInput
	}
	if actorID == userID {
		return ErrSelfModification
	}
	return s.store.SetUserRole(ctx, userID, role)
}

func (s *ManagementService) CreateAssignment(
	ctx context.Context,
	mentorID, studentID uint64,
) (*models.MentorAssignment, error) {
	if mentorID == 0 || studentID == 0 || mentorID == studentID {
		return nil, ErrInvalidManagementInput
	}
	return s.store.CreateAssignment(ctx, mentorID, studentID)
}

func (s *ManagementService) EndAssignment(ctx context.Context, id uint64) error {
	if id == 0 {
		return ErrInvalidManagementInput
	}
	return s.store.EndAssignment(ctx, id)
}

func (s *ManagementService) ListAssignments(
	ctx context.Context,
	limit int,
	offset int64,
) ([]models.MentorAssignment, int64, error) {
	return s.store.ListAssignments(ctx, limit, offset)
}

func (s *ManagementService) AdminDashboard(ctx context.Context) (*repositories.AdminDashboard, error) {
	return s.store.AdminDashboard(ctx)
}

func (s *ManagementService) RecentPlatformActivity(ctx context.Context, limit int) ([]repositories.PlatformActivity, error) {
	return s.store.RecentPlatformActivity(ctx, limit)
}

func (s *ManagementService) MentorDashboard(ctx context.Context, mentorID uint64) (*repositories.MentorDashboard, error) {
	if mentorID == 0 {
		return nil, ErrInvalidManagementInput
	}
	return s.store.MentorDashboard(ctx, mentorID)
}

func (s *ManagementService) MentorRecentProgress(
	ctx context.Context,
	mentorID uint64,
	limit int,
) ([]models.ProgressActivity, error) {
	return s.store.MentorRecentProgress(ctx, mentorID, limit)
}

func (s *ManagementService) MentorStudents(
	ctx context.Context,
	mentorID uint64,
	limit int,
	offset int64,
) ([]models.MentorStudentListItem, int64, error) {
	return s.store.MentorStudents(ctx, mentorID, limit, offset)
}

func (s *ManagementService) MentorStudent(
	ctx context.Context,
	mentorID, studentID uint64,
) (*models.MentorStudent, error) {
	if mentorID == 0 || studentID == 0 {
		return nil, ErrInvalidManagementInput
	}
	return s.store.MentorStudent(ctx, mentorID, studentID)
}

func (s *ManagementService) StudentsNeedingAttention(
	ctx context.Context,
	mentorID uint64,
	limit int,
) ([]models.MentorStudentListItem, error) {
	return s.store.StudentNeedsAttention(ctx, mentorID, limit)
}
