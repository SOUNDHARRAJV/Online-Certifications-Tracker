package handlers_test

import (
	"database/sql"
	"net/http"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	mysql "github.com/go-sql-driver/mysql"

	"online-certifications-tracker/backend/internal/models"
)

func TestCertsAliasesCatalogueAndInvalidIDs(t *testing.T) {
	t.Run("GET /api/certs filters active and enrollment_open for students", func(t *testing.T) {
		db, mock := authTestDB(t)
		where := "status = ? AND enrollment_open = ?"
		mock.ExpectQuery(regexp.QuoteMeta("SELECT COUNT(*) FROM certifications WHERE "+where)).
			WithArgs(uint8(1), uint8(1)).
			WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
		mock.ExpectQuery(regexp.QuoteMeta(certificationSelectForTest+" WHERE "+where+" ORDER BY created_at DESC LIMIT ? OFFSET ?")).
			WithArgs(uint8(1), uint8(1), 20, int64(0)).
			WillReturnRows(certificationRows(1))

		res := performJSONRequest(
			authTestRouter(t, db), http.MethodGet, "/api/certs", "",
			issueRoleToken(t, db, models.RoleStudent),
		)
		if res.Code != http.StatusOK || !strings.Contains(res.Body.String(), `"Go Fundamentals"`) {
			t.Fatalf("status = %d, body = %s", res.Code, res.Body)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("unmet SQL expectations: %v", err)
		}
	})

	t.Run("GET /api/certs returns all active and inactive certifications for admin", func(t *testing.T) {
		db, mock := authTestDB(t)
		mock.ExpectQuery(regexp.QuoteMeta("SELECT COUNT(*) FROM certifications")).
			WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
		mock.ExpectQuery(regexp.QuoteMeta(certificationSelectForTest+" ORDER BY created_at DESC LIMIT ? OFFSET ?")).
			WithArgs(20, int64(0)).
			WillReturnRows(certificationRows(0))

		res := performJSONRequest(
			authTestRouter(t, db), http.MethodGet, "/api/certs", "",
			issueRoleToken(t, db, models.RoleAdmin),
		)
		if res.Code != http.StatusOK || !strings.Contains(res.Body.String(), `"status":0`) {
			t.Fatalf("status = %d, body = %s", res.Code, res.Body)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("unmet SQL expectations: %v", err)
		}
	})

	t.Run("POST PUT DELETE /api/certs enforce admin role and validate IDs", func(t *testing.T) {
		db, mock := authTestDB(t)
		router := authTestRouter(t, db)

		for _, tc := range []struct {
			method string
			path   string
			body   string
		}{
			{http.MethodPost, "/api/certs", `{}`},
			{http.MethodPut, "/api/certs/42", `{"title":"X"}`},
			{http.MethodDelete, "/api/certs/42", ""},
		} {
			res := performJSONRequest(router, tc.method, tc.path, tc.body, issueRoleToken(t, db, models.RoleStudent))
			if res.Code != http.StatusForbidden {
				t.Fatalf("%s %s student status = %d, want 403", tc.method, tc.path, res.Code)
			}
		}

		for _, badPath := range []string{"/api/certs/0", "/api/certs/abc"} {
			res := performJSONRequest(router, http.MethodPut, badPath, `{"title":"X"}`, issueRoleToken(t, db, models.RoleAdmin))
			if res.Code != http.StatusBadRequest {
				t.Fatalf("PUT %s status = %d, want 400", badPath, res.Code)
			}
			delRes := performJSONRequest(router, http.MethodDelete, badPath, "", issueRoleToken(t, db, models.RoleAdmin))
			if delRes.Code != http.StatusBadRequest {
				t.Fatalf("DELETE %s status = %d, want 400", badPath, delRes.Code)
			}
		}

		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("unmet SQL expectations: %v", err)
		}
	})
}

