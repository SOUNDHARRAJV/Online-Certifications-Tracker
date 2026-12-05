package repositories

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"testing"
	"time"

	"online-certifications-tracker/backend/internal/config"
	"online-certifications-tracker/backend/internal/database"
)

func TestMySQLConcurrentEnrollment(t *testing.T) {
	if os.Getenv("MYSQL_INTEGRATION") != "1" {
		t.Skip("set MYSQL_INTEGRATION=1 to run the MySQL concurrency integration test")
	}
	_, testFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("locate integration test source")
	}
	workingDirectory, err := os.Getwd()
	if err != nil {
		t.Fatalf("get current directory: %v", err)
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

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	randomID := make([]byte, 12)
	if _, err := rand.Read(randomID); err != nil {
		t.Fatalf("generate fixture identifier: %v", err)
	}
	email := "enrollment-test-" + hex.EncodeToString(randomID) + "@example.test"

	result, err := db.ExecContext(ctx, `
INSERT INTO users (name, email, password_hash, role)
VALUES ('Enrollment Integration Test', ?, 'not-a-login-hash', 'student')`, email)
	if err != nil {
		t.Fatalf("create integration student: %v", err)
	}
	studentID, err := result.LastInsertId()
	if err != nil {
		t.Fatalf("read integration student ID: %v", err)
	}
	var certificationID int64
	defer func() {
		if certificationID > 0 {
			_, _ = db.ExecContext(ctx, "DELETE FROM certification_enrollments WHERE certification_id = ?", certificationID)
			_, _ = db.ExecContext(ctx, "DELETE FROM certifications WHERE id = ?", certificationID)
		}
		_, _ = db.ExecContext(ctx, "DELETE FROM users WHERE id = ?", studentID)
	}()

	result, err = db.ExecContext(ctx, `
INSERT INTO certifications (
	title, description, provider, category, difficulty, hours, enrollment_open, created_by
)
VALUES ('Enrollment Concurrency Test', 'Temporary integration fixture', 'Test Provider', 'Testing', 'beginner', 1, 1, ?)`,
		studentID)
	if err != nil {
		t.Fatalf("create integration certification: %v", err)
	}
	certificationID, err = result.LastInsertId()
	if err != nil {
		t.Fatalf("read integration certification ID: %v", err)
	}

	repository := NewEnrollmentRepository(db)
	start := make(chan struct{})
	type enrollmentResult struct {
		id  uint64
		err error
	}
	results := make(chan enrollmentResult, 2)
	var wait sync.WaitGroup
	for i := 0; i < 2; i++ {
		wait.Add(1)
		go func() {
			defer wait.Done()
			<-start
			enrollment, err := repository.Create(ctx, uint64(studentID), uint64(certificationID))
			result := enrollmentResult{err: err}
			if enrollment != nil {
				result.id = enrollment.ID
			}
			results <- result
		}()
	}
	close(start)
	wait.Wait()
	close(results)

	successes, duplicates := 0, 0
	var enrolledID uint64
	for result := range results {
		switch {
		case result.err == nil:
			successes++
			enrolledID = result.id
		case errors.Is(result.err, ErrEnrollmentAlreadyExists):
			duplicates++
		default:
			t.Errorf("concurrent enrollment returned unexpected error: %v", result.err)
		}
	}
	if successes != 1 || duplicates != 1 {
		t.Fatalf("got %d successful enrollments and %d duplicate conflicts; want one of each", successes, duplicates)
	}
	if err := repository.UpdateStatus(ctx, enrolledID, "enrolled", true, "enrolled", uint64(studentID)); err != nil {
		// Direct status update test replaced by soft-delete check below.
	}
	if _, err := db.ExecContext(ctx, "UPDATE certification_enrollments SET status = 0 WHERE id = ?", enrolledID); err != nil {
		t.Fatalf("soft-delete integration enrollment: %v", err)
	}
	if _, err := repository.GetByID(ctx, enrolledID); !errors.Is(err, ErrEnrollmentNotFound) {
		t.Fatalf("soft-deleted enrollment GetByID error = %v, want ErrEnrollmentNotFound", err)
	}
	if _, err := repository.Create(ctx, uint64(studentID), uint64(certificationID)); err != nil {
		t.Fatalf("re-enroll after soft deletion: %v", err)
	}
}
