package repositories

import (
	"context"
	"errors"
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"

	"online-certifications-tracker/backend/internal/models"
)

func TestCreateAssignmentReassignsAndKeepsHistory(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("create SQL mock: %v", err)
	}
	defer db.Close()
	repository := NewManagementRepository(db)
	createdAt := time.Now()

	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta(`
SELECT id, role, status FROM users WHERE id IN (?, ?) ORDER BY id FOR UPDATE`)).
		WithArgs(uint64(3), uint64(5)).
		WillReturnRows(sqlmock.NewRows([]string{"id", "role", "status"}).
			AddRow(3, models.RoleMentor, 1).
			AddRow(5, models.RoleStudent, 1))
	mock.ExpectQuery(regexp.QuoteMeta(`
SELECT id, mentor_id FROM mentor_student_mapping
WHERE student_id = ? AND status = 1 FOR UPDATE`)).
		WithArgs(uint64(5)).
		WillReturnRows(sqlmock.NewRows([]string{"id", "mentor_id"}).AddRow(10, 4))
	mock.ExpectExec(regexp.QuoteMeta(`
UPDATE mentor_student_mapping
SET status = 0, ended_at = CURRENT_TIMESTAMP
WHERE id = ? AND status = 1`)).
		WithArgs(uint64(10)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(regexp.QuoteMeta(`
INSERT INTO mentor_student_mapping (mentor_id, student_id)
VALUES (?, ?)`)).
		WithArgs(uint64(3), uint64(5)).
		WillReturnResult(sqlmock.NewResult(11, 1))
	mock.ExpectCommit()
	mock.ExpectQuery(regexp.QuoteMeta(assignmentSelect + "WHERE m.id = ?")).
		WithArgs(uint64(11)).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "created_at", "ended_at", "status",
			"mentor_id", "mentor_name", "mentor_email", "mentor_role",
			"student_id", "student_name", "student_email", "student_role",
		}).AddRow(
			11, createdAt, nil, 1,
			3, "Mentor", "mentor@example.test", "mentor",
			5, "Student", "student@example.test", "student",
		))

	assignment, err := repository.CreateAssignment(context.Background(), 3, 5)
	if err != nil {
		t.Fatalf("CreateAssignment() error: %v", err)
	}
	if assignment.ID != 11 || !assignment.Active ||
		assignment.Mentor.Role != models.RoleMentor || assignment.Student.Role != models.RoleStudent {
		t.Fatalf("CreateAssignment() = %+v, want the new active role-checked assignment", assignment)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet SQL expectations: %v", err)
	}
}

func TestCreateAssignmentRejectsDuplicateActivePair(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("create SQL mock: %v", err)
	}
	defer db.Close()
	repository := NewManagementRepository(db)

	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta(`
SELECT id, role, status FROM users WHERE id IN (?, ?) ORDER BY id FOR UPDATE`)).
		WithArgs(uint64(3), uint64(5)).
		WillReturnRows(sqlmock.NewRows([]string{"id", "role", "status"}).
			AddRow(3, models.RoleMentor, 1).
			AddRow(5, models.RoleStudent, 1))
	mock.ExpectQuery(regexp.QuoteMeta(`
SELECT id, mentor_id FROM mentor_student_mapping
WHERE student_id = ? AND status = 1 FOR UPDATE`)).
		WithArgs(uint64(5)).
		WillReturnRows(sqlmock.NewRows([]string{"id", "mentor_id"}).AddRow(10, 3))
	mock.ExpectRollback()

	_, err = repository.CreateAssignment(context.Background(), 3, 5)
	if !errors.Is(err, ErrAssignmentExists) {
		t.Fatalf("CreateAssignment() error = %v, want ErrAssignmentExists", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet SQL expectations: %v", err)
	}
}

func TestSetUserStatusProtectsLastActiveAdministrator(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("create SQL mock: %v", err)
	}
	defer db.Close()
	repository := NewManagementRepository(db)

	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta(`
SELECT id FROM users WHERE role = 'admin' AND status = 1 ORDER BY id FOR UPDATE`)).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(9))
	mock.ExpectQuery(regexp.QuoteMeta("SELECT role, status FROM users WHERE id = ? FOR UPDATE")).
		WithArgs(uint64(9)).
		WillReturnRows(sqlmock.NewRows([]string{"role", "status"}).AddRow("admin", 1))
	mock.ExpectRollback()

	if err := repository.SetUserStatus(context.Background(), 9, 0); !errors.Is(err, ErrLastAdmin) {
		t.Fatalf("SetUserStatus() error = %v, want ErrLastAdmin", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet SQL expectations: %v", err)
	}
}

func TestSetUserStatusDeactivatesAccountTransactionally(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("create SQL mock: %v", err)
	}
	defer db.Close()
	repository := NewManagementRepository(db)

	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta(`
SELECT id FROM users WHERE role = 'admin' AND status = 1 ORDER BY id FOR UPDATE`)).
		WillReturnRows(sqlmock.NewRows([]string{"id"}))
	mock.ExpectQuery(regexp.QuoteMeta("SELECT role, status FROM users WHERE id = ? FOR UPDATE")).
		WithArgs(uint64(5)).
		WillReturnRows(sqlmock.NewRows([]string{"role", "status"}).AddRow("student", 1))
	mock.ExpectExec(regexp.QuoteMeta("UPDATE users SET status = ? WHERE id = ?")).
		WithArgs(uint8(0), uint64(5)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	if err := repository.SetUserStatus(context.Background(), 5, 0); err != nil {
		t.Fatalf("SetUserStatus() error: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet SQL expectations: %v", err)
	}
}

func TestSetUserRoleRequiresEndingActiveAssignments(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("create SQL mock: %v", err)
	}
	defer db.Close()
	repository := NewManagementRepository(db)

	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta(`
SELECT id FROM users WHERE role = 'admin' AND status = 1 ORDER BY id FOR UPDATE`)).
		WillReturnRows(sqlmock.NewRows([]string{"id"}))
	mock.ExpectQuery(regexp.QuoteMeta("SELECT role, status FROM users WHERE id = ? FOR UPDATE")).
		WithArgs(uint64(3)).
		WillReturnRows(sqlmock.NewRows([]string{"role", "status"}).AddRow("mentor", 1))
	mock.ExpectQuery(regexp.QuoteMeta(`
SELECT EXISTS(
  SELECT 1 FROM mentor_student_mapping
  WHERE status = 1 AND (mentor_id = ? OR student_id = ?)
)`)).
		WithArgs(uint64(3), uint64(3)).
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))
	mock.ExpectRollback()

	if err := repository.SetUserRole(context.Background(), 3, models.RoleStudent); !errors.Is(err, ErrUserHasAssignment) {
		t.Fatalf("SetUserRole() error = %v, want ErrUserHasAssignment", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet SQL expectations: %v", err)
	}
}
