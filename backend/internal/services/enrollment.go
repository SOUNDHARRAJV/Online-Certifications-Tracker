package services

import (
	"context"
	"errors"

	"online-certifications-tracker/backend/internal/models"
)

var (
	ErrInvalidEnrollmentInput  = errors.New("invalid enrollment input")
	ErrEnrollmentForbidden     = errors.New("enrollment access forbidden")
	ErrInvalidStatusTransition = errors.New("invalid enrollment status transition")
	ErrDirectStatusForbidden   = errors.New("enrollment status is controlled by server workflow actions")
)

type EnrollmentStore interface {
	Create(context.Context, uint64, uint64) (*models.Enrollment, error)
	AdminAssign(context.Context, uint64, uint64) (*models.Enrollment, error)
	ListByStudent(context.Context, uint64, bool, int, int64) ([]models.Enrollment, int64, error)
	ListAllActive(context.Context, uint64, string, int, int64) ([]models.Enrollment, int64, error)
	GetByID(context.Context, uint64) (*models.Enrollment, error)
	IsMentorAssigned(context.Context, uint64, uint64) (bool, error)
	UpdateStatus(context.Context, uint64, string, bool, string, uint64) error
	StudentDashboard(context.Context, uint64) (*models.StudentDashboard, []models.StudentActivity, error)
}

type EnrollmentPage struct {
	Enrollments []models.Enrollment
	Page        int64
	PageSize    int
	Total       int64
}

type EnrollmentService struct {
	enrollments EnrollmentStore
}

func NewEnrollmentService(enrollments EnrollmentStore) *EnrollmentService {
	return &EnrollmentService{enrollments: enrollments}
}

func (s *EnrollmentService) Enroll(ctx context.Context, studentID, certificationID uint64) (*models.Enrollment, error) {
	if studentID == 0 || certificationID == 0 {
		return nil, ErrInvalidEnrollmentInput
	}
	return s.enrollments.Create(ctx, studentID, certificationID)
}

func (s *EnrollmentService) AdminAssign(ctx context.Context, studentID, certificationID uint64) (*models.Enrollment, error) {
	if studentID == 0 || certificationID == 0 {
		return nil, ErrInvalidEnrollmentInput
	}
	return s.enrollments.AdminAssign(ctx, studentID, certificationID)
}

func (s *EnrollmentService) ListAllActive(
	ctx context.Context,
	studentID uint64,
	enrollmentStatus string,
	page int64,
	pageSize int,
) (*EnrollmentPage, error) {
	enrollments, total, err := s.enrollments.ListAllActive(
		ctx, studentID, enrollmentStatus, pageSize, (page-1)*int64(pageSize),
	)
	if err != nil {
		return nil, err
	}
	return &EnrollmentPage{Enrollments: enrollments, Page: page, PageSize: pageSize, Total: total}, nil
}

func (s *EnrollmentService) List(
	ctx context.Context,
	studentID uint64,
	includeInactive bool,
	page int64,
	pageSize int,
) (*EnrollmentPage, error) {
	enrollments, total, err := s.enrollments.ListByStudent(
		ctx, studentID, includeInactive, pageSize, (page-1)*int64(pageSize),
	)
	if err != nil {
		return nil, err
	}
	return &EnrollmentPage{Enrollments: enrollments, Page: page, PageSize: pageSize, Total: total}, nil
}

func (s *EnrollmentService) GetAuthorized(
	ctx context.Context,
	id, actorID uint64,
	role models.UserRole,
) (*models.Enrollment, error) {
	enrollment, err := s.enrollments.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	switch role {
	case models.RoleAdmin:
		return enrollment, nil
	case models.RoleStudent:
		if enrollment.StudentID != actorID {
			return nil, ErrEnrollmentForbidden
		}
	case models.RoleMentor:
		assigned, err := s.enrollments.IsMentorAssigned(ctx, actorID, enrollment.StudentID)
		if err != nil {
			return nil, err
		}
		if !assigned {
			return nil, ErrEnrollmentForbidden
		}
	default:
		return nil, ErrEnrollmentForbidden
	}
	return enrollment, nil
}

func (s *EnrollmentService) IsMentorAssigned(ctx context.Context, mentorID, studentID uint64) (bool, error) {
	return s.enrollments.IsMentorAssigned(ctx, mentorID, studentID)
}

func (s *EnrollmentService) StudentDashboard(ctx context.Context, studentID uint64) (*models.StudentDashboard, []models.StudentActivity, error) {
	return s.enrollments.StudentDashboard(ctx, studentID)
}

func (s *EnrollmentService) ChangeStatus(
	ctx context.Context,
	id, actorID uint64,
	role models.UserRole,
	_ string,
) (*models.Enrollment, error) {
	enrollment, err := s.enrollments.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if role == models.RoleStudent {
		if enrollment.StudentID != actorID {
			return nil, ErrEnrollmentForbidden
		}
		return nil, ErrDirectStatusForbidden
	}
	return nil, ErrInvalidStatusTransition
}
