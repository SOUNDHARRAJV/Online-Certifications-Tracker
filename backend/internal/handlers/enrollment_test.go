package handlers_test

import (
	"database/sql"
	"errors"
	"net/http"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	mysql "github.com/go-sql-driver/mysql"
	"online-certifications-tracker/backend/internal/models"
)

const enrollmentSelectForTest = `
SELECT certification_enrollments.id, certification_enrollments.user_id,
       certifications.id, certifications.title, certifications.provider,
       certifications.category, certifications.difficulty, certifications.hours,
       certification_enrollments.progress_percent,
       certification_enrollments.current_module, certification_enrollments.completed_modules,
       certification_enrollments.enrollment_status,
       certification_enrollments.created_at, certification_enrollments.status,
       certification_enrollments.proof_file
FROM certification_enrollments
JOIN certifications ON certifications.id = certification_enrollments.certification_id`

func enrollmentRows(id, studentID, certificationID uint64, status string, active uint8, progress uint8, proof any) *sqlmock.Rows {
	now := time.Now()
	return sqlmock.NewRows([]string{
		"id", "user_id", "certification_id", "title", "provider", "category", "difficulty", "hours",
		"progress_percent", "current_module", "completed_modules", "enrollment_status", "created_at", "status", "proof_file",
	}).AddRow(
		id, studentID, certificationID, "Go Fundamentals", "Acme", "Programming", "beginner", 12.5,
		progress, "Current module", []byte(`["Module 1"]`), status, now, active, proof,
	)
}

func expectEnrollmentByID(mock sqlmock.Sqlmock, id uint64, rows *sqlmock.Rows) {
	mock.ExpectQuery(regexp.QuoteMeta(enrollmentSelectForTest + " WHERE certification_enrollments.id = ? AND certification_enrollments.status = 1")).
		WithArgs(id).
		WillReturnRows(rows)
}

func TestCreateEnrollmentUsesAuthenticatedStudentAndHandlesConflicts(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		db, mock := authTestDB(t)
		mock.ExpectBegin()
		mock.ExpectQuery(regexp.QuoteMeta(`
SELECT id FROM certifications
WHERE id = ? AND status = 1 AND enrollment_open = 1
FOR UPDATE`)).WithArgs(uint64(42)).
			WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(42))
		mock.ExpectExec(regexp.QuoteMeta(`
INSERT INTO certification_enrollments (certification_id, user_id, enrollment_status)
VALUES (?, ?, 'enrolled')`)).WithArgs(uint64(42), uint64(2)).
			WillReturnResult(sqlmock.NewResult(17, 1))
		mock.ExpectCommit()
		expectEnrollmentByID(mock, 17, enrollmentRows(17, 2, 42, "enrolled", 1, 0, nil))

		response := performJSONRequest(
			authTestRouter(t, db),
			http.MethodPost,
			"/api/enrollments",
			`{"certification_id":42,"user_id":999}`,
			issueRoleToken(t, db, models.RoleStudent),
		)
		if response.Code != http.StatusCreated {
			t.Fatalf("status = %d, want 201; body=%s", response.Code, response.Body)
		}
		if !strings.Contains(response.Body.String(), `"student_id":2`) ||
			strings.Contains(response.Body.String(), `"student_id":999`) ||
			!strings.Contains(response.Body.String(), `"status":"enrolled"`) {
			t.Fatalf("unexpected enrollment response: %s", response.Body)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("unmet SQL expectations: %v", err)
		}
	})

	t.Run("duplicate active enrollment", func(t *testing.T) {
		db, mock := authTestDB(t)
		mock.ExpectBegin()
		mock.ExpectQuery(regexp.QuoteMeta(`
SELECT id FROM certifications
WHERE id = ? AND status = 1 AND enrollment_open = 1
FOR UPDATE`)).WithArgs(uint64(42)).
			WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(42))
		mock.ExpectExec(regexp.QuoteMeta(`
INSERT INTO certification_enrollments (certification_id, user_id, enrollment_status)
VALUES (?, ?, 'enrolled')`)).WithArgs(uint64(42), uint64(2)).
			WillReturnError(&mysql.MySQLError{Number: 1062})
		mock.ExpectRollback()

		response := performJSONRequest(
			authTestRouter(t, db), http.MethodPost, "/api/enrollments",
			`{"certification_id":42}`, issueRoleToken(t, db, models.RoleStudent),
		)
		if response.Code != http.StatusConflict {
			t.Fatalf("status = %d, want 409; body=%s", response.Code, response.Body)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("unmet SQL expectations: %v", err)
		}
	})

	t.Run("inactive or missing certification", func(t *testing.T) {
		db, mock := authTestDB(t)
		mock.ExpectBegin()
		mock.ExpectQuery(regexp.QuoteMeta(`
SELECT id FROM certifications
WHERE id = ? AND status = 1 AND enrollment_open = 1
FOR UPDATE`)).WithArgs(uint64(42)).
			WillReturnError(sql.ErrNoRows)
		mock.ExpectRollback()

		response := performJSONRequest(
			authTestRouter(t, db), http.MethodPost, "/api/enrollments",
			`{"certification_id":42}`, issueRoleToken(t, db, models.RoleStudent),
		)
		if response.Code != http.StatusNotFound {
			t.Fatalf("status = %d, want 404; body=%s", response.Code, response.Body)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("unmet SQL expectations: %v", err)
		}
	})

	t.Run("invalid certification ID", func(t *testing.T) {
		db, mock := authTestDB(t)
		response := performJSONRequest(
			authTestRouter(t, db), http.MethodPost, "/api/enrollments",
			`{"certification_id":0}`, issueRoleToken(t, db, models.RoleStudent),
		)
		if response.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want 400; body=%s", response.Code, response.Body)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("unexpected database operation: %v", err)
		}
	})
}

