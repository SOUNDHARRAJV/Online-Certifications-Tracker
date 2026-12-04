package models

import "time"

type Enrollment struct {
	ID               uint64               `json:"id"`
	StudentID        uint64               `json:"student_id"`
	Certification    CertificationSummary `json:"certification"`
	ProgressPercent  uint8                `json:"progress_percent"`
	CurrentModule    string               `json:"current_module,omitempty"`
	CompletedModules []string             `json:"completed_modules"`
	EnrollmentStatus string               `json:"status"`
	EnrollmentDate   time.Time            `json:"enrollment_date"`
	CompletionStatus string               `json:"completion_status"`
	Active           bool                 `json:"active"`
	HasProof         bool                 `json:"-"`
}

type CertificationSummary struct {
	ID         uint64  `json:"id"`
	Title      string  `json:"title"`
	Provider   string  `json:"provider"`
	Category   string  `json:"category"`
	Difficulty string  `json:"difficulty"`
	Duration   float64 `json:"duration"`
}
