package models

import "time"

type ProgressRecord struct {
	ID               uint64    `json:"id"`
	EnrollmentID     uint64    `json:"enrollment_id"`
	PreviousProgress *uint8    `json:"previous_progress,omitempty"`
	ProgressPercent  uint8     `json:"progress_percent"`
	EnrollmentStatus string    `json:"enrollment_status,omitempty"`
	CurrentModule    string    `json:"current_module,omitempty"`
	CompletedModules []string  `json:"completed_modules"`
	Note             string    `json:"note,omitempty"`
	CreatedBy        uint64    `json:"created_by"`
	CreatedAt        time.Time `json:"created_at"`
}

type Verification struct {
	ID              uint64     `json:"id"`
	EnrollmentID    uint64     `json:"enrollment_id"`
	StudentID       uint64     `json:"student_id"`
	StudentName     string     `json:"student_name,omitempty"`
	ProofURL        string     `json:"proof_url,omitempty"`
	ProofReference  string     `json:"proof_reference,omitempty"`
	ProofFile       string     `json:"proof_file,omitempty"`
	ProofFileURL    string     `json:"proof_file_url,omitempty"`
	Status          string     `json:"status"`
	ReviewerID      *uint64    `json:"reviewer_id,omitempty"`
	SubmittedAt     time.Time  `json:"submitted_at"`
	DecidedAt       *time.Time `json:"decided_at,omitempty"`
	RejectionReason string     `json:"rejection_reason,omitempty"`
}

type VerificationHistoryItem struct {
	ID                    uint64     `json:"id"`
	EnrollmentID          uint64     `json:"enrollment_id"`
	StudentID             uint64     `json:"student_id"`
	StudentName           string     `json:"student_name"`
	StudentEmail          string     `json:"student_email,omitempty"`
	CertificationID       uint64     `json:"certification_id"`
	CertificationTitle    string     `json:"certification_title"`
	CertificationProvider string     `json:"certification_provider"`
	ProofURL              string     `json:"proof_url,omitempty"`
	ProofReference        string     `json:"proof_reference,omitempty"`
	ProofFile             string     `json:"proof_file,omitempty"`
	ProofFileURL          string     `json:"proof_file_url,omitempty"`
	Status                string     `json:"status"`
	ReviewerID            *uint64    `json:"reviewer_id,omitempty"`
	ReviewerName          string     `json:"reviewer_name,omitempty"`
	SubmittedAt           time.Time  `json:"submitted_at"`
	DecidedAt             *time.Time `json:"decided_at,omitempty"`
	RejectionReason       string     `json:"rejection_reason,omitempty"`
}
