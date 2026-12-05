package handlers_test

import (
	"net/http"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"online-certifications-tracker/backend/internal/models"
)

func TestProgressUpdateValidatesAndPreservesHistory(t *testing.T) {
	t.Run("percentage above one hundred is rejected", func(t *testing.T) {
		db, mock := authTestDB(t)
		response := performJSONRequest(
			authTestRouter(t, db), http.MethodPost, "/api/enrollments/17/progress",
			`{"progress_percent":101}`, issueRoleToken(t, db, models.RoleStudent),
		)
		if response.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want 400; body=%s", response.Code, response.Body)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("unmet SQL expectations: %v", err)
		}
	})

	t.Run("decreasing progress is rejected", func(t *testing.T) {
		db, mock := authTestDB(t)
		expectEnrollmentByID(mock, 17, enrollmentRows(17, 2, 42, "in_progress", 1, 60, nil))
		mock.ExpectBegin()
		mock.ExpectQuery(regexp.QuoteMeta(`
SELECT progress_percent, enrollment_status, status
FROM certification_enrollments
WHERE id = ? AND user_id = ?
FOR UPDATE`)).WithArgs(uint64(17), uint64(2)).
			WillReturnRows(sqlmock.NewRows([]string{"progress_percent", "enrollment_status", "status"}).
				AddRow(60, "in_progress", 1))
		mock.ExpectRollback()

		response := performJSONRequest(
			authTestRouter(t, db), http.MethodPost, "/api/enrollments/17/progress",
			`{"progress_percent":50}`, issueRoleToken(t, db, models.RoleStudent),
		)
		if response.Code != http.StatusConflict || !strings.Contains(response.Body.String(), "cannot decrease") {
			t.Fatalf("status = %d, want 409 progress decrease; body=%s", response.Code, response.Body)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("unmet SQL expectations: %v", err)
		}
	})

	t.Run("updates current state and appends a record at completion", func(t *testing.T) {
		db, mock := authTestDB(t)
		expectEnrollmentByID(mock, 17, enrollmentRows(17, 2, 42, "in_progress", 1, 80, nil))
		mock.ExpectBegin()
		mock.ExpectQuery(regexp.QuoteMeta(`
SELECT progress_percent, enrollment_status, status
FROM certification_enrollments
WHERE id = ? AND user_id = ?
FOR UPDATE`)).WithArgs(uint64(17), uint64(2)).
			WillReturnRows(sqlmock.NewRows([]string{"progress_percent", "enrollment_status", "status"}).
				AddRow(80, "in_progress", 1))
		mock.ExpectExec(regexp.QuoteMeta(`
UPDATE certification_enrollments
SET progress_percent = ?, current_module = ?, completed_modules = ?,
    enrollment_status = ?, updated_at = CURRENT_TIMESTAMP
WHERE id = ? AND user_id = ? AND status = 1`)).
			WithArgs(uint8(100), "Final assessment", sqlmock.AnyArg(), "in_progress", uint64(17), uint64(2)).
			WillReturnResult(sqlmock.NewResult(0, 1))
		mock.ExpectExec(regexp.QuoteMeta(`
INSERT INTO certification_progress_logs
  (enrollment_id, previous_progress, progress_percent, current_module, completed_modules, note, created_by)
VALUES (?, ?, ?, ?, ?, ?, ?)`)).
			WithArgs(uint64(17), uint8(80), uint8(100), "Final assessment", sqlmock.AnyArg(), "Finished", uint64(2)).
			WillReturnResult(sqlmock.NewResult(61, 1))
		now := time.Now()
		mock.ExpectQuery(regexp.QuoteMeta(`
SELECT id, enrollment_id, previous_progress, progress_percent, current_module, completed_modules,
       note, created_by, created_at
FROM certification_progress_logs WHERE id = ?`)).
			WithArgs(int64(61)).
			WillReturnRows(sqlmock.NewRows([]string{
				"id", "enrollment_id", "previous_progress", "progress_percent", "current_module", "completed_modules", "note", "created_by", "created_at",
			}).AddRow(61, 17, 80, 100, "Final assessment", `["Final assessment"]`, "Finished", 2, now))
		mock.ExpectCommit()

		response := performJSONRequest(
			authTestRouter(t, db), http.MethodPost, "/api/enrollments/17/progress",
			`{"progress_percent":100,"current_module":"Final assessment","completed_modules":["Final assessment"],"note":"Finished"}`,
			issueRoleToken(t, db, models.RoleStudent),
		)
		if response.Code != http.StatusCreated ||
			!strings.Contains(response.Body.String(), `"progress_percent":100`) ||
			!strings.Contains(response.Body.String(), `"enrollment_status":"in_progress"`) {
			t.Fatalf("status = %d, want 201 in_progress; body=%s", response.Code, response.Body)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("unmet SQL expectations: %v", err)
		}
	})
}

