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
	"online-certifications-tracker/backend/internal/models"
)

func TestMySQLStage8AssignmentsAndDashboardMetrics(t *testing.T) {
	if os.Getenv("MYSQL_INTEGRATION") != "1" {
		t.Skip("set MYSQL_INTEGRATION=1 to run the Stage 8 MySQL integration test")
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
	userIDs := make([]uint64, 0, 4)
	certificationIDs := make([]uint64, 0, 2)
	enrollmentIDs := make([]uint64, 0, 2)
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

	management := NewManagementRepository(db)
	before, err := management.AdminDashboard(ctx)
	if err != nil {
		t.Fatalf("read baseline admin dashboard: %v", err)
	}
	for index, role := range []string{"admin", "mentor", "mentor", "student"} {
		result, err := db.ExecContext(ctx, `
INSERT INTO users (name, email, password_hash, role)
VALUES (?, ?, 'not-a-login-hash', ?)`,
			"Stage 8 "+role, "stage8-"+role+"-"+strconv.Itoa(index)+"-"+suffix+"@example.test", role)
		if err != nil {
			t.Fatalf("create integration %s: %v", role, err)
		}
		id, err := result.LastInsertId()
		if err != nil {
			t.Fatalf("read integration %s ID: %v", role, err)
		}
		userIDs = append(userIDs, uint64(id))
	}
	adminID, firstMentorID, secondMentorID, studentID := userIDs[0], userIDs[1], userIDs[2], userIDs[3]

	if _, err := management.CreateAssignment(ctx, firstMentorID, studentID); err != nil {
		t.Fatalf("create initial mentor assignment: %v", err)
	}
	if _, err := management.CreateAssignment(ctx, firstMentorID, studentID); !errors.Is(err, ErrAssignmentExists) {
		t.Fatalf("duplicate active assignment error = %v, want ErrAssignmentExists", err)
	}
	if _, err := management.CreateAssignment(ctx, secondMentorID, studentID); err != nil {
		t.Fatalf("reassign student to second mentor: %v", err)
	}
	assignments, totalAssignments, err := management.ListAssignments(ctx, 100, 0)
	if err != nil {
		t.Fatalf("list assignment history: %v", err)
	}
	studentAssignments := make([]models.MentorAssignment, 0, 2)
	for _, item := range assignments {
		if item.Student.ID == studentID {
			studentAssignments = append(studentAssignments, item)
		}
	}
	if totalAssignments < 2 || len(studentAssignments) != 2 ||
		studentAssignments[0].Active == studentAssignments[1].Active {
		t.Fatalf("student assignment history = %+v, total %d; want one active and one ended row", studentAssignments, totalAssignments)
	}

	for i := 1; i <= 2; i++ {
		result, err := db.ExecContext(ctx, `
INSERT INTO certifications (
  title, description, provider, category, difficulty, hours, enrollment_open, created_by
)
VALUES (?, 'Stage 8 integration fixture', 'Test provider', 'Testing', 'beginner', 1, 1, ?)`,
			"Stage 8 "+suffix+" "+strconv.Itoa(i), adminID)
		if err != nil {
			t.Fatalf("create integration certification: %v", err)
		}
		certificationRowID, err := result.LastInsertId()
		if err != nil {
			t.Fatalf("read integration certification ID: %v", err)
		}
		certificationIDs = append(certificationIDs, uint64(certificationRowID))
	}

	result, err := db.ExecContext(ctx, `
INSERT INTO certification_enrollments
  (certification_id, user_id, progress_percent, enrollment_status, verified_by, verified_at)
VALUES (?, ?, 100, 'verified', ?, CURRENT_TIMESTAMP)`, certificationIDs[0], studentID, secondMentorID)
	if err != nil {
		t.Fatalf("create completed integration enrollment: %v", err)
	}
	completedID, err := result.LastInsertId()
	if err != nil {
		t.Fatalf("read completed enrollment ID: %v", err)
	}
	enrollmentIDs = append(enrollmentIDs, uint64(completedID))

	result, err = db.ExecContext(ctx, `
INSERT INTO certification_enrollments
  (certification_id, user_id, progress_percent, enrollment_status)
VALUES (?, ?, 100, 'submitted')`, certificationIDs[1], studentID)
	if err != nil {
		t.Fatalf("create pending integration enrollment: %v", err)
	}
	pendingID, err := result.LastInsertId()
	if err != nil {
		t.Fatalf("read pending enrollment ID: %v", err)
	}
	enrollmentIDs = append(enrollmentIDs, uint64(pendingID))
	if _, err := db.ExecContext(ctx, `
INSERT INTO certification_verifications
  (enrollment_id, student_id, proof_reference)
VALUES (?, ?, ?)`, pendingID, studentID, "STAGE8-"+suffix); err != nil {
		t.Fatalf("create pending verification fixture: %v", err)
	}
	if _, err := db.ExecContext(ctx, `
INSERT INTO certification_progress_logs (enrollment_id, progress_percent, note, created_by)
VALUES (?, 75, 'Integration progress', ?)`, pendingID, studentID); err != nil {
		t.Fatalf("create progress activity fixture: %v", err)
	}

	after, err := management.AdminDashboard(ctx)
	if err != nil {
		t.Fatalf("read admin dashboard: %v", err)
	}
	if after.TotalUsers-before.TotalUsers != 4 ||
		after.TotalStudents-before.TotalStudents != 1 ||
		after.TotalMentors-before.TotalMentors != 2 ||
		after.TotalCertifications-before.TotalCertifications != 2 ||
		after.ActiveEnrollments-before.ActiveEnrollments != 2 ||
		after.CompletedCertifications-before.CompletedCertifications != 1 ||
		after.PendingVerificationRequests-before.PendingVerificationRequests != 1 {
		t.Fatalf("dashboard deltas do not match fixtures: before=%+v after=%+v", before, after)
	}
	activity, err := management.RecentPlatformActivity(ctx, 10)
	if err != nil || len(activity) == 0 {
		t.Fatalf("recent platform activity = %+v, error = %v", activity, err)
	}

	mentorDashboard, err := management.MentorDashboard(ctx, secondMentorID)
	if err != nil {
		t.Fatalf("read mentor dashboard: %v", err)
	}
	if mentorDashboard.TotalAssignedStudents != 1 || mentorDashboard.ActiveStudents != 1 ||
		mentorDashboard.CompletedCertifications != 1 || mentorDashboard.PendingVerificationRequests != 1 {
		t.Fatalf("mentor dashboard = %+v; want one assigned/active student, completion, and pending review", mentorDashboard)
	}
	students, totalStudents, err := management.MentorStudents(ctx, secondMentorID, 10, 0)
	if err != nil || totalStudents != 1 || len(students) != 1 ||
		students[0].ActiveEnrollmentCount != 2 {
		t.Fatalf("mentor students = %+v total %d error %v", students, totalStudents, err)
	}
	progress, err := management.MentorRecentProgress(ctx, secondMentorID, 10)
	if err != nil || len(progress) != 1 || progress[0].StudentID != studentID {
		t.Fatalf("mentor progress = %+v error %v", progress, err)
	}
	attention, err := management.StudentNeedsAttention(ctx, secondMentorID, 10)
	if err != nil || len(attention) != 1 || attention[0].Student.ID != studentID {
		t.Fatalf("students requiring attention = %+v error %v", attention, err)
	}
	student, err := management.MentorStudent(ctx, secondMentorID, studentID)
	if err != nil {
		t.Fatalf("read assigned student details: %v", err)
	}
	if student.Student.ID != studentID || len(student.ActiveEnrollments) != 2 ||
		len(student.RecentActivity) != 1 || len(student.VerificationHistory) != 1 ||
		student.VerificationHistory[0].ProofReference != "STAGE8-"+suffix {
		t.Fatalf("mentor student details do not match fixture data: %+v", student)
	}
	if err := management.SetUserStatus(ctx, studentID, 0); err != nil {
		t.Fatalf("deactivate integration student: %v", err)
	}
	deactivated, err := management.GetUser(ctx, studentID)
	if err != nil || deactivated.Status != 0 {
		t.Fatalf("deactivated account = %+v, error %v", deactivated, err)
	}
	if err := management.SetUserStatus(ctx, studentID, 1); err != nil {
		t.Fatalf("reactivate integration student: %v", err)
	}
	reinstated, err := management.GetUser(ctx, studentID)
	if err != nil || reinstated.Status != 1 {
		t.Fatalf("reactivated account = %+v, error %v", reinstated, err)
	}
	if err := management.SetUserRole(ctx, studentID, "mentor"); !errors.Is(err, ErrUserHasAssignment) {
		t.Fatalf("role change with active assignment = %v, want ErrUserHasAssignment", err)
	}
	var activeAssignmentID uint64
	for _, assignment := range studentAssignments {
		if assignment.Active {
			activeAssignmentID = assignment.ID
			break
		}
	}
	if activeAssignmentID == 0 {
		t.Fatal("active assignment missing from history")
	}
	if err := management.EndAssignment(ctx, activeAssignmentID); err != nil {
		t.Fatalf("end integration assignment: %v", err)
	}
	if err := management.SetUserRole(ctx, studentID, "mentor"); err != nil {
		t.Fatalf("change role after ending assignment: %v", err)
	}
	changedRole, err := management.GetUser(ctx, studentID)
	if err != nil || changedRole.Role != "mentor" {
		t.Fatalf("changed role account = %+v, error %v", changedRole, err)
	}
	if err := management.SetUserRole(ctx, studentID, "student"); err != nil {
		t.Fatalf("restore integration student role: %v", err)
	}
}
