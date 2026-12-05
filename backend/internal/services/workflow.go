package services

import "online-certifications-tracker/backend/internal/models"

const (
	EnrollmentStatusEnrolled   = models.EnrollmentStatusEnrolled
	EnrollmentStatusInProgress = models.EnrollmentStatusInProgress
	EnrollmentStatusSubmitted  = models.EnrollmentStatusSubmitted
	EnrollmentStatusVerified   = models.EnrollmentStatusVerified
	EnrollmentStatusRejected   = models.EnrollmentStatusRejected
)

type WorkflowAction = models.WorkflowAction

const (
	ActionProgressUpdate      = models.ActionProgressUpdate
	ActionSubmitProof         = models.ActionSubmitProof
	ActionApproveVerification = models.ActionApproveVerification
	ActionRejectVerification  = models.ActionRejectVerification
)

var (
	ErrWorkflowFirstProgressZero = models.ErrWorkflowFirstProgressZero
	ErrWorkflowProgressDecrease  = models.ErrWorkflowProgressDecrease
	ErrWorkflowAlreadySubmitted  = models.ErrWorkflowAlreadySubmitted
	ErrWorkflowNotSubmittable    = models.ErrWorkflowNotSubmittable
	ErrWorkflowNotVerifiable     = models.ErrWorkflowNotVerifiable
	ErrWorkflowReadOnly          = models.ErrWorkflowReadOnly
)

// TransitionEnrollment delegates to the centralized enrollment state machine in models.
func TransitionEnrollment(currentStatus string, action WorkflowAction, currentProgress, nextProgress uint8) (string, error) {
	return models.TransitionEnrollment(currentStatus, action, currentProgress, nextProgress)
}