func TestEnrollmentDetailsEnforceStudentMentorAndAdminAccess(t *testing.T) {
	tests := []struct {
		name       string
		role       models.UserRole
		studentID  uint64
		assigned   bool
		wantStatus int
	}{
		{name: "student cannot access another student", role: models.RoleStudent, studentID: 9, wantStatus: http.StatusForbidden},
		{name: "assigned mentor can access", role: models.RoleMentor, studentID: 9, assigned: true, wantStatus: http.StatusOK},
		{name: "unassigned mentor denied", role: models.RoleMentor, studentID: 9, wantStatus: http.StatusForbidden},
		{name: "admin can access", role: models.RoleAdmin, studentID: 9, wantStatus: http.StatusOK},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, mock := authTestDB(t)
			expectEnrollmentByID(mock, 17, enrollmentRows(17, tt.studentID, 42, "in_progress", 1, 35, nil))
			if tt.role == models.RoleMentor {
				mock.ExpectQuery(regexp.QuoteMeta(`
SELECT EXISTS(
	SELECT 1 FROM mentor_student_mapping
	WHERE mentor_id = ? AND student_id = ? AND status = 1
)`)).WithArgs(uint64(2), tt.studentID).
					WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(tt.assigned))
			}
			response := performJSONRequest(
				authTestRouter(t, db), http.MethodGet, "/api/enrollments/17", "",
				issueRoleToken(t, db, tt.role),
			)
			if response.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d; body=%s", response.Code, tt.wantStatus, response.Body)
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Fatalf("unmet SQL expectations: %v", err)
			}
		})
	}
}

