package repositories

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"online-certifications-tracker/backend/internal/config"
	"online-certifications-tracker/backend/internal/database"
	"online-certifications-tracker/backend/internal/models"
)

func TestMySQLStage11ProfileDashboardAndVerificationHistory(t *testing.T) {
	if os.Getenv("MYSQL_INTEGRATION") != "1" {
		t.Skip("set MYSQL_INTEGRATION=1 to run the Stage 11 MySQL integration test")
	}
	_, testFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("locate integration test source")
	}
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("get working directory: %v", err)
	}
	if err := os.Chdir(filepath.Clean(filepath.Join(filepath.Dir(testFile), "..", ".."))); err != nil {
		t.Fatalf("chdir to backend: %v", err)
	}
	defer func() { _ = os.Chdir(wd) }()

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("load config: %v", err)
	}
	requireIntegrationDatabase(t, cfg)
	db, err := database.Connect(cfg)
	if err != nil {
		t.Fatalf("connect mysql: %v", err)
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	buf := make([]byte, 8)
	if _, err := rand.Read(buf); err != nil {
		t.Fatalf("rand: %v", err)
	}
	suffix := hex.EncodeToString(buf)

	userRepo := NewUserRepository(db)
	student := &models.User{
		Name:         "Stage11 Student",
		Email:        "stage11-student-" + suffix + "@example.test",
		PasswordHash: "initial-hash",
		Role:         models.RoleStudent,
	}
	mentor := &models.User{
		Name:         "Stage11 Mentor",
		Email:        "stage11-mentor-" + suffix + "@example.test",
		PasswordHash: "initial-hash",
		Role:         models.RoleMentor,
	}
	if err := userRepo.Create(ctx, student); err != nil {
		t.Fatalf("create student: %v", err)
	}
	if err := userRepo.Create(ctx, mentor); err != nil {
		t.Fatalf("create mentor: %v", err)
	}

	var certID, enrollmentID uint64
	defer func() {
		if enrollmentID > 0 {
			_, _ = db.ExecContext(ctx, "DELETE FROM certification_verifications WHERE enrollment_id = ?", enrollmentID)
			_, _ = db.ExecContext(ctx, "DELETE FROM certification_progress_logs WHERE enrollment_id = ?", enrollmentID)
			_, _ = db.ExecContext(ctx, "DELETE FROM certification_enrollments WHERE id = ?", enrollmentID)
		}
		if certID > 0 {
			_, _ = db.ExecContext(ctx, "DELETE FROM certifications WHERE id = ?", certID)
		}
		_, _ = db.ExecContext(ctx, "DELETE FROM mentor_student_mapping WHERE mentor_id = ? OR student_id = ?", mentor.ID, student.ID)
		_, _ = db.ExecContext(ctx, "DELETE FROM users WHERE id IN (?, ?)", student.ID, mentor.ID)
	}()

	updatedUser, err := userRepo.UpdateName(ctx, student.ID, "Stage11 Student Updated")
	if err != nil || updatedUser.Name != "Stage11 Student Updated" {
		t.Fatalf("UpdateName() = %+v, err = %v", updatedUser, err)
	}
	if err := userRepo.UpdatePasswordHash(ctx, student.ID, "updated-hash"); err != nil {
		t.Fatalf("UpdatePasswordHash() err = %v", err)
	}
	reloaded, err := userRepo.GetByID(ctx, student.ID)
	if err != nil || reloaded.PasswordHash != "updated-hash" {
		t.Fatalf("reloaded hash = %q, err = %v", reloaded.PasswordHash, err)
	}

	mgmtRepo := NewManagementRepository(db)
	if _, err := mgmtRepo.CreateAssignment(ctx, mentor.ID, student.ID); err != nil {
		t.Fatalf("CreateAssignment() err = %v", err)
	}

	certRepo := NewCertificationRepository(db)
	cert := &models.Certification{
		Title:          "Stage 11 Integration Cert " + suffix,
		Description:    "Integration test certification",
		Provider:       "TestProvider",
		Category:       "Testing",
		Difficulty:     "beginner",
		Duration:       5,
		Skills:         []string{"Go", "Testing"},
		EnrollmentOpen: 1,
		Status:         1,
		CreatedBy:      mentor.ID,
	}
	if err := certRepo.Create(ctx, cert); err != nil {
		t.Fatalf("cert Create() err = %v", err)
	}
	certID = cert.ID

	enrRepo := NewEnrollmentRepository(db)
	enr, err := enrRepo.Create(ctx, student.ID, certID)
	if err != nil {
		t.Fatalf("enrollment Create() err = %v", err)
	}
	enrollmentID = enr.ID

	if _, err := enrRepo.UpdateProgress(ctx, enrollmentID, student.ID, 100, "Done", []string{"Done"}, "Completed"); err != nil {
		t.Fatalf("UpdateProgress() err = %v", err)
	}
	ver, err := enrRepo.SubmitProof(ctx, enrollmentID, student.ID, "https://cert.example/"+suffix, "")
	if err != nil {
		t.Fatalf("SubmitProof() err = %v", err)
	}
	if err := enrRepo.DecideVerification(ctx, ver.ID, mentor.ID, false, false, "Need official badge"); err != nil {
		t.Fatalf("DecideVerification() err = %v", err)
	}

	enrVers, err := enrRepo.ListEnrollmentVerifications(ctx, enrollmentID)
	if err != nil || len(enrVers) != 1 || enrVers[0].RejectionReason != "Need official badge" {
		t.Fatalf("ListEnrollmentVerifications() = %+v, err = %v", enrVers, err)
	}

	history, err := enrRepo.ListVerificationHistory(ctx, mentor.ID, false)
	if err != nil || len(history) == 0 {
		t.Fatalf("ListVerificationHistory() = %+v, err = %v", history, err)
	}

	dash, activities, err := enrRepo.StudentDashboard(ctx, student.ID)
	if err != nil || dash.TotalEnrolled != 1 || dash.OverallProgress != 100 || len(activities) == 0 {
		t.Fatalf("StudentDashboard() = %+v activities=%+v err=%v", dash, activities, err)
	}
}
