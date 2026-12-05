package models

import "errors"

const (
	EnrollmentStatusEnrolled   = "enrolled"
	EnrollmentStatusInProgress = "in_progress"
	EnrollmentStatusSubmitted  = "submitted"
	EnrollmentStatusVerified   = "verified"
	EnrollmentStatusRejected   = "rejected"
)

type WorkflowAction string

const (
	ActionProgressUpdate      WorkflowAction = "progress_update"
	ActionSubmitProof         WorkflowAction = "submit_proof"
	ActionApproveVerification WorkflowAction = "approve_verification"
	ActionRejectVerification  WorkflowAction = "reject_verification"
)

var (
	ErrWorkflowFirstProgressZero = errors.New("first progress update must be greater than 0")
	ErrWorkflowProgressDecrease  = errors.New("progress cannot decrease")
	ErrWorkflowAlreadySubmitted  = errors.New("enrollment has already been submitted")
	ErrWorkflowNotSubmittable    = errors.New("enrollment is not eligible for submission")
	ErrWorkflowNotVerifiable     = errors.New("enrollment is not in submitted state")
	ErrWorkflowReadOnly          = errors.New("verified enrollment is read-only")
	ErrWorkflowIllegalTransition = errors.New("illegal enrollment status transition")
)

// TransitionEnrollment enforces the strict server-controlled enrollment state machine.
// Legal transitions:
//   - enrolled -> in_progress (first progress update > 0)
//   - in_progress -> in_progress (monotonic progress update <= 100)
//   - in_progress (at 100%) -> submitted (proof submission)
//   - rejected -> rejected (progress/module correction prior to resubmission)
//   - rejected (at 100%) -> submitted (resubmission after corrections)
//   - submitted -> verified (mentor/admin approval)
//   - submitted -> rejected (mentor/admin rejection with remark)
func TransitionEnrollment(currentStatus string, action WorkflowAction, currentProgress, nextProgress uint8) (string, error) {
	switch action {
	case ActionProgressUpdate:
		if currentStatus == EnrollmentStatusVerified {
			return "", ErrWorkflowReadOnly
		}
		if currentStatus == EnrollmentStatusSubmitted {
			return "", ErrWorkflowIllegalTransition
		}
		if nextProgress > 100 {
			return "", ErrWorkflowIllegalTransition
		}
		if currentStatus == EnrollmentStatusEnrolled && nextProgress == 0 {
			return "", ErrWorkflowFirstProgressZero
		}
		if nextProgress < currentProgress {
			return "", ErrWorkflowProgressDecrease
		}
		switch currentStatus {
		case EnrollmentStatusEnrolled, EnrollmentStatusInProgress:
			return EnrollmentStatusInProgress, nil
		case EnrollmentStatusRejected:
			return EnrollmentStatusRejected, nil
		default:
			return "", ErrWorkflowIllegalTransition
		}

	case ActionSubmitProof:
		if currentStatus == EnrollmentStatusSubmitted {
			return "", ErrWorkflowAlreadySubmitted
		}
		if currentStatus == EnrollmentStatusVerified {
			return "", ErrWorkflowReadOnly
		}
		if currentProgress != 100 || (currentStatus != EnrollmentStatusInProgress && currentStatus != EnrollmentStatusRejected) {
			return "", ErrWorkflowNotSubmittable
		}
		return EnrollmentStatusSubmitted, nil

	case ActionApproveVerification:
		if currentStatus != EnrollmentStatusSubmitted {
			return "", ErrWorkflowNotVerifiable
		}
		return EnrollmentStatusVerified, nil

	case ActionRejectVerification:
		if currentStatus != EnrollmentStatusSubmitted {
			return "", ErrWorkflowNotVerifiable
		}
		return EnrollmentStatusRejected, nil

	default:
		return "", ErrWorkflowIllegalTransition
	}
}