func TestCertsEnrollStudentAndAdminAssignment(t *testing.T) {
	t.Run("student self-enroll ignores body user_id", func(t *testing.T) {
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

		res := performJSONRequest(
			authTestRouter(t, db), http.MethodPost, "/api/certs/42/enroll",
			`{"user_id":999}`, issueRoleToken(t, db, models.RoleStudent),
		)
		if res.Code != http.StatusCreated || !strings.Contains(res.Body.String(), `"student_id":2`) {
			t.Fatalf("status = %d, body = %s", res.Code, res.Body)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("unmet SQL expectations: %v", err)
		}
	})

	t.Run("admin assigns closed active certification to active student", func(t *testing.T) {
		db, mock := authTestDB(t)
		mock.ExpectBegin()
		mock.ExpectQuery(regexp.QuoteMeta(`
SELECT role, status FROM users WHERE id = ? FOR UPDATE`)).
			WithArgs(uint64(5)).
			WillReturnRows(sqlmock.NewRows([]string{"role", "status"}).AddRow("student", 1))
		mock.ExpectQuery(regexp.QuoteMeta(`
SELECT id FROM certifications
WHERE id = ? AND status = 1
FOR UPDATE`)).
			WithArgs(uint64(8)).
			WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(8))
		mock.ExpectExec(regexp.QuoteMeta(`
INSERT INTO certification_enrollments (certification_id, user_id, enrollment_status)
VALUES (?, ?, 'enrolled')`)).
			WithArgs(uint64(8), uint64(5)).
			WillReturnResult(sqlmock.NewResult(21, 1))
		mock.ExpectCommit()
		expectEnrollmentByID(mock, 21, enrollmentRows(21, 5, 8, "enrolled", 1, 0, nil))

		res := performJSONRequest(
			authTestRouter(t, db), http.MethodPost, "/api/certs/8/enroll",
			`{"user_id":5}`, issueRoleToken(t, db, models.RoleAdmin),
		)
		if res.Code != http.StatusCreated || !strings.Contains(res.Body.String(), `"student_id":5`) {
			t.Fatalf("status = %d, body = %s", res.Code, res.Body)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("unmet SQL expectations: %v", err)
		}
	})

	t.Run("admin assignment rejects non-student, missing user, soft-deleted cert, and duplicate", func(t *testing.T) {
		db, mock := authTestDB(t)
		router := authTestRouter(t, db)

		t1 := issueRoleToken(t, db, models.RoleAdmin)
		mock.ExpectBegin()
		mock.ExpectQuery(regexp.QuoteMeta(`SELECT role, status FROM users WHERE id = ? FOR UPDATE`)).
			WithArgs(uint64(3)).
			WillReturnRows(sqlmock.NewRows([]string{"role", "status"}).AddRow("mentor", 1))
		mock.ExpectRollback()
		res := performJSONRequest(router, http.MethodPost, "/api/certs/8/enroll", `{"user_id":3}`, t1)
		if res.Code != http.StatusBadRequest {
			t.Fatalf("mentor target status = %d, want 400; body=%s", res.Code, res.Body)
		}

		t2 := issueRoleToken(t, db, models.RoleAdmin)
		mock.ExpectBegin()
		mock.ExpectQuery(regexp.QuoteMeta(`SELECT role, status FROM users WHERE id = ? FOR UPDATE`)).
			WithArgs(uint64(999)).
			WillReturnError(sql.ErrNoRows)
		mock.ExpectRollback()
		res = performJSONRequest(router, http.MethodPost, "/api/certs/8/enroll", `{"user_id":999}`, t2)
		if res.Code != http.StatusNotFound {
			t.Fatalf("missing user status = %d, want 404; body=%s", res.Code, res.Body)
		}

		t3 := issueRoleToken(t, db, models.RoleAdmin)
		mock.ExpectBegin()
		mock.ExpectQuery(regexp.QuoteMeta(`SELECT role, status FROM users WHERE id = ? FOR UPDATE`)).
			WithArgs(uint64(5)).
			WillReturnRows(sqlmock.NewRows([]string{"role", "status"}).AddRow("student", 1))
		mock.ExpectQuery(regexp.QuoteMeta(`SELECT id FROM certifications WHERE id = ? AND status = 1 FOR UPDATE`)).
			WithArgs(uint64(9)).
			WillReturnError(sql.ErrNoRows)
		mock.ExpectRollback()
		res = performJSONRequest(router, http.MethodPost, "/api/certs/9/enroll", `{"user_id":5}`, t3)
		if res.Code != http.StatusNotFound {
			t.Fatalf("inactive cert status = %d, want 404; body=%s", res.Code, res.Body)
		}

		t4 := issueRoleToken(t, db, models.RoleAdmin)
		mock.ExpectBegin()
		mock.ExpectQuery(regexp.QuoteMeta(`SELECT role, status FROM users WHERE id = ? FOR UPDATE`)).
			WithArgs(uint64(5)).
			WillReturnRows(sqlmock.NewRows([]string{"role", "status"}).AddRow("student", 1))
		mock.ExpectQuery(regexp.QuoteMeta(`SELECT id FROM certifications WHERE id = ? AND status = 1 FOR UPDATE`)).
			WithArgs(uint64(8)).
			WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(8))
		mock.ExpectExec(regexp.QuoteMeta(`INSERT INTO certification_enrollments (certification_id, user_id, enrollment_status) VALUES (?, ?, 'enrolled')`)).
			WithArgs(uint64(8), uint64(5)).
			WillReturnError(&mysql.MySQLError{Number: 1062})
		mock.ExpectRollback()
		res = performJSONRequest(router, http.MethodPost, "/api/certs/8/enroll", `{"user_id":5}`, t4)
		if res.Code != http.StatusConflict {
			t.Fatalf("duplicate status = %d, want 409; body=%s", res.Code, res.Body)
		}

		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("unmet SQL expectations: %v", err)
		}
	})
}

