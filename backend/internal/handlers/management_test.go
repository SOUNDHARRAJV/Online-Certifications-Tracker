package handlers_test

import (
	"database/sql"
	"net/http"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"

	"online-certifications-tracker/backend/internal/models"
)

func TestManagementRoutesEnforceRoles(t *testing.T) {
	tests := []struct {
		name       string
		role       models.UserRole
		path       string
		wantStatus int
	}{
		{name: "student cannot use admin route", role: models.RoleStudent, path: "/api/admin/users", wantStatus: http.StatusForbidden},
		{name: "mentor cannot use admin route", role: models.RoleMentor, path: "/api/admin/dashboard", wantStatus: http.StatusForbidden},
		{name: "admin cannot use mentor route", role: models.RoleAdmin, path: "/api/mentor/dashboard", wantStatus: http.StatusForbidden},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, mock := authTestDB(t)
			response := performJSONRequest(
				authTestRouter(t, db), http.MethodGet, tt.path, "",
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

func TestAdminDashboardReturnsDatabaseAggregatesAndRecentActivity(t *testing.T) {
	db, mock := authTestDB(t)
	mock.ExpectQuery("(?s)SELECT.*FROM certification_verifications").
		WillReturnRows(sqlmock.NewRows([]string{
			"total_users", "total_students", "total_mentors", "total_certifications",
			"active_enrollments", "completed_certifications", "pending_verifications",
		}).AddRow(15, 9, 4, 12, 21, 6, 3))
	mock.ExpectQuery("SELECT activity, user_name, certification, details, created_at").
		WithArgs(10).
		WillReturnRows(sqlmock.NewRows([]string{
			"activity", "user_name", "certification", "details", "created_at",
		}).AddRow("progress", "Casey Student", "Go Basics", "50% progress", time.Now()))

	response := performJSONRequest(
		authTestRouter(t, db), http.MethodGet, "/api/admin/dashboard", "",
		issueRoleToken(t, db, models.RoleAdmin),
	)
	if response.Code != http.StatusOK ||
		!strings.Contains(response.Body.String(), `"total_users":15`) ||
		!strings.Contains(response.Body.String(), `"pending_verification_requests":3`) ||
		!strings.Contains(response.Body.String(), `"user_name":"Casey Student"`) {
		t.Fatalf("unexpected admin dashboard response: %d %s", response.Code, response.Body)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet SQL expectations: %v", err)
	}
}

func TestAdminUserSearchAndRoleFilter(t *testing.T) {
	db, mock := authTestDB(t)
	countQuery := "SELECT COUNT(*) FROM users WHERE (? = '' OR name LIKE ? OR email LIKE ?) AND role = ?"
	mock.ExpectQuery(regexp.QuoteMeta(countQuery)).
		WithArgs("Casey", "%Casey%", "%Casey%", models.RoleStudent).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
	listQuery := `
SELECT id, name, email, role, created_at, updated_at, status
FROM users WHERE (? = '' OR name LIKE ? OR email LIKE ?) AND role = ?
ORDER BY created_at DESC, id DESC
LIMIT ? OFFSET ?`
	mock.ExpectQuery(regexp.QuoteMeta(listQuery)).
		WithArgs("Casey", "%Casey%", "%Casey%", models.RoleStudent, 20, int64(0)).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "name", "email", "role", "created_at", "updated_at", "status",
		}).AddRow(5, "Casey Student", "casey@example.test", "student", time.Now(), time.Now(), 1))

	response := performJSONRequest(
		authTestRouter(t, db), http.MethodGet, "/api/admin/users?search=Casey&role=student", "",
		issueRoleToken(t, db, models.RoleAdmin),
	)
	if response.Code != http.StatusOK ||
		!strings.Contains(response.Body.String(), `"name":"Casey Student"`) ||
		strings.Contains(response.Body.String(), "password_hash") {
		t.Fatalf("unexpected user search response: %d %s", response.Code, response.Body)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet SQL expectations: %v", err)
	}
}

