package repositories

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"online-certifications-tracker/backend/internal/config"
	"online-certifications-tracker/backend/internal/database"
)

const integrationDatabaseName = "online_certifications_tracker_test"

func requireIntegrationDatabase(t *testing.T, cfg config.Config) {
	t.Helper()
	if cfg.DBName != integrationDatabaseName {
		t.Fatalf("refusing MySQL integration test on DB_NAME=%q; use %q", cfg.DBName, integrationDatabaseName)
	}
}

func TestMySQLSeedData(t *testing.T) {
	if os.Getenv("MYSQL_INTEGRATION") != "1" {
		t.Skip("set MYSQL_INTEGRATION=1 to run the MySQL seed-data integration test")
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
		t.Fatalf("load database configuration: %v", err)
	}
	requireIntegrationDatabase(t, cfg)
	db, err := database.Connect(cfg)
	if err != nil {
		t.Fatalf("connect to MySQL test database: %v", err)
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	assertCount := func(description, query string, expected int, args ...any) {
		t.Helper()
		var count int
		if err := db.QueryRowContext(ctx, query, args...).Scan(&count); err != nil {
			t.Fatalf("%s query failed: %v", description, err)
		}
		if count != expected {
			t.Fatalf("%s count = %d, want %d", description, count, expected)
		}
	}

	for _, account := range []struct {
		email string
		role  string
	}{
		{"avery.admin@example.test", "admin"},
		{"jordan.admin@example.test", "admin"},
		{"morgan.mentor@example.test", "mentor"},
		{"riley.mentor@example.test", "mentor"},
		{"casey.student@example.test", "student"},
		{"taylor.student@example.test", "student"},
		{"quinn.student@example.test", "student"},
	} {
		assertCount("active seeded "+account.role+" account "+account.email,
			"SELECT COUNT(*) FROM users WHERE email = ? AND role = ? AND status = 1",
			1, account.email, account.role)
	}

	assertCount("seeded mentor-student assignments", `
SELECT COUNT(*) FROM mentor_student_mapping m
JOIN users mentor ON mentor.id = m.mentor_id
JOIN users student ON student.id = m.student_id
WHERE m.status = 1 AND (
  (mentor.email = 'morgan.mentor@example.test' AND student.email IN ('casey.student@example.test', 'taylor.student@example.test'))
  OR (mentor.email = 'riley.mentor@example.test' AND student.email = 'quinn.student@example.test')
 )`, 3)
	assertCount("representative seeded certifications", `
SELECT COUNT(*) FROM certifications
WHERE title IN (
  'Google Data Analytics Professional Certificate',
  'AWS Certified Cloud Practitioner',
  'IBM Data Science Professional Certificate'
) AND status = 1`, 3)
	assertCount("representative seeded enrollments", `
SELECT COUNT(*) FROM certification_enrollments e
JOIN users u ON u.id = e.user_id
JOIN certifications c ON c.id = e.certification_id
WHERE (u.email = 'casey.student@example.test' AND c.title = 'IBM Data Science Professional Certificate' AND e.enrollment_status = 'submitted')
   OR (u.email = 'taylor.student@example.test' AND c.title = 'AWS Certified Cloud Practitioner' AND e.enrollment_status = 'verified')`, 2)
	assertCount("pending and approved seeded verification history", `
SELECT COUNT(*) FROM certification_verifications v
JOIN users u ON u.id = v.student_id
WHERE (u.email = 'casey.student@example.test' AND v.submission_status = 'pending')
   OR (u.email = 'taylor.student@example.test' AND v.submission_status = 'approved')`, 2)
	assertCount("seeded progress history", `
SELECT COUNT(*) FROM certification_progress_logs l
JOIN certification_enrollments e ON e.id = l.enrollment_id
JOIN users u ON u.id = e.user_id
JOIN certifications c ON c.id = e.certification_id
WHERE u.email IN ('casey.student@example.test', 'taylor.student@example.test')
  AND c.title IN (
    'Google Data Analytics Professional Certificate',
    'AWS Certified Cloud Practitioner',
    'IBM Data Science Professional Certificate',
    'Microsoft Azure Fundamentals (AZ-900)'
  )`, 8)
}
