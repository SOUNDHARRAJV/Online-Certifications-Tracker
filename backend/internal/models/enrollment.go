package models

import "time"

type Enrollment struct {
	ID               uint64               `json:"id"`
	StudentID        uint64               `json:"student_id"`
	StudentName      string               `json:"student_name,omitempty"`
	StudentEmail     string               `json:"student_email,omitempty"`
	Certification    CertificationSummary `json:"certification"`
	ProgressPercent  uint8                `json:"progress_percent"`
	CurrentModule    string               `json:"current_module,omitempty"`
	CompletedModules []string             `json:"completed_modules"`
	EnrollmentStatus string               `json:"status"`
	ProofFile        string               `json:"proof_file,omitempty"`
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

type StudentDashboard struct {
	TotalEnrolled        int64   `json:"total_enrolled"`
	ActiveCertifications int64   `json:"active_certifications"`
	CompletedCerts       int64   `json:"completed_certifications"`
	PendingVerifications int64   `json:"pending_verifications"`
	OverallProgress      float64 `json:"overall_progress"`
}

type StudentActivity struct {
	Activity      string    `json:"activity"`
	EnrollmentID  uint64    `json:"enrollment_id"`
	Certification string    `json:"certification"`
	Details       string    `json:"details"`
	CreatedAt     time.Time `json:"created_at"`
}