func TestMentorCannotReadUnassignedStudent(t *testing.T) {
	db, mock := authTestDB(t)
	mock.ExpectQuery(regexp.QuoteMeta(`
SELECT u.id, u.name, u.email, u.role
FROM users u
JOIN mentor_student_mapping m ON m.student_id = u.id
WHERE m.mentor_id = ? AND m.student_id = ? AND m.status = 1
  AND u.role = 'student' AND u.status = 1`)).
		WithArgs(uint64(2), uint64(9)).
		WillReturnError(sql.ErrNoRows)

	response := performJSONRequest(
		authTestRouter(t, db), http.MethodGet, "/api/mentor/students/9", "",
		issueRoleToken(t, db, models.RoleMentor),
	)
	if response.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404 for unassigned student; body=%s", response.Code, response.Body)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet SQL expectations: %v", err)
	}
}

func TestMentorCanReadAssignedStudentAndProofHistory(t *testing.T) {
	db, mock := authTestDB(t)
	mock.ExpectQuery(regexp.QuoteMeta(`
SELECT u.id, u.name, u.email, u.role
FROM users u
JOIN mentor_student_mapping m ON m.student_id = u.id
WHERE m.mentor_id = ? AND m.student_id = ? AND m.status = 1
  AND u.role = 'student' AND u.status = 1`)).
		WithArgs(uint64(2), uint64(9)).
		WillReturnRows(sqlmock.NewRows([]string{"id", "name", "email", "role"}).
			AddRow(9, "Assigned Student", "assigned@example.test", "student"))
	mock.ExpectQuery(regexp.QuoteMeta(`
SELECT e.id, e.certification_id, c.title, e.progress_percent, e.enrollment_status,
       e.updated_at, e.verified_by, e.verified_at
FROM certification_enrollments e
JOIN certifications c ON c.id = e.certification_id
WHERE e.user_id = ? AND e.status = 1
ORDER BY e.updated_at DESC, e.id DESC`)).
		WithArgs(uint64(9)).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "certification_id", "title", "progress_percent", "enrollment_status", "updated_at", "verified_by", "verified_at",
		}).AddRow(17, 42, "Go Basics", 35, "in_progress", time.Now(), nil, nil))
	mock.ExpectQuery(regexp.QuoteMeta(`
SELECT u.id, u.name, e.id, c.title, pl.progress_percent, pl.note, pl.created_at
FROM certification_progress_logs pl
JOIN certification_enrollments e ON e.id = pl.enrollment_id
JOIN certifications c ON c.id = e.certification_id
JOIN users u ON u.id = e.user_id
WHERE u.id = ? AND e.status = 1
ORDER BY pl.created_at DESC, pl.id DESC LIMIT ?`)).
		WithArgs(uint64(9), 10).
		WillReturnRows(sqlmock.NewRows([]string{
			"student_id", "student_name", "enrollment_id", "certification", "progress_percent", "note", "created_at",
		}).AddRow(9, "Assigned Student", 17, "Go Basics", 35, "Started module 2", time.Now()))
	mock.ExpectQuery(regexp.QuoteMeta(verificationSelectForTest + " WHERE v.student_id = ? AND e.status = 1 ORDER BY v.submitted_at DESC, v.id DESC")).
		WithArgs(uint64(9)).
		WillReturnRows(verificationRows(8, 17, 9, "rejected", 2, time.Now(), "Name mismatch"))

	response := performJSONRequest(
		authTestRouter(t, db), http.MethodGet, "/api/mentor/students/9", "",
		issueRoleToken(t, db, models.RoleMentor),
	)
	if response.Code != http.StatusOK ||
		!strings.Contains(response.Body.String(), `"name":"Assigned Student"`) ||
		!strings.Contains(response.Body.String(), `"progress_percent":35`) ||
		!strings.Contains(response.Body.String(), `"proof_url":"https://cert.example/proof"`) {
		t.Fatalf("unexpected assigned student response: %d %s", response.Code, response.Body)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet SQL expectations: %v", err)
	}
}

func TestAdminCannotDeactivateOwnAccount(t *testing.T) {
	db, mock := authTestDB(t)
	response := performJSONRequest(
		authTestRouter(t, db), http.MethodPatch, "/api/admin/users/2/status",
		`{"status":0}`, issueRoleToken(t, db, models.RoleAdmin),
	)
	if response.Code != http.StatusConflict {
		t.Fatalf("status = %d, want 409; body=%s", response.Code, response.Body)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet SQL expectations: %v", err)
	}
}
