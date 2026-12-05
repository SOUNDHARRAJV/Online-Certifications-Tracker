package handlers_test

import (
	"net/http"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"

	"online-certifications-tracker/backend/internal/models"
	"online-certifications-tracker/backend/internal/services"
)

func TestProfileUpdateAndPasswordChangeEndpoints(t *testing.T) {
	t.Run("update profile name", func(t *testing.T) {
		db, mock := authTestDB(t)
		mock.MatchExpectationsInOrder(true)
		token := issueRoleToken(t, db, models.RoleStudent)
		mock.ExpectExec(regexp.QuoteMeta("UPDATE users SET name = ? WHERE id = ? AND status = 1")).
			WithArgs("Casey Updated", uint64(2)).
			WillReturnResult(sqlmock.NewResult(0, 1))
		mock.ExpectQuery(regexp.QuoteMeta(
			"SELECT id, name, email, password_hash, role,\n       created_at, updated_at, status\nFROM users\nWHERE id = ?\nLIMIT 1",
		)).
			WithArgs(uint64(2)).
			WillReturnRows(authUserRows(2, "Casey Updated", "student@example.com", "hash", "student", 1))

		res := performJSONRequest(
			authTestRouter(t, db), http.MethodPatch, "/api/auth/me",
			`{"name":"  Casey Updated  "}`, token,
		)
		if res.Code != http.StatusOK || !strings.Contains(res.Body.String(), `"name":"Casey Updated"`) {
			t.Fatalf("status = %d, body = %s", res.Code, res.Body)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("unmet SQL expectations: %v", err)
		}
	})

	t.Run("change password validates current password and updates hash", func(t *testing.T) {
		db, mock := authTestDB(t)
		oldHash, err := services.HashPassword("CurrentPass123")
		if err != nil {
			t.Fatalf("hash password: %v", err)
		}
		token := issueRoleToken(t, db, models.RoleStudent)
		mock.ExpectQuery(regexp.QuoteMeta(
			"SELECT id, name, email, password_hash, role,\n       created_at, updated_at, status\nFROM users\nWHERE id = ?\nLIMIT 1",
		)).
			WithArgs(uint64(2)).
			WillReturnRows(authUserRows(2, "Student", "student@example.com", oldHash, "student", 1))
		mock.ExpectExec(regexp.QuoteMeta("UPDATE users SET password_hash = ? WHERE id = ? AND status = 1")).
			WithArgs(sqlmock.AnyArg(), uint64(2)).
			WillReturnResult(sqlmock.NewResult(0, 1))

		res := performJSONRequest(
			authTestRouter(t, db), http.MethodPost, "/api/auth/change-password",
			`{"current_password":"CurrentPass123","new_password":"NewSecurePassword123"}`, token,
		)
		if res.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200; body = %s", res.Code, res.Body)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("unmet SQL expectations: %v", err)
		}
	})

	t.Run("change password rejects incorrect current password", func(t *testing.T) {
		db, mock := authTestDB(t)
		oldHash, err := services.HashPassword("CurrentPass123")
		if err != nil {
			t.Fatalf("hash password: %v", err)
		}
		token := issueRoleToken(t, db, models.RoleStudent)
		mock.ExpectQuery(regexp.QuoteMeta(
			"SELECT id, name, email, password_hash, role,\n       created_at, updated_at, status\nFROM users\nWHERE id = ?\nLIMIT 1",
		)).
			WithArgs(uint64(2)).
			WillReturnRows(authUserRows(2, "Student", "student@example.com", oldHash, "student", 1))

		res := performJSONRequest(
			authTestRouter(t, db), http.MethodPost, "/api/auth/change-password",
			`{"current_password":"WrongPassword123","new_password":"NewSecurePassword123"}`, token,
		)
		if res.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want 401; body = %s", res.Code, res.Body)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("unmet SQL expectations: %v", err)
		}
	})
}