func TestStudentCannotModifyAnotherStudentsEnrollment(t *testing.T) {
	tests := []struct {
		name   string
		method string
		path   string
		body   string
	}{
		{
			name:   "status",
			method: http.MethodPatch,
			path:   "/api/enrollments/17/status",
			body:   `{"status":"in_progress"}`,
		},
		{
			name:   "progress",
			method: http.MethodPost,
			path:   "/api/enrollments/17/progress",
			body:   `{"progress_percent":80}`,
		},
		{
			name:   "proof",
			method: http.MethodPost,
			path:   "/api/enrollments/17/proof",
			body:   `{"proof_reference":"CERT-123"}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, mock := authTestDB(t)
			expectEnrollmentByID(mock, 17, enrollmentRows(17, 9, 42, "in_progress", 1, 60, nil))
			response := performJSONRequest(
				authTestRouter(t, db), tt.method, tt.path, tt.body,
				issueRoleToken(t, db, models.RoleStudent),
			)
			if response.Code != http.StatusForbidden {
				t.Fatalf("status = %d, want 403; body=%s", response.Code, response.Body)
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Fatalf("unmet SQL expectations: %v", err)
			}
		})
	}
}

func TestEnrollmentHistoryIsPaginatedAndScopedToAuthenticatedStudent(t *testing.T) {
	db, mock := authTestDB(t)
	mock.ExpectQuery(regexp.QuoteMeta("SELECT COUNT(*) FROM certification_enrollments WHERE user_id = ? AND certification_enrollments.status = 1")).
		WithArgs(uint64(2)).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(7))
	listQuery := enrollmentSelectForTest +
		" WHERE user_id = ? AND certification_enrollments.status = 1 ORDER BY certification_enrollments.created_at DESC, certification_enrollments.id DESC LIMIT ? OFFSET ?"
	historyRows := enrollmentRows(17, 2, 42, "rejected", 1, 100, "proof-v1.pdf").
		AddRow(18, 2, 43, "Go Advanced", "Acme", "Programming", "intermediate", 20.0,
			100, "Capstone", []byte(`["Module 1","Capstone"]`), "verified", time.Now(), 1, "proof.pdf")
	mock.ExpectQuery(regexp.QuoteMeta(listQuery)).
		WithArgs(uint64(2), 5, int64(5)).
		WillReturnRows(historyRows)

	response := performJSONRequest(
		authTestRouter(t, db), http.MethodGet, "/api/enrollments/history?page=2&page_size=5", "",
		issueRoleToken(t, db, models.RoleStudent),
	)
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body=%s", response.Code, response.Body)
	}
	if !strings.Contains(response.Body.String(), `"status":"rejected"`) ||
		!strings.Contains(response.Body.String(), `"completion_status":"completed"`) ||
		!strings.Contains(response.Body.String(), `"progress_percent":100`) ||
		!strings.Contains(response.Body.String(), `"total":7`) ||
		!strings.Contains(response.Body.String(), `"total_pages":2`) {
		t.Fatalf("history response omitted enrollment fields: %s", response.Body)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet SQL expectations: %v", err)
	}
}

func TestEnrollmentStudentEndpointsRejectOtherRoles(t *testing.T) {
	tests := []struct {
		method string
		path   string
		body   string
	}{
		{method: http.MethodPost, path: "/api/enrollments", body: `{"certification_id":42}`},
		{method: http.MethodGet, path: "/api/enrollments/me"},
		{method: http.MethodGet, path: "/api/enrollments/history"},
	}
	for _, tt := range tests {
		for _, role := range []models.UserRole{models.RoleMentor, models.RoleAdmin} {
			t.Run(string(role)+" "+tt.path, func(t *testing.T) {
				db, mock := authTestDB(t)
				response := performJSONRequest(
					authTestRouter(t, db), tt.method, tt.path, tt.body,
					issueRoleToken(t, db, role),
				)
				if response.Code != http.StatusForbidden {
					t.Fatalf("status = %d, want 403; body=%s", response.Code, response.Body)
				}
				if err := mock.ExpectationsWereMet(); err != nil {
					t.Fatalf("unexpected database operation: %v", err)
				}
			})
		}
	}
}

func TestStudentCannotCompleteWithoutVerification(t *testing.T) {
	db, mock := authTestDB(t)
	expectEnrollmentByID(mock, 17, enrollmentRows(17, 2, 42, "in_progress", 1, 100, "proof.pdf"))
	response := performJSONRequest(
		authTestRouter(t, db), http.MethodPatch, "/api/enrollments/17/status",
		`{"status":"verified"}`, issueRoleToken(t, db, models.RoleStudent),
	)
	if response.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want 403; body=%s", response.Code, response.Body)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet SQL expectations: %v", err)
	}
}

func TestLegacyStatusEndpointCannotBypassVerificationAudit(t *testing.T) {
	db, mock := authTestDB(t)
	expectEnrollmentByID(mock, 17, enrollmentRows(17, 9, 42, "submitted", 1, 100, "proof.pdf"))

	response := performJSONRequest(
		authTestRouter(t, db), http.MethodPatch, "/api/enrollments/17/status",
		`{"status":"verified"}`, issueRoleToken(t, db, models.RoleMentor),
	)
	if response.Code != http.StatusConflict {
		t.Fatalf("status = %d, want 409; body=%s", response.Code, response.Body)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet SQL expectations: %v", err)
	}
}

func TestEnrollmentStatusTransitionAndInternalErrors(t *testing.T) {
	t.Run("student cannot set direct status", func(t *testing.T) {
		db, mock := authTestDB(t)
		expectEnrollmentByID(mock, 17, enrollmentRows(17, 2, 42, "enrolled", 1, 0, nil))

		response := performJSONRequest(
			authTestRouter(t, db), http.MethodPatch, "/api/enrollments/17/status",
			`{"status":"in_progress"}`, issueRoleToken(t, db, models.RoleStudent),
		)
		if response.Code != http.StatusForbidden {
			t.Fatalf("status = %d, want 403; body=%s", response.Code, response.Body)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("unmet SQL expectations: %v", err)
		}
	})

	t.Run("database errors are hidden", func(t *testing.T) {
		db, mock := authTestDB(t)
		mock.ExpectBegin()
		mock.ExpectQuery(regexp.QuoteMeta(`
SELECT id FROM certifications
WHERE id = ? AND status = 1 AND enrollment_open = 1
FOR UPDATE`)).WithArgs(uint64(42)).
			WillReturnError(errors.New("sensitive SQL detail"))
		mock.ExpectRollback()
		response := performJSONRequest(
			authTestRouter(t, db), http.MethodPost, "/api/enrollments",
			`{"certification_id":42}`, issueRoleToken(t, db, models.RoleStudent),
		)
		if response.Code != http.StatusInternalServerError ||
			strings.Contains(response.Body.String(), "sensitive SQL detail") {
			t.Fatalf("database error response = %d %s", response.Code, response.Body)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("unmet SQL expectations: %v", err)
		}
	})
}
