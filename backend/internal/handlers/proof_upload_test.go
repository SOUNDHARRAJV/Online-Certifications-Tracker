package handlers_test

import (
	"bytes"
	"database/sql"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gin-gonic/gin"

	"online-certifications-tracker/backend/internal/config"
	"online-certifications-tracker/backend/internal/models"
	"online-certifications-tracker/backend/internal/routes"
)

func routerWithTempProofDir(t *testing.T, db *sql.DB, uploadDir string) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)
	router := gin.New()
	if err := routes.Register(router, db, config.Config{
		JWTSecret:      handlerTestSecret,
		ProofUploadDir: uploadDir,
		ProofMaxBytes:  5 * 1024 * 1024,
	}); err != nil {
		t.Fatalf("register routes: %v", err)
	}
	return router
}

func performMultipartProofRequest(
	t *testing.T,
	router http.Handler,
	path string,
	token string,
	fileName string,
	fileBytes []byte,
	fields map[string]string,
) *httptest.ResponseRecorder {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	for k, v := range fields {
		if err := writer.WriteField(k, v); err != nil {
			t.Fatalf("write field: %v", err)
		}
	}
	if fileName != "" {
		part, err := writer.CreateFormFile("file", fileName)
		if err != nil {
			t.Fatalf("create form file: %v", err)
		}
		if _, err := part.Write(fileBytes); err != nil {
			t.Fatalf("write form file: %v", err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("close multipart writer: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, path, &body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func TestIECCPrimaryRoutesAndMultipartProofUpload(t *testing.T) {
	t.Run("POST /api/certifications/:id/enroll, PUT /api/enrollments/:id/progress, GET /api/enrollments/:id/logs", func(t *testing.T) {
		db, mock := authTestDB(t)
		router := routerWithTempProofDir(t, db, t.TempDir())

		// 1. POST /api/certifications/42/enroll
		sToken := issueRoleToken(t, db, models.RoleStudent)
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

		enrollRes := performJSONRequest(router, http.MethodPost, "/api/certifications/42/enroll", `{}`, sToken)
		if enrollRes.Code != http.StatusCreated {
			t.Fatalf("POST /api/certifications/42/enroll = %d, body=%s", enrollRes.Code, enrollRes.Body)
		}

		// 2. PUT /api/enrollments/17/progress
		sToken2 := issueRoleToken(t, db, models.RoleStudent)
		expectEnrollmentByID(mock, 17, enrollmentRows(17, 2, 42, "enrolled", 1, 0, nil))
		mock.ExpectBegin()
		mock.ExpectQuery(regexp.QuoteMeta(`
SELECT progress_percent, enrollment_status, status
FROM certification_enrollments
WHERE id = ? AND user_id = ?
FOR UPDATE`)).WithArgs(uint64(17), uint64(2)).
			WillReturnRows(sqlmock.NewRows([]string{"progress_percent", "enrollment_status", "status"}).AddRow(0, "enrolled", 1))
		mock.ExpectExec(regexp.QuoteMeta(`
UPDATE certification_enrollments
SET progress_percent = ?, current_module = ?, completed_modules = ?,
    enrollment_status = ?, updated_at = CURRENT_TIMESTAMP
WHERE id = ? AND user_id = ? AND status = 1`)).
			WithArgs(uint8(30), "Module 1", sqlmock.AnyArg(), "in_progress", uint64(17), uint64(2)).
			WillReturnResult(sqlmock.NewResult(0, 1))
		mock.ExpectExec(regexp.QuoteMeta(`
INSERT INTO certification_progress_logs
  (enrollment_id, previous_progress, progress_percent, current_module, completed_modules, note, created_by)
VALUES (?, ?, ?, ?, ?, ?, ?)`)).
			WithArgs(uint64(17), uint8(0), uint8(30), "Module 1", sqlmock.AnyArg(), "Good start", uint64(2)).
			WillReturnResult(sqlmock.NewResult(50, 1))
		mock.ExpectQuery(regexp.QuoteMeta(`
SELECT id, enrollment_id, previous_progress, progress_percent, current_module, completed_modules,
       note, created_by, created_at
FROM certification_progress_logs WHERE id = ?`)).WithArgs(int64(50)).
			WillReturnRows(sqlmock.NewRows([]string{
				"id", "enrollment_id", "previous_progress", "progress_percent", "current_module", "completed_modules", "note", "created_by", "created_at",
			}).AddRow(50, 17, 0, 30, "Module 1", `[]`, "Good start", 2, time.Now()))
		mock.ExpectCommit()

		progRes := performJSONRequest(router, http.MethodPut, "/api/enrollments/17/progress", `{"progress_percent":30,"current_module":"Module 1","note":"Good start"}`, sToken2)
		if progRes.Code != http.StatusCreated {
			t.Fatalf("PUT /api/enrollments/17/progress = %d, body=%s", progRes.Code, progRes.Body)
		}

		// 3. GET /api/enrollments/17/logs
		sToken3 := issueRoleToken(t, db, models.RoleStudent)
		expectEnrollmentByID(mock, 17, enrollmentRows(17, 2, 42, "in_progress", 1, 30, nil))
		mock.ExpectQuery(regexp.QuoteMeta(`
SELECT pl.id, pl.enrollment_id, pl.previous_progress, pl.progress_percent, pl.current_module, pl.completed_modules,
       pl.note, pl.created_by, pl.created_at
FROM certification_progress_logs pl
JOIN certification_enrollments e ON e.id = pl.enrollment_id
WHERE pl.enrollment_id = ? AND e.status = 1
ORDER BY pl.created_at ASC, pl.id ASC`)).WithArgs(uint64(17)).
			WillReturnRows(sqlmock.NewRows([]string{
				"id", "enrollment_id", "previous_progress", "progress_percent", "current_module", "completed_modules", "note", "created_by", "created_at",
			}).AddRow(50, 17, 0, 30, "Module 1", `[]`, "Good start", 2, time.Now()))

		logsRes := performJSONRequest(router, http.MethodGet, "/api/enrollments/17/logs", "", sToken3)
		if logsRes.Code != http.StatusOK || !strings.Contains(logsRes.Body.String(), `"Good start"`) {
			t.Fatalf("GET /api/enrollments/17/logs = %d, body=%s", logsRes.Code, logsRes.Body)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("unmet SQL expectations: %v", err)
		}
	})

	t.Run("POST /api/enrollments/:id/submit uploads PDF and GET /api/verifications/:id/proof enforces auth/IDOR", func(t *testing.T) {
		db, mock := authTestDB(t)
		uploadDir := t.TempDir()
		router := routerWithTempProofDir(t, db, uploadDir)

		sToken := issueRoleToken(t, db, models.RoleStudent)
		expectEnrollmentByID(mock, 17, enrollmentRows(17, 2, 42, "in_progress", 1, 100, nil))
		mock.ExpectBegin()
		mock.ExpectQuery(regexp.QuoteMeta(`
SELECT progress_percent, enrollment_status, status
FROM certification_enrollments
WHERE id = ? AND user_id = ?
FOR UPDATE`)).WithArgs(uint64(17), uint64(2)).
			WillReturnRows(sqlmock.NewRows([]string{"progress_percent", "enrollment_status", "status"}).AddRow(100, "in_progress", 1))
		mock.ExpectExec(regexp.QuoteMeta(`
INSERT INTO certification_verifications
  (enrollment_id, student_id, proof_url, proof_reference, proof_file)
VALUES (?, ?, ?, ?, ?)`)).
			WithArgs(uint64(17), uint64(2), nil, "CRED-777", sqlmock.AnyArg()).
			WillReturnResult(sqlmock.NewResult(8, 1))
		mock.ExpectExec(regexp.QuoteMeta(`
UPDATE certification_enrollments
SET enrollment_status = 'submitted', proof_file = ?, updated_at = CURRENT_TIMESTAMP
WHERE id = ? AND user_id = ? AND status = 1`)).
			WithArgs(sqlmock.AnyArg(), uint64(17), uint64(2)).
			WillReturnResult(sqlmock.NewResult(0, 1))
		mock.ExpectQuery(regexp.QuoteMeta(verificationSelectForTest + " WHERE v.id = ?")).
			WithArgs(int64(8)).
			WillReturnRows(sqlmock.NewRows([]string{
				"id", "enrollment_id", "student_id", "name", "proof_url", "proof_reference",
				"proof_file", "submission_status", "reviewer_id", "submitted_at", "decided_at", "rejection_reason",
			}).AddRow(8, 17, 2, "Student", nil, "CRED-777", "proof_enr17_test.pdf", "pending", nil, time.Now(), nil, nil))
		mock.ExpectCommit()

		pdfBytes := []byte("%PDF-1.4\n1 0 obj\n<<>>\nendobj\n")
		submitRes := performMultipartProofRequest(
			t, router, "/api/enrollments/17/submit", sToken,
			"../../evil-name.pdf", pdfBytes,
			map[string]string{"proof_reference": "CRED-777"},
		)
		if submitRes.Code != http.StatusCreated || !strings.Contains(submitRes.Body.String(), `"/api/verifications/8/proof"`) {
			t.Fatalf("submitRes = %d, body=%s", submitRes.Code, submitRes.Body)
		}

		// Verify a file was actually written to uploadDir with safe server-generated name.
		entries, err := os.ReadDir(uploadDir)
		if err != nil || len(entries) != 1 || !strings.HasPrefix(entries[0].Name(), "proof_enr17_") {
			t.Fatalf("unexpected uploaded files in %s: %+v, err=%v", uploadDir, entries, err)
		}
		savedFileName := entries[0].Name()

		// Authorized assigned mentor can download proof file.
		mToken := issueRoleToken(t, db, models.RoleMentor)
		mock.ExpectQuery(regexp.QuoteMeta(verificationSelectForTest + " WHERE v.id = ? AND e.status = 1")).
			WithArgs(uint64(8)).
			WillReturnRows(sqlmock.NewRows([]string{
				"id", "enrollment_id", "student_id", "name", "proof_url", "proof_reference",
				"proof_file", "submission_status", "reviewer_id", "submitted_at", "decided_at", "rejection_reason",
			}).AddRow(8, 17, 9, "Student", nil, "CRED-777", savedFileName, "pending", nil, time.Now(), nil, nil))
		mock.ExpectQuery(regexp.QuoteMeta(`
SELECT EXISTS(
	SELECT 1 FROM mentor_student_mapping
	WHERE mentor_id = ? AND student_id = ? AND status = 1
)`)).WithArgs(uint64(2), uint64(9)).
			WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))

		mentorDownload := performJSONRequest(router, http.MethodGet, "/api/verifications/8/proof", "", mToken)
		if mentorDownload.Code != http.StatusOK ||
			mentorDownload.Header().Get("Content-Type") != "application/pdf" ||
			mentorDownload.Header().Get("X-Content-Type-Options") != "nosniff" {
			t.Fatalf("mentorDownload = %d, headers=%v", mentorDownload.Code, mentorDownload.Header())
		}

		// Other student (ID 2 != StudentID 9) is blocked with 403.
		otherStudent := issueRoleToken(t, db, models.RoleStudent)
		mock.ExpectQuery(regexp.QuoteMeta(verificationSelectForTest + " WHERE v.id = ? AND e.status = 1")).
			WithArgs(uint64(8)).
			WillReturnRows(sqlmock.NewRows([]string{
				"id", "enrollment_id", "student_id", "name", "proof_url", "proof_reference",
				"proof_file", "submission_status", "reviewer_id", "submitted_at", "decided_at", "rejection_reason",
			}).AddRow(8, 17, 9, "Other Student", nil, "CRED-777", savedFileName, "pending", nil, time.Now(), nil, nil))

		idorDownload := performJSONRequest(router, http.MethodGet, "/api/verifications/8/proof", "", otherStudent)
		if idorDownload.Code != http.StatusForbidden {
			t.Fatalf("idorDownload = %d, want 403", idorDownload.Code)
		}

		// Invalid file upload returns 400 and leaves no orphan file.
		badUpload := performMultipartProofRequest(
			t, router, "/api/enrollments/17/submit", issueRoleToken(t, db, models.RoleStudent),
			"malware.pdf", []byte("MZ\x90\x00not-a-pdf"), nil,
		)
		if badUpload.Code != http.StatusBadRequest {
			t.Fatalf("badUpload = %d, want 400; body=%s", badUpload.Code, badUpload.Body)
		}
		entriesAfter, _ := os.ReadDir(uploadDir)
		if len(entriesAfter) != 1 {
			t.Fatalf("bad upload created unexpected file: %+v", entriesAfter)
		}

		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("unmet SQL expectations: %v", err)
		}
	})
}