func TestStudentDashboardAndVerificationHistoryAuthorization(t *testing.T) {
	t.Run("student dashboard forbids non-students", func(t *testing.T) {
		db, mock := authTestDB(t)
		res := performJSONRequest(
			authTestRouter(t, db), http.MethodGet, "/api/student/dashboard", "",
			issueRoleToken(t, db, models.RoleMentor),
		)
		if res.Code != http.StatusForbidden {
			t.Fatalf("status = %d, want 403; body = %s", res.Code, res.Body)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("unmet SQL expectations: %v", err)
		}
	})

	t.Run("student dashboard returns aggregate stats and activity", func(t *testing.T) {
		db, mock := authTestDB(t)
		mock.ExpectQuery("(?s)SELECT.*FROM certification_enrollments.*COALESCE\\(AVG\\(progress_percent\\)").
			WithArgs(uint64(2), uint64(2), uint64(2), uint64(2), uint64(2)).
			WillReturnRows(sqlmock.NewRows([]string{
				"total", "active", "completed", "pending", "overall",
			}).AddRow(3, 2, 1, 1, 75.5))
		mock.ExpectQuery("(?s)SELECT activity, enrollment_id, certification, details, created_at").
			WithArgs(uint64(2), uint64(2)).
			WillReturnRows(sqlmock.NewRows([]string{
				"activity", "enrollment_id", "certification", "details", "created_at",
			}).AddRow("progress", 17, "Go Basics", "75% progress", time.Now()))

		res := performJSONRequest(
			authTestRouter(t, db), http.MethodGet, "/api/student/dashboard", "",
			issueRoleToken(t, db, models.RoleStudent),
		)
		if res.Code != http.StatusOK ||
			!strings.Contains(res.Body.String(), `"total_enrolled":3`) ||
			!strings.Contains(res.Body.String(), `"overall_progress":75.5`) {
			t.Fatalf("status = %d, body = %s", res.Code, res.Body)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("unmet SQL expectations: %v", err)
		}
	})

	t.Run("enrollment verifications blocks another student", func(t *testing.T) {
		db, mock := authTestDB(t)
		expectEnrollmentByID(mock, 17, enrollmentRows(17, 99, 42, "rejected", 1, 100, nil))
		res := performJSONRequest(
			authTestRouter(t, db), http.MethodGet, "/api/enrollments/17/verifications", "",
			issueRoleToken(t, db, models.RoleStudent),
		)
		if res.Code != http.StatusForbidden {
			t.Fatalf("status = %d, want 403; body = %s", res.Code, res.Body)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("unmet SQL expectations: %v", err)
		}
	})

	t.Run("verification history forbids students and serves mentors", func(t *testing.T) {
		db, mock := authTestDB(t)
		forbidden := performJSONRequest(
			authTestRouter(t, db), http.MethodGet, "/api/verifications/history", "",
			issueRoleToken(t, db, models.RoleStudent),
		)
		if forbidden.Code != http.StatusForbidden {
			t.Fatalf("student history status = %d, want 403", forbidden.Code)
		}

		mock.ExpectQuery("(?s)SELECT v\\.id, v\\.enrollment_id.*FROM certification_verifications v.*WHERE v\\.submission_status IN \\('approved', 'rejected'\\)").
			WithArgs(uint64(2)).
			WillReturnRows(sqlmock.NewRows([]string{
				"id", "enrollment_id", "student_id", "name", "email",
				"cert_id", "cert_title", "cert_provider",
				"proof_url", "proof_reference", "proof_file", "submission_status",
				"reviewer_id", "reviewer_name", "submitted_at", "decided_at", "rejection_reason",
			}).AddRow(
				8, 17, 9, "Casey Student", "casey@example.test",
				42, "Go Basics", "Acme",
				"https://cert.example/1", "", nil, "rejected",
				2, "Morgan Mentor", time.Now(), time.Now(), "Name mismatch",
			))

		res := performJSONRequest(
			authTestRouter(t, db), http.MethodGet, "/api/verifications/history", "",
			issueRoleToken(t, db, models.RoleMentor),
		)
		if res.Code != http.StatusOK || !strings.Contains(res.Body.String(), `"rejection_reason":"Name mismatch"`) {
			t.Fatalf("mentor history status = %d, body = %s", res.Code, res.Body)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("unmet SQL expectations: %v", err)
		}
	})
}