func TestProgressHistoryIsChronologicalAndEnrollmentScoped(t *testing.T) {
	db, mock := authTestDB(t)
	expectEnrollmentByID(mock, 17, enrollmentRows(17, 2, 42, "in_progress", 1, 60, nil))
	first, second := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)
	mock.ExpectQuery(regexp.QuoteMeta(`
SELECT pl.id, pl.enrollment_id, pl.previous_progress, pl.progress_percent, pl.current_module, pl.completed_modules,
       pl.note, pl.created_by, pl.created_at
FROM certification_progress_logs pl
JOIN certification_enrollments e ON e.id = pl.enrollment_id
WHERE pl.enrollment_id = ? AND e.status = 1
ORDER BY pl.created_at ASC, pl.id ASC`)).
		WithArgs(uint64(17)).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "enrollment_id", "previous_progress", "progress_percent", "current_module", "completed_modules", "note", "created_by", "created_at",
		}).
			AddRow(1, 17, 0, 20, "Module 1", `["Module 1"]`, "Started", 2, first).
			AddRow(2, 17, 20, 60, "Module 2", `["Module 1","Module 2"]`, "Continued", 2, second))

	response := performJSONRequest(
		authTestRouter(t, db), http.MethodGet, "/api/enrollments/17/progress", "",
		issueRoleToken(t, db, models.RoleStudent),
	)
	if response.Code != http.StatusOK ||
		strings.Index(response.Body.String(), `"progress_percent":20`) >
			strings.Index(response.Body.String(), `"progress_percent":60`) {
		t.Fatalf("expected chronological progress history; status=%d body=%s", response.Code, response.Body)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet SQL expectations: %v", err)
	}
}

