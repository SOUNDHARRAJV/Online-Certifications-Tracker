package models

import "time"

type MentorAssignment struct {
	ID        uint64     `json:"id"`
	Mentor    UserBrief  `json:"mentor"`
	Student   UserBrief  `json:"student"`
	CreatedAt time.Time  `json:"created_at"`
	EndedAt   *time.Time `json:"ended_at,omitempty"`
	Active    bool       `json:"active"`
}

type UserBrief struct {
	ID    uint64   `json:"id"`
	Name  string   `json:"name"`
	Email string   `json:"email"`
	Role  UserRole `json:"role"`
}

type ProgressActivity struct {
	StudentID       uint64    `json:"student_id"`
	StudentName     string    `json:"student_name"`
	EnrollmentID    uint64    `json:"enrollment_id"`
	Certification   string    `json:"certification"`
	ProgressPercent uint8     `json:"progress_percent"`
	Note            string    `json:"note,omitempty"`
	CreatedAt       time.Time `json:"created_at"`
}

type MentorStudent struct {
	Student             UserBrief          `json:"student"`
	ActiveEnrollments   []MentorEnrollment `json:"active_enrollments"`
	RecentActivity      []ProgressActivity `json:"recent_activity"`
	VerificationHistory []Verification     `json:"verification_history"`
}

type MentorStudentListItem struct {
	Student               UserBrief  `json:"student"`
	ActiveEnrollmentCount int        `json:"active_enrollment_count"`
	LastActivityAt        *time.Time `json:"last_activity_at,omitempty"`
}

type MentorEnrollment struct {
	ID              uint64     `json:"id"`
	CertificationID uint64     `json:"certification_id"`
	Certification   string     `json:"certification"`
	ProgressPercent uint8      `json:"progress_percent"`
	Status          string     `json:"status"`
	UpdatedAt       time.Time  `json:"updated_at"`
	VerifiedBy      *uint64    `json:"verified_by,omitempty"`
	VerifiedAt      *time.Time `json:"verified_at,omitempty"`
}
