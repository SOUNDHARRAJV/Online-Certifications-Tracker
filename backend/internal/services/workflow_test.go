package services

import (
	"errors"
	"testing"
)

func TestTransitionEnrollmentExhaustive(t *testing.T) {
	tests := []struct {
		name            string
		currentStatus   string
		action          WorkflowAction
		currentProgress uint8
		nextProgress    uint8
		wantStatus      string
		wantErr         error
	}{
		// Progress updates
		{"enrolled + 0% fails", EnrollmentStatusEnrolled, ActionProgressUpdate, 0, 0, "", ErrWorkflowFirstProgressZero},
		{"enrolled -> in_progress at 20%", EnrollmentStatusEnrolled, ActionProgressUpdate, 0, 20, EnrollmentStatusInProgress, nil},
		{"enrolled -> in_progress at 100%", EnrollmentStatusEnrolled, ActionProgressUpdate, 0, 100, EnrollmentStatusInProgress, nil},
		{"in_progress monotonic increase", EnrollmentStatusInProgress, ActionProgressUpdate, 20, 55, EnrollmentStatusInProgress, nil},
		{"in_progress same progress allowed (module/note update)", EnrollmentStatusInProgress, ActionProgressUpdate, 55, 55, EnrollmentStatusInProgress, nil},
		{"in_progress decrease blocked", EnrollmentStatusInProgress, ActionProgressUpdate, 55, 40, "", ErrWorkflowProgressDecrease},
		{"in_progress > 100 blocked", EnrollmentStatusInProgress, ActionProgressUpdate, 55, 101, "", nil}, // checked below via non-nil err
		{"rejected allows correction without status jump", EnrollmentStatusRejected, ActionProgressUpdate, 100, 100, EnrollmentStatusRejected, nil},
		{"rejected decrease blocked", EnrollmentStatusRejected, ActionProgressUpdate, 80, 70, "", ErrWorkflowProgressDecrease},
		{"submitted blocks progress update", EnrollmentStatusSubmitted, ActionProgressUpdate, 100, 100, "", nil},
		{"verified is read-only for progress", EnrollmentStatusVerified, ActionProgressUpdate, 100, 100, "", ErrWorkflowReadOnly},

		// Proof submission
		{"enrolled cannot submit at 0%", EnrollmentStatusEnrolled, ActionSubmitProof, 0, 0, "", ErrWorkflowNotSubmittable},
		{"in_progress cannot submit below 100%", EnrollmentStatusInProgress, ActionSubmitProof, 99, 99, "", ErrWorkflowNotSubmittable},
		{"in_progress at 100% -> submitted", EnrollmentStatusInProgress, ActionSubmitProof, 100, 100, EnrollmentStatusSubmitted, nil},
		{"submitted cannot double submit", EnrollmentStatusSubmitted, ActionSubmitProof, 100, 100, "", ErrWorkflowAlreadySubmitted},
		{"verified cannot resubmit", EnrollmentStatusVerified, ActionSubmitProof, 100, 100, "", ErrWorkflowReadOnly},
		{"rejected at 100% -> submitted", EnrollmentStatusRejected, ActionSubmitProof, 100, 100, EnrollmentStatusSubmitted, nil},
		{"rejected below 100% cannot submit", EnrollmentStatusRejected, ActionSubmitProof, 80, 80, "", ErrWorkflowNotSubmittable},

		// Verification approval
		{"enrolled cannot be approved", EnrollmentStatusEnrolled, ActionApproveVerification, 0, 0, "", ErrWorkflowNotVerifiable},
		{"in_progress cannot be approved", EnrollmentStatusInProgress, ActionApproveVerification, 100, 100, "", ErrWorkflowNotVerifiable},
		{"submitted -> verified", EnrollmentStatusSubmitted, ActionApproveVerification, 100, 100, EnrollmentStatusVerified, nil},
		{"verified cannot be re-approved", EnrollmentStatusVerified, ActionApproveVerification, 100, 100, "", ErrWorkflowNotVerifiable},
		{"rejected cannot be approved without resubmit", EnrollmentStatusRejected, ActionApproveVerification, 100, 100, "", ErrWorkflowNotVerifiable},

		// Verification rejection
		{"enrolled cannot be rejected", EnrollmentStatusEnrolled, ActionRejectVerification, 0, 0, "", ErrWorkflowNotVerifiable},
		{"in_progress cannot be rejected", EnrollmentStatusInProgress, ActionRejectVerification, 100, 100, "", ErrWorkflowNotVerifiable},
		{"submitted -> rejected", EnrollmentStatusSubmitted, ActionRejectVerification, 100, 100, EnrollmentStatusRejected, nil},
		{"verified cannot be rejected", EnrollmentStatusVerified, ActionRejectVerification, 100, 100, "", ErrWorkflowNotVerifiable},
		{"rejected cannot be re-rejected", EnrollmentStatusRejected, ActionRejectVerification, 100, 100, "", ErrWorkflowNotVerifiable},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := TransitionEnrollment(tc.currentStatus, tc.action, tc.currentProgress, tc.nextProgress)
			if tc.wantStatus != "" {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				if got != tc.wantStatus {
					t.Fatalf("got status %q, want %q", got, tc.wantStatus)
				}
				return
			}
			if err == nil {
				t.Fatalf("expected error, got status %q", got)
			}
			if tc.wantErr != nil && !errors.Is(err, tc.wantErr) {
				t.Fatalf("got error %v, want %v", err, tc.wantErr)
			}
		})
	}
}