func TestProofSubmissionAndVerificationAuthorization(t *testing.T) {
	t.Run("student submits proof and enrollment becomes pending verification", func(t *testing.T) {
		db, mock := authTestDB(t)
		expectEnrollmentByID(mock, 17, enrollmentRows(17, 2, 42, "in_progress", 1, 100, nil))
		mock.ExpectBegin()
		mock.ExpectQuery(regexp.QuoteMeta(`
SELECT progress_percent, enrollment_status, status
FROM certification_enrollments
WHERE id = ? AND user_id = ?
FOR UPDATE`)).WithArgs(uint64(17), uint64(2)).
			WillReturnRows(sqlmock.NewRows([]string{"progress_percent", "enrollment_status", "status"}).
				AddRow(100, "in_progress", 1))
		mock.ExpectExec(regexp.QuoteMeta(`
INSERT INTO certification_verifications
  (enrollment_id, student_id, proof_url, proof_reference)
VALUES (?, ?, ?, ?)`)).
			WithArgs(uint64(17), uint64(2), "https://cert.example/proof", nil).
			WillReturnResult(sqlmock.NewResult(8, 1))
		mock.ExpectExec(regexp.QuoteMeta(`
UPDATE certification_enrollments
SET enrollment_status = 'submitted', proof_file = ?, updated_at = CURRENT_TIMESTAMP
WHERE id = ? AND user_id = ? AND status = 1`)).
			WithArgs("https://cert.example/proof", uint64(17), uint64(2)).
			WillReturnResult(sqlmock.NewResult(0, 1))
		mock.ExpectQuery(regexp.QuoteMeta(verificationSelectForTest + " WHERE v.id = ?")).
			WithArgs(int64(8)).
			WillReturnRows(verificationRows(8, 17, 2, "pending", nil, nil, nil))
		mock.ExpectCommit()

		response := performJSONRequest(
			authTestRouter(t, db), http.MethodPost, "/api/enrollments/17/proof",
			`{"proof_url":"https://cert.example/proof","student_id":999}`,
			issueRoleToken(t, db, models.RoleStudent),
		)
		if response.Code != http.StatusCreated ||
			!strings.Contains(response.Body.String(), `"status":"pending"`) ||
			strings.Contains(response.Body.String(), `"student_id":999`) {
			t.Fatalf("status = %d, want submitted pending verification; body=%s", response.Code, response.Body)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("unmet SQL expectations: %v", err)
		}
	})

	t.Run("duplicate proof submission is rejected", func(t *testing.T) {
		db, mock := authTestDB(t)
		expectEnrollmentByID(mock, 17, enrollmentRows(17, 2, 42, "submitted", 1, 100, nil))
		mock.ExpectBegin()
		mock.ExpectQuery(regexp.QuoteMeta(`
SELECT progress_percent, enrollment_status, status
FROM certification_enrollments
WHERE id = ? AND user_id = ?
FOR UPDATE`)).WithArgs(uint64(17), uint64(2)).
			WillReturnRows(sqlmock.NewRows([]string{"progress_percent", "enrollment_status", "status"}).
				AddRow(100, "submitted", 1))
		mock.ExpectRollback()

		response := performJSONRequest(
			authTestRouter(t, db), http.MethodPost, "/api/enrollments/17/proof",
			`{"proof_reference":"CERT-123"}`, issueRoleToken(t, db, models.RoleStudent),
		)
		if response.Code != http.StatusConflict {
			t.Fatalf("status = %d, want 409; body=%s", response.Code, response.Body)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("unmet SQL expectations: %v", err)
		}
	})

	t.Run("mentor pending list is scoped to active assignments", func(t *testing.T) {
		db, mock := authTestDB(t)
		mock.ExpectQuery(regexp.QuoteMeta(verificationSelectForTest + ` WHERE v.submission_status = 'pending' AND e.status = 1 AND EXISTS (
SELECT 1 FROM mentor_student_mapping m
WHERE m.mentor_id = ? AND m.student_id = v.student_id AND m.status = 1) ORDER BY v.submitted_at ASC, v.id ASC`)).
			WithArgs(uint64(2)).
			WillReturnRows(verificationRows(8, 17, 9, "pending", nil, nil, nil))
		response := performJSONRequest(
			authTestRouter(t, db), http.MethodGet, "/api/verifications/pending", "",
			issueRoleToken(t, db, models.RoleMentor),
		)
		if response.Code != http.StatusOK ||
			!strings.Contains(response.Body.String(), `"enrollment_id":17`) ||
			!strings.Contains(response.Body.String(), `"proof_url":"https://cert.example/proof"`) {
			t.Fatalf("status = %d, want assigned pending proof; body=%s", response.Code, response.Body)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("unmet SQL expectations: %v", err)
		}
	})

	t.Run("student cannot retrieve another student's proof", func(t *testing.T) {
		db, mock := authTestDB(t)
		mock.ExpectQuery(regexp.QuoteMeta(verificationSelectForTest + " WHERE v.id = ? AND e.status = 1")).
			WithArgs(uint64(8)).
			WillReturnRows(verificationRows(8, 17, 9, "pending", nil, nil, nil))
		response := performJSONRequest(
			authTestRouter(t, db), http.MethodGet, "/api/verifications/8", "",
			issueRoleToken(t, db, models.RoleStudent),
		)
		if response.Code != http.StatusForbidden {
			t.Fatalf("status = %d, want 403; body=%s", response.Code, response.Body)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("unmet SQL expectations: %v", err)
		}
	})

	t.Run("unassigned mentor cannot approve", func(t *testing.T) {
		db, mock := authTestDB(t)
		mock.ExpectBegin()
		mock.ExpectQuery(regexp.QuoteMeta(`
SELECT v.enrollment_id, v.student_id, v.submission_status, e.enrollment_status, e.status
FROM certification_verifications v
JOIN certification_enrollments e ON e.id = v.enrollment_id
WHERE v.id = ?
FOR UPDATE`)).
			WithArgs(uint64(8)).
			WillReturnRows(sqlmock.NewRows([]string{"enrollment_id", "student_id", "submission_status", "enrollment_status", "status"}).
				AddRow(17, 9, "pending", "submitted", 1))
		mock.ExpectQuery(regexp.QuoteMeta(`
SELECT id FROM mentor_student_mapping
WHERE mentor_id = ? AND student_id = ? AND status = 1
FOR UPDATE`)).
			WithArgs(uint64(2), uint64(9)).
			WillReturnRows(sqlmock.NewRows([]string{"id"}))
		mock.ExpectRollback()
		response := performJSONRequest(
			authTestRouter(t, db), http.MethodPost, "/api/verifications/8/approve", "",
			issueRoleToken(t, db, models.RoleMentor),
		)
		if response.Code != http.StatusForbidden {
			t.Fatalf("status = %d, want 403; body=%s", response.Code, response.Body)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("unmet SQL expectations: %v", err)
		}
	})

	t.Run("assigned mentor approves and a conflicting repeat is rejected", func(t *testing.T) {
		db, mock := authTestDB(t)
		mock.ExpectBegin()
		mock.ExpectQuery(regexp.QuoteMeta(`
SELECT v.enrollment_id, v.student_id, v.submission_status, e.enrollment_status, e.status
FROM certification_verifications v
JOIN certification_enrollments e ON e.id = v.enrollment_id
WHERE v.id = ?
FOR UPDATE`)).
			WithArgs(uint64(8)).
			WillReturnRows(sqlmock.NewRows([]string{"enrollment_id", "student_id", "submission_status", "enrollment_status", "status"}).
				AddRow(17, 9, "pending", "submitted", 1))
		mock.ExpectQuery(regexp.QuoteMeta(`
SELECT id FROM mentor_student_mapping
WHERE mentor_id = ? AND student_id = ? AND status = 1
FOR UPDATE`)).
			WithArgs(uint64(2), uint64(9)).
			WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(3))
		mock.ExpectExec(regexp.QuoteMeta(`
UPDATE certification_verifications
SET submission_status = ?, reviewer_id = ?, decided_at = CURRENT_TIMESTAMP,
    rejection_reason = ?
WHERE id = ? AND submission_status = 'pending'`)).
			WithArgs("approved", uint64(2), nil, uint64(8)).
			WillReturnResult(sqlmock.NewResult(0, 1))
		mock.ExpectExec(regexp.QuoteMeta(`
UPDATE certification_enrollments
SET enrollment_status = ?, verified_by = ?, verified_at = CURRENT_TIMESTAMP,
    updated_at = CURRENT_TIMESTAMP
WHERE id = ? AND enrollment_status = 'submitted' AND status = 1`)).
			WithArgs("verified", uint64(2), uint64(17)).
			WillReturnResult(sqlmock.NewResult(0, 1))
		mock.ExpectCommit()
		decisionTime := time.Now()
		mock.ExpectQuery(regexp.QuoteMeta(verificationSelectForTest + " WHERE v.id = ? AND e.status = 1")).
			WithArgs(uint64(8)).
			WillReturnRows(verificationRows(8, 17, 9, "approved", 2, decisionTime, nil))
		response := performJSONRequest(
			authTestRouter(t, db), http.MethodPost, "/api/verifications/8/approve", "",
			issueRoleToken(t, db, models.RoleMentor),
		)
		if response.Code != http.StatusOK ||
			!strings.Contains(response.Body.String(), `"status":"approved"`) ||
			!strings.Contains(response.Body.String(), `"reviewer_id":2`) {
			t.Fatalf("status = %d, want audited approval; body=%s", response.Code, response.Body)
		}

		mock.ExpectBegin()
		mock.ExpectQuery(regexp.QuoteMeta(`
SELECT v.enrollment_id, v.student_id, v.submission_status, e.enrollment_status, e.status
FROM certification_verifications v
JOIN certification_enrollments e ON e.id = v.enrollment_id
WHERE v.id = ?
FOR UPDATE`)).
			WithArgs(uint64(8)).
			WillReturnRows(sqlmock.NewRows([]string{"enrollment_id", "student_id", "submission_status", "enrollment_status", "status"}).
				AddRow(17, 9, "approved", "verified", 1))
		mock.ExpectRollback()
		repeated := performJSONRequest(
			authTestRouter(t, db), http.MethodPost, "/api/verifications/8/reject", `{"reason":"changed"}`,
			issueRoleToken(t, db, models.RoleAdmin),
		)
		if repeated.Code != http.StatusConflict {
			t.Fatalf("repeated decision status = %d, want 409; body=%s", repeated.Code, repeated.Body)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("unmet SQL expectations: %v", err)
		}
	})

	t.Run("rejection stores reviewer timestamp and mandatory reason", func(t *testing.T) {
		db, mock := authTestDB(t)
		mock.ExpectBegin()
		mock.ExpectQuery(regexp.QuoteMeta(`
SELECT v.enrollment_id, v.student_id, v.submission_status, e.enrollment_status, e.status
FROM certification_verifications v
JOIN certification_enrollments e ON e.id = v.enrollment_id
WHERE v.id = ?
FOR UPDATE`)).
			WithArgs(uint64(8)).
			WillReturnRows(sqlmock.NewRows([]string{"enrollment_id", "student_id", "submission_status", "enrollment_status", "status"}).
				AddRow(17, 9, "pending", "submitted", 1))
		mock.ExpectQuery(regexp.QuoteMeta(`
SELECT id FROM mentor_student_mapping
WHERE mentor_id = ? AND student_id = ? AND status = 1
FOR UPDATE`)).
			WithArgs(uint64(2), uint64(9)).
			WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(3))
		mock.ExpectExec(regexp.QuoteMeta(`
UPDATE certification_verifications
SET submission_status = ?, reviewer_id = ?, decided_at = CURRENT_TIMESTAMP,
    rejection_reason = ?
WHERE id = ? AND submission_status = 'pending'`)).
			WithArgs("rejected", uint64(2), "Proof is incomplete", uint64(8)).
			WillReturnResult(sqlmock.NewResult(0, 1))
		mock.ExpectExec(regexp.QuoteMeta(`
UPDATE certification_enrollments
SET enrollment_status = ?, verified_by = NULL, verified_at = NULL,
    updated_at = CURRENT_TIMESTAMP
WHERE id = ? AND enrollment_status = 'submitted' AND status = 1`)).
			WithArgs("rejected", uint64(17)).
			WillReturnResult(sqlmock.NewResult(0, 1))
		mock.ExpectCommit()
		decisionTime := time.Now()
		mock.ExpectQuery(regexp.QuoteMeta(verificationSelectForTest + " WHERE v.id = ? AND e.status = 1")).
			WithArgs(uint64(8)).
			WillReturnRows(verificationRows(8, 17, 9, "rejected", 2, decisionTime, "Proof is incomplete"))

		response := performJSONRequest(
			authTestRouter(t, db), http.MethodPost, "/api/verifications/8/reject",
			`{"reason":"Proof is incomplete"}`, issueRoleToken(t, db, models.RoleMentor),
		)
		if response.Code != http.StatusOK ||
			!strings.Contains(response.Body.String(), `"rejection_reason":"Proof is incomplete"`) ||
			!strings.Contains(response.Body.String(), `"reviewer_id":2`) {
			t.Fatalf("status = %d, want audited rejection; body=%s", response.Code, response.Body)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("unmet SQL expectations: %v", err)
		}
	})

	t.Run("rejection reason is mandatory", func(t *testing.T) {
		db, mock := authTestDB(t)
		response := performJSONRequest(
			authTestRouter(t, db), http.MethodPost, "/api/verifications/8/reject", `{"reason":" "}`,
			issueRoleToken(t, db, models.RoleAdmin),
		)
		if response.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want 400; body=%s", response.Code, response.Body)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("unexpected database operation: %v", err)
		}
	})
}

const verificationSelectForTest = `
SELECT v.id, v.enrollment_id, v.student_id, u.name, v.proof_url, v.proof_reference,
       v.submission_status, v.reviewer_id, v.submitted_at, v.decided_at, v.rejection_reason
FROM certification_verifications v
JOIN certification_enrollments e ON e.id = v.enrollment_id
JOIN users u ON u.id = v.student_id`

func verificationRows(id, enrollmentID, studentID uint64, status string, reviewer any, decidedAt any, reason any) *sqlmock.Rows {
	return sqlmock.NewRows([]string{
		"id", "enrollment_id", "student_id", "name", "proof_url", "proof_reference",
		"submission_status", "reviewer_id", "submitted_at", "decided_at", "rejection_reason",
	}).AddRow(id, enrollmentID, studentID, "Student", "https://cert.example/proof", nil, status, reviewer, time.Now(), decidedAt, reason)
}