func TestCertsEnrollmentRoutesProgressOverrideSubmitAndVerify(t *testing.T) {
	t.Run("first student progress update of 0% returns 400", func(t *testing.T) {
		db, mock := authTestDB(t)
		expectEnrollmentByID(mock, 17, enrollmentRows(17, 2, 42, "enrolled", 1, 0, nil))
		mock.ExpectBegin()
		mock.ExpectQuery(regexp.QuoteMeta(`
SELECT progress_percent, enrollment_status, status
FROM certification_enrollments
WHERE id = ? AND user_id = ?
FOR UPDATE`)).WithArgs(uint64(17), uint64(2)).
			WillReturnRows(sqlmock.NewRows([]string{"progress_percent", "enrollment_status", "status"}).
				AddRow(0, "enrolled", 1))
		mock.ExpectRollback()

		res := performJSONRequest(
			authTestRouter(t, db), http.MethodPut, "/api/certs/enrollments/17/progress",
			`{"progress_percent":0,"current_module":"Intro"}`, issueRoleToken(t, db, models.RoleStudent),
		)
		if res.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want 400; body=%s", res.Code, res.Body)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("unmet SQL expectations: %v", err)
		}
	})

	t.Run("student double submit returns 409 and IDOR update returns 403", func(t *testing.T) {
		db, mock := authTestDB(t)
		router := authTestRouter(t, db)

		t1 := issueRoleToken(t, db, models.RoleStudent)
		expectEnrollmentByID(mock, 18, enrollmentRows(18, 99, 42, "in_progress", 1, 50, nil))
		idor := performJSONRequest(router, http.MethodPut, "/api/certs/enrollments/18/progress", `{"progress_percent":80}`, t1)
		if idor.Code != http.StatusForbidden {
			t.Fatalf("IDOR update status = %d, want 403; body=%s", idor.Code, idor.Body)
		}

		t2 := issueRoleToken(t, db, models.RoleStudent)
		expectEnrollmentByID(mock, 17, enrollmentRows(17, 2, 42, "submitted", 1, 100, "https://cert.example/p"))
		mock.ExpectBegin()
		mock.ExpectQuery(regexp.QuoteMeta(`
SELECT progress_percent, enrollment_status, status
FROM certification_enrollments
WHERE id = ? AND user_id = ?
FOR UPDATE`)).WithArgs(uint64(17), uint64(2)).
			WillReturnRows(sqlmock.NewRows([]string{"progress_percent", "enrollment_status", "status"}).
				AddRow(100, "submitted", 1))
		mock.ExpectRollback()
		dbl := performJSONRequest(router, http.MethodPost, "/api/certs/enrollments/17/submit", `{"proof_url":"https://cert.example/p2"}`, t2)
		if dbl.Code != http.StatusConflict {
			t.Fatalf("double submit status = %d, want 409; body=%s", dbl.Code, dbl.Body)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("unmet SQL expectations: %v", err)
		}
	})

	t.Run("admin override decreases progress with mandatory reason and rejects mentor", func(t *testing.T) {
		db, mock := authTestDB(t)
		router := authTestRouter(t, db)

		mentorRes := performJSONRequest(
			router, http.MethodPut, "/api/admin/enrollments/17/progress",
			`{"progress_percent":40,"reason":"Adjustment"}`, issueRoleToken(t, db, models.RoleMentor),
		)
		if mentorRes.Code != http.StatusForbidden {
			t.Fatalf("mentor override status = %d, want 403", mentorRes.Code)
		}

		badRes := performJSONRequest(
			router, http.MethodPut, "/api/admin/enrollments/17/progress",
			`{"progress_percent":40,"reason":" "}`, issueRoleToken(t, db, models.RoleAdmin),
		)
		if badRes.Code != http.StatusBadRequest {
			t.Fatalf("missing reason status = %d, want 400", badRes.Code)
		}

		adminToken := issueRoleToken(t, db, models.RoleAdmin)
		mock.ExpectBegin()
		mock.ExpectQuery(regexp.QuoteMeta(`
SELECT progress_percent, current_module, enrollment_status, status
FROM certification_enrollments
WHERE id = ?
FOR UPDATE`)).WithArgs(uint64(17)).
			WillReturnRows(sqlmock.NewRows([]string{"progress_percent", "current_module", "enrollment_status", "status"}).
				AddRow(80, "Module 4", "in_progress", 1))
		mock.ExpectExec(regexp.QuoteMeta(`
UPDATE certification_enrollments
SET progress_percent = ?, current_module = ?, completed_modules = ?,
    enrollment_status = ?, updated_at = CURRENT_TIMESTAMP
WHERE id = ? AND status = 1`)).
			WithArgs(uint8(40), "Module 2", sqlmock.AnyArg(), "in_progress", uint64(17)).
			WillReturnResult(sqlmock.NewResult(0, 1))
		mock.ExpectExec(regexp.QuoteMeta(`
INSERT INTO certification_progress_logs
  (enrollment_id, previous_progress, progress_percent, current_module, completed_modules, note, created_by)
VALUES (?, ?, ?, ?, ?, ?, ?)`)).
			WithArgs(uint64(17), uint8(80), uint8(40), "Module 2", sqlmock.AnyArg(), "[Admin Override: 80% -> 40%] Corrected module entry", uint64(2)).
			WillReturnResult(sqlmock.NewResult(90, 1))
		mock.ExpectQuery(regexp.QuoteMeta(`
SELECT id, enrollment_id, previous_progress, progress_percent, current_module, completed_modules,
       note, created_by, created_at
FROM certification_progress_logs WHERE id = ?`)).WithArgs(int64(90)).
			WillReturnRows(sqlmock.NewRows([]string{
				"id", "enrollment_id", "previous_progress", "progress_percent", "current_module", "completed_modules", "note", "created_by", "created_at",
			}).AddRow(90, 17, 80, 40, "Module 2", `[]`, "[Admin Override: 80% -> 40%] Corrected module entry", 2, time.Now()))
		mock.ExpectCommit()

		okRes := performJSONRequest(
			router, http.MethodPut, "/api/admin/enrollments/17/progress",
			`{"progress_percent":40,"current_module":"Module 2","reason":"Corrected module entry"}`, adminToken,
		)
		if okRes.Code != http.StatusOK || !strings.Contains(okRes.Body.String(), `"previous_progress":80`) {
			t.Fatalf("admin override status = %d, body = %s", okRes.Code, okRes.Body)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("unmet SQL expectations: %v", err)
		}
	})

	t.Run("POST /api/certs/enrollments/:id/verify handles verify, reject, 400, 403, and 409", func(t *testing.T) {
		db, mock := authTestDB(t)
		router := authTestRouter(t, db)

		badReject := performJSONRequest(router, http.MethodPost, "/api/certs/enrollments/17/verify", `{"action":"reject","remark":"  "}`, issueRoleToken(t, db, models.RoleMentor))
		if badReject.Code != http.StatusBadRequest {
			t.Fatalf("empty remark status = %d, want 400", badReject.Code)
		}

		m1 := issueRoleToken(t, db, models.RoleMentor)
		mock.ExpectBegin()
		mock.ExpectQuery(regexp.QuoteMeta(`
SELECT user_id, enrollment_status, status
FROM certification_enrollments
WHERE id = ?
FOR UPDATE`)).WithArgs(uint64(17)).
			WillReturnRows(sqlmock.NewRows([]string{"user_id", "enrollment_status", "status"}).AddRow(9, "submitted", 1))
		mock.ExpectQuery(regexp.QuoteMeta(`
SELECT id FROM mentor_student_mapping
WHERE mentor_id = ? AND student_id = ? AND status = 1
FOR UPDATE`)).WithArgs(uint64(2), uint64(9)).
			WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(3))
		mock.ExpectQuery(regexp.QuoteMeta(`
SELECT id FROM certification_verifications
WHERE enrollment_id = ? AND submission_status = 'pending'
ORDER BY id DESC LIMIT 1
FOR UPDATE`)).WithArgs(uint64(17)).
			WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(8))
		mock.ExpectExec(regexp.QuoteMeta(`
UPDATE certification_verifications
SET submission_status = ?, reviewer_id = ?, decided_at = CURRENT_TIMESTAMP,
    rejection_reason = ?
WHERE id = ? AND submission_status = 'pending'`)).WithArgs("approved", uint64(2), nil, uint64(8)).
			WillReturnResult(sqlmock.NewResult(0, 1))
		mock.ExpectExec(regexp.QuoteMeta(`
UPDATE certification_enrollments
SET enrollment_status = ?, verified_by = ?, verified_at = CURRENT_TIMESTAMP,
    updated_at = CURRENT_TIMESTAMP
WHERE id = ? AND enrollment_status = 'submitted' AND status = 1`)).WithArgs("verified", uint64(2), uint64(17)).
			WillReturnResult(sqlmock.NewResult(0, 1))
		mock.ExpectCommit()
		mock.ExpectQuery(regexp.QuoteMeta(verificationSelectForTest + " WHERE v.id = ? AND e.status = 1")).
			WithArgs(uint64(8)).
			WillReturnRows(verificationRows(8, 17, 9, "approved", 2, time.Now(), nil))

		okVerify := performJSONRequest(router, http.MethodPost, "/api/certs/enrollments/17/verify", `{"action":"verify","remark":""}`, m1)
		if okVerify.Code != http.StatusOK || !strings.Contains(okVerify.Body.String(), `"status":"approved"`) {
			t.Fatalf("verify status = %d, body = %s", okVerify.Code, okVerify.Body)
		}

		m2 := issueRoleToken(t, db, models.RoleMentor)
		mock.ExpectBegin()
		mock.ExpectQuery(regexp.QuoteMeta(`
SELECT user_id, enrollment_status, status
FROM certification_enrollments
WHERE id = ?
FOR UPDATE`)).WithArgs(uint64(17)).
			WillReturnRows(sqlmock.NewRows([]string{"user_id", "enrollment_status", "status"}).AddRow(9, "verified", 1))
		mock.ExpectQuery(regexp.QuoteMeta(`
SELECT id FROM mentor_student_mapping
WHERE mentor_id = ? AND student_id = ? AND status = 1
FOR UPDATE`)).WithArgs(uint64(2), uint64(9)).
			WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(3))
		mock.ExpectRollback()

		conflict := performJSONRequest(router, http.MethodPost, "/api/certs/enrollments/17/verify", `{"action":"reject","remark":"Changed"}`, m2)
		if conflict.Code != http.StatusConflict {
			t.Fatalf("repeat verify status = %d, want 409; body=%s", conflict.Code, conflict.Body)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("unmet SQL expectations: %v", err)
		}
	})

	t.Run("GET /api/certs/enrollments/mine pending :id and :id/logs enforce RBAC and invalid IDs", func(t *testing.T) {
		db, mock := authTestDB(t)
		router := authTestRouter(t, db)

		if res := performJSONRequest(router, http.MethodGet, "/api/certs/enrollments/0", "", issueRoleToken(t, db, models.RoleStudent)); res.Code != http.StatusBadRequest {
			t.Fatalf("zero id status = %d, want 400", res.Code)
		}
		if res := performJSONRequest(router, http.MethodGet, "/api/certs/enrollments/abc/logs", "", issueRoleToken(t, db, models.RoleStudent)); res.Code != http.StatusBadRequest {
			t.Fatalf("non-numeric id logs status = %d, want 400", res.Code)
		}
		if res := performJSONRequest(router, http.MethodGet, "/api/certs/enrollments/pending", "", issueRoleToken(t, db, models.RoleStudent)); res.Code != http.StatusForbidden {
			t.Fatalf("student pending status = %d, want 403", res.Code)
		}
		if res := performJSONRequest(router, http.MethodGet, "/api/certs/enrollments/mine", "", issueRoleToken(t, db, models.RoleMentor)); res.Code != http.StatusForbidden {
			t.Fatalf("mentor mine status = %d, want 403", res.Code)
		}
		sToken := issueRoleToken(t, db, models.RoleStudent)
		mock.ExpectQuery(regexp.QuoteMeta(enrollmentSelectForTest + " WHERE certification_enrollments.id = ? AND certification_enrollments.status = 1")).
			WithArgs(uint64(55)).
			WillReturnError(sql.ErrNoRows)
		if res := performJSONRequest(router, http.MethodGet, "/api/certs/enrollments/55", "", sToken); res.Code != http.StatusNotFound {
			t.Fatalf("soft-deleted enrollment status = %d, want 404", res.Code)
		}

		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("unmet SQL expectations: %v", err)
		}
	})
}
