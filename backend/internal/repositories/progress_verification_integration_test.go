package repositories

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"testing"
	"time"

	"online-certifications-tracker/backend/internal/config"
	"online-certifications-tracker/backend/internal/database"
)

func TestMySQLProgressAndVerificationWorkflow(t *testing.T) {
	if os.Getenv("MYSQL_INTEGRATION") != "1" {
		t.Skip("set MYSQL_INTEGRATION=1 to run the MySQL progress and verification integration test")
	}
	_, testFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("locate integration test source")
	}
	workingDirectory, err := os.Getwd()
	if err != nil {
		t.Fatalf("get current working directory: %v", err)
	}
	if err := os.Chdir(filepath.Clean(filepath.Join(filepath.Dir(testFile), "..", ".."))); err != nil {
		t.Fatalf("change to backend module directory: %v", err)
	}
	defer func() {
		if err := os.Chdir(workingDirectory); err != nil {
			t.Errorf("restore working directory: %v", err)
		}
	}()
	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("load local database configuration: %v", err)
	}
	requireIntegrationDatabase(t, cfg)
	db, err := database.Connect(cfg)
	if err != nil {
		t.Fatalf("connect to MySQL integration database: %v", err)
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	randomID := make([]byte, 12)
	if _, err := rand.Read(randomID); err != nil {
		t.Fatalf("generate fixture identifier: %v", err)
	}
	suffix := hex.EncodeToString(randomID)
	userIDs := make([]uint64, 0, 3)
	certificationIDs := make([]uint64, 0, 2)
	var enrollmentIDs []uint64
	defer func() {
		for _, enrollmentID := range enrollmentIDs {
			_, _ = db.ExecContext(ctx, "DELETE FROM certification_verifications WHERE enrollment_id = ?", enrollmentID)
			_, _ = db.ExecContext(ctx, "DELETE FROM certification_progress_logs WHERE enrollment_id = ?", enrollmentID)
			_, _ = db.ExecContext(ctx, "DELETE FROM certification_enrollments WHERE id = ?", enrollmentID)
		}
		for _, certificationID := range certificationIDs {
			_, _ = db.ExecContext(ctx, "DELETE FROM certifications WHERE id = ?", certificationID)
		}
		for _, userID := range userIDs {
			_, _ = db.ExecContext(ctx, "DELETE FROM mentor_student_mapping WHERE mentor_id = ? OR student_id = ?", userID, userID)
			_, _ = db.ExecContext(ctx, "DELETE FROM users WHERE id = ?", userID)
		}
	}()

	roles := []string{"admin", "mentor", "student"}
	for _, role := range roles {
		result, err := db.ExecContext(ctx, `
INSERT INTO users (name, email, password_hash, role)
VALUES (?, ?, 'not-a-login-hash', ?)`,
			"Stage 7 "+role, "stage7-"+role+"-"+suffix+"@example.test", role)
		if err != nil {
			t.Fatalf("create integration %s: %v", role, err)
		}
		id, err := result.LastInsertId()
		if err != nil {
			t.Fatalf("read integration %s ID: %v", role, err)
		}
		userIDs = append(userIDs, uint64(id))
	}
	adminID, mentorID, studentID := userIDs[0], userIDs[1], userIDs[2]
	if _, err := db.ExecContext(ctx, `
INSERT INTO mentor_student_mapping (mentor_id, student_id) VALUES (?, ?)`, mentorID, studentID); err != nil {
		t.Fatalf("assign integration mentor: %v", err)
	}

	for i := 1; i <= 2; i++ {
		result, err := db.ExecContext(ctx, `
INSERT INTO certifications (
  title, description, provider, category, difficulty, hours, enrollment_open, created_by
)
VALUES (?, 'Stage 7 integration fixture', 'Test provider', 'Testing', 'beginner', 1, 1, ?)`,
			"Stage 7 integration "+suffix+" "+strconv.Itoa(i), adminID)
		if err != nil {
			t.Fatalf("create integration certification: %v", err)
		}
		id, err := result.LastInsertId()
		if err != nil {
			t.Fatalf("read integration certification ID: %v", err)
		}
		certificationIDs = append(certificationIDs, uint64(id))
	}

	repository := NewEnrollmentRepository(db)
	first, err := repository.Create(ctx, studentID, certificationIDs[0])
	if err != nil {
		t.Fatalf("create first integration enrollment: %v", err)
	}
	enrollmentIDs = append(enrollmentIDs, first.ID)
	if _, err := repository.UpdateProgress(ctx, first.ID, studentID, 35, "Module 1", []string{"Module 1"}, "Started"); err != nil {
		t.Fatalf("record first progress update: %v", err)
	}
	if _, err := repository.UpdateProgress(ctx, first.ID, studentID, 100, "Final module", []string{"Module 1", "Final module"}, "Complete"); err != nil {
		t.Fatalf("record completion progress: %v", err)
	}
	if _, err := repository.UpdateProgress(ctx, first.ID, studentID, 90, "Correction", nil, ""); !errors.Is(err, ErrProgressDecrease) {
		t.Fatalf("decreasing progress error = %v, want ErrProgressDecrease", err)
	}
	history, err := repository.ProgressHistory(ctx, first.ID)
	if err != nil || len(history) != 2 || history[0].ProgressPercent != 35 || history[1].ProgressPercent != 100 {
		t.Fatalf("progress history = %+v, error = %v; want two chronological entries", history, err)
	}
	pendingCompletion, err := repository.GetByID(ctx, first.ID)
	if err != nil || pendingCompletion.EnrollmentStatus != "in_progress" ||
		pendingCompletion.CompletionStatus == "completed" {
		t.Fatalf("100%% progress should remain in_progress until proof and review: enrollment=%+v error=%v", pendingCompletion, err)
	}
	proof, err := repository.SubmitProof(ctx, first.ID, studentID, "https://cert.example/"+suffix, "")
	if err != nil {
		t.Fatalf("submit integration proof: %v", err)
	}
	if proof.Status != "pending" || proof.StudentID != studentID {
		t.Fatalf("proof submission = %+v; want pending and owned by student", proof)
	}
	if _, err := repository.SubmitProof(ctx, first.ID, studentID, "https://cert.example/duplicate", ""); !errors.Is(err, ErrAlreadySubmitted) {
		t.Fatalf("duplicate proof submission error = %v, want ErrAlreadySubmitted", err)
	}
	if err := repository.DecideVerification(ctx, proof.ID, mentorID+10000000, false, true, ""); !errors.Is(err, ErrMentorNotAssigned) {
		t.Fatalf("unassigned reviewer decision = %v, want ErrMentorNotAssigned", err)
	}
	if err := repository.DecideVerification(ctx, proof.ID, mentorID, false, true, ""); err != nil {
		t.Fatalf("assigned mentor approval: %v", err)
	}
	if err := repository.DecideVerification(ctx, proof.ID, mentorID, false, false, "conflicting"); !errors.Is(err, ErrVerificationConflict) {
		t.Fatalf("second decision = %v, want ErrVerificationConflict", err)
	}
	approved, err := repository.GetVerification(ctx, proof.ID)
	if err != nil || approved.Status != "approved" || approved.ReviewerID == nil ||
		*approved.ReviewerID != mentorID || approved.DecidedAt == nil {
		t.Fatalf("approval audit record = %+v, error = %v", approved, err)
	}
	completed, err := repository.GetByID(ctx, first.ID)
	if err != nil || completed.EnrollmentStatus != "verified" || completed.CompletionStatus != "completed" {
		t.Fatalf("approved enrollment = %+v, error = %v", completed, err)
	}

	second, err := repository.Create(ctx, studentID, certificationIDs[1])
	if err != nil {
		t.Fatalf("create second integration enrollment: %v", err)
	}
	enrollmentIDs = append(enrollmentIDs, second.ID)
	if _, err := repository.UpdateProgress(ctx, second.ID, studentID, 100, "Final", []string{"Final"}, ""); err != nil {
		t.Fatalf("complete second integration enrollment: %v", err)
	}
	rejectedProof, err := repository.SubmitProof(ctx, second.ID, studentID, "", "REF-"+suffix)
	if err != nil {
		t.Fatalf("submit reference proof: %v", err)
	}
	if err := repository.DecideVerification(ctx, rejectedProof.ID, mentorID, false, false, "Proof does not match"); err != nil {
		t.Fatalf("reject integration proof: %v", err)
	}
	rejected, err := repository.GetVerification(ctx, rejectedProof.ID)
	if err != nil || rejected.Status != "rejected" || rejected.RejectionReason != "Proof does not match" ||
		rejected.ReviewerID == nil || *rejected.ReviewerID != mentorID || rejected.DecidedAt == nil {
		t.Fatalf("rejection audit record = %+v, error = %v", rejected, err)
	}
	resubmitted, err := repository.SubmitProof(ctx, second.ID, studentID, "", "REF-RESUBMIT-"+suffix)
	if err != nil {
		t.Fatalf("resubmit proof after rejection: %v", err)
	}
	var auditEntries int
	if err := db.QueryRowContext(ctx, `
SELECT COUNT(*) FROM certification_verifications WHERE enrollment_id = ?`, second.ID).Scan(&auditEntries); err != nil {
		t.Fatalf("count verification audit entries: %v", err)
	}
	if auditEntries != 2 {
		t.Fatalf("verification audit entries = %d, want rejected and resubmitted records", auditEntries)
	}
	if _, err := db.ExecContext(ctx, `
UPDATE mentor_student_mapping
SET status = 0, ended_at = CURRENT_TIMESTAMP
WHERE mentor_id = ? AND student_id = ? AND status = 1`, mentorID, studentID); err != nil {
		t.Fatalf("end mentor assignment: %v", err)
	}
	if err := repository.DecideVerification(ctx, resubmitted.ID, mentorID, false, true, ""); !errors.Is(err, ErrMentorNotAssigned) {
		t.Fatalf("decision after mentor assignment ended = %v, want ErrMentorNotAssigned", err)
	}
}
