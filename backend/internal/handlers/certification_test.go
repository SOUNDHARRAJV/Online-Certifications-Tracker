package handlers_test

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"online-certifications-tracker/backend/internal/models"
	"online-certifications-tracker/backend/internal/repositories"
	"online-certifications-tracker/backend/internal/services"
)

var certificationSelectForTest = `
SELECT id, title, description, provider, category, difficulty, hours, skills,
       url, image_url, enrollment_open, created_by, created_at, updated_at, status
FROM certifications`

func certificationRows(status uint8) *sqlmock.Rows {
	now := time.Now()
	return sqlmock.NewRows([]string{
		"id", "title", "description", "provider", "category", "difficulty", "hours", "skills",
		"url", "image_url", "enrollment_open", "created_by", "created_at", "updated_at", "status",
	}).AddRow(
		42, "Go Fundamentals", "Learn Go.", "Acme", "Programming", "beginner", 12.5,
		`["Go","SQL"]`, "https://example.com/cert", nil, 1, 2, now, now, status,
	)
}

func issueRoleToken(t *testing.T, db *sql.DB, role models.UserRole) string {
	t.Helper()
	expectAuthenticatedUser(t, db, role)
	auth, err := services.NewAuthService(repositories.NewUserRepository(db), handlerTestSecret)
	if err != nil {
		t.Fatalf("create auth service: %v", err)
	}
	token, err := auth.IssueToken(&models.User{ID: 2, Role: role})
	if err != nil {
		t.Fatalf("issue %s token: %v", role, err)
	}
	return token
}

func expectCertificationByID(mock sqlmock.Sqlmock, id uint64, status uint8) {
	mock.ExpectQuery(regexp.QuoteMeta(certificationSelectForTest + " WHERE id = ? LIMIT 1")).
		WithArgs(id).
		WillReturnRows(certificationRows(status))
}

func TestCreateCertificationRequiresAdminAndValidFields(t *testing.T) {
	t.Run("admin creates certification", func(t *testing.T) {
		db, mock := authTestDB(t)
		mock.ExpectExec(regexp.QuoteMeta(`
INSERT INTO certifications (
	title, description, provider, category, difficulty, hours, skills,
	url, image_url, enrollment_open, status, created_by
)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
`)).
			WithArgs(
				"Go Fundamentals", "Learn Go.", "Acme", "Programming", "beginner",
				12.5, `["Go","SQL"]`, "https://example.com/cert", nil, uint8(1), uint8(1), uint64(2),
			).
			WillReturnResult(sqlmock.NewResult(42, 1))
		expectCertificationByID(mock, 42, 1)

		response := performJSONRequest(
			authTestRouter(t, db),
			http.MethodPost,
			"/api/certifications",
			`{"title":" Go Fundamentals ","description":" Learn Go. ","provider":"Acme","category":"Programming","difficulty":"BEGINNER","duration":12.5,"skills":[" Go ","SQL"],"url":"https://example.com/cert"}`,
			issueRoleToken(t, db, models.RoleAdmin),
		)
		if response.Code != http.StatusCreated {
			t.Fatalf("status = %d, want 201; body=%s", response.Code, response.Body)
		}
		if !strings.Contains(response.Body.String(), `"created_by":2`) ||
			strings.Contains(response.Body.String(), "password") {
			t.Fatalf("unexpected certification response: %s", response.Body)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("unmet SQL expectations: %v", err)
		}
	})

	t.Run("invalid required fields", func(t *testing.T) {
		tests := []struct {
			name string
			body string
		}{
			{name: "missing category", body: `{"title":"Go","description":"Learn","provider":"Acme","difficulty":"beginner","duration":2,"skills":["Go"]}`},
			{name: "invalid duration", body: `{"title":"Go","description":"Learn","provider":"Acme","category":"Programming","difficulty":"beginner","duration":0,"skills":["Go"]}`},
			{name: "invalid difficulty", body: `{"title":"Go","description":"Learn","provider":"Acme","category":"Programming","difficulty":"expert","duration":2,"skills":["Go"]}`},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				db, mock := authTestDB(t)
				response := performJSONRequest(
					authTestRouter(t, db),
					http.MethodPost,
					"/api/certifications",
					tt.body,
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
	})
}

func TestCertificationAdminOperationsRejectStudentMentorAndAnonymous(t *testing.T) {
	tests := []struct {
		name   string
		method string
		path   string
		body   string
	}{
		{name: "create", method: http.MethodPost, path: "/api/certifications", body: `{}`},
		{name: "update", method: http.MethodPut, path: "/api/certifications/42", body: `{"title":"New title"}`},
		{name: "status", method: http.MethodPatch, path: "/api/certifications/42/status", body: `{"status":0}`},
		{name: "delete", method: http.MethodDelete, path: "/api/certifications/42"},
	}
	for _, tt := range tests {
		for _, role := range []models.UserRole{models.RoleStudent, models.RoleMentor} {
			t.Run(string(role)+" "+tt.name, func(t *testing.T) {
				db, mock := authTestDB(t)
				response := performJSONRequest(
					authTestRouter(t, db), tt.method, tt.path, tt.body, issueRoleToken(t, db, role),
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

	db, mock := authTestDB(t)
	anonymous := performJSONRequest(authTestRouter(t, db), http.MethodPost, "/api/certifications", `{}`, "")
	if anonymous.Code != http.StatusUnauthorized {
		t.Fatalf("anonymous status = %d, want 401", anonymous.Code)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unexpected database operation: %v", err)
	}
}

func TestListCertificationsFiltersAndPaginates(t *testing.T) {
	db, mock := authTestDB(t)
	where := "status = ? AND enrollment_open = ? AND title LIKE ? AND category = ? AND provider = ? AND difficulty = ?"
	mock.ExpectQuery(regexp.QuoteMeta("SELECT COUNT(*) FROM certifications WHERE "+where)).
		WithArgs(uint8(1), uint8(1), "%cloud%", "Cloud", "Acme", "intermediate").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(3))
	listQuery := certificationSelectForTest + " WHERE " + where + " ORDER BY title ASC LIMIT ? OFFSET ?"
	mock.ExpectQuery(regexp.QuoteMeta(listQuery)).
		WithArgs(uint8(1), uint8(1), "%cloud%", "Cloud", "Acme", "intermediate", 2, int64(2)).
		WillReturnRows(certificationRows(1))

	response := performJSONRequest(
		authTestRouter(t, db),
		http.MethodGet,
		"/api/certifications?search=cloud&category=Cloud&provider=Acme&difficulty=intermediate&page=2&page_size=2&sort=name&order=asc",
		"",
		"",
	)
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body=%s", response.Code, response.Body)
	}
	var result struct {
		Certifications []models.Certification `json:"certifications"`
		Pagination     struct {
			Page      int64 `json:"page"`
			PageSize  int   `json:"page_size"`
			Total     int64 `json:"total"`
			TotalPage int64 `json:"total_pages"`
		} `json:"pagination"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(result.Certifications) != 1 || result.Pagination.Page != 2 ||
		result.Pagination.PageSize != 2 || result.Pagination.Total != 3 || result.Pagination.TotalPage != 2 {
		t.Fatalf("unexpected listing response: %+v", result)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet SQL expectations: %v", err)
	}
}

func TestInactiveCertificationsAreAdminOnly(t *testing.T) {
	db, mock := authTestDB(t)
	anonymous := performJSONRequest(
		authTestRouter(t, db), http.MethodGet, "/api/certifications?status=inactive", "", "",
	)
	if anonymous.Code != http.StatusForbidden {
		t.Fatalf("anonymous inactive filter status = %d, want 403", anonymous.Code)
	}
	adminToken := issueRoleToken(t, db, models.RoleAdmin)
	mock.ExpectQuery(regexp.QuoteMeta("SELECT COUNT(*) FROM certifications WHERE status = ?")).
		WithArgs(uint8(0)).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
	mock.ExpectQuery(regexp.QuoteMeta(certificationSelectForTest+" WHERE status = ? ORDER BY created_at DESC LIMIT ? OFFSET ?")).
		WithArgs(uint8(0), 20, int64(0)).
		WillReturnRows(certificationRows(0))
	response := performJSONRequest(
		authTestRouter(t, db), http.MethodGet, "/api/certifications?status=inactive", "", adminToken,
	)
	if response.Code != http.StatusOK {
		t.Fatalf("admin inactive listing status = %d, want 200; body=%s", response.Code, response.Body)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet SQL expectations: %v", err)
	}
}

func TestGetCertificationNotFoundAndHidesInactive(t *testing.T) {
	t.Run("missing", func(t *testing.T) {
		db, mock := authTestDB(t)
		mock.ExpectQuery(regexp.QuoteMeta(certificationSelectForTest + " WHERE id = ? LIMIT 1")).
			WithArgs(uint64(999)).
			WillReturnError(sql.ErrNoRows)
		response := performJSONRequest(authTestRouter(t, db), http.MethodGet, "/api/certifications/999", "", "")
		if response.Code != http.StatusNotFound {
			t.Fatalf("status = %d, want 404; body=%s", response.Code, response.Body)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("unmet SQL expectations: %v", err)
		}
	})

	t.Run("inactive hidden from public", func(t *testing.T) {
		db, mock := authTestDB(t)
		expectCertificationByID(mock, 42, 0)
		response := performJSONRequest(authTestRouter(t, db), http.MethodGet, "/api/certifications/42", "", "")
		if response.Code != http.StatusNotFound {
			t.Fatalf("status = %d, want 404; body=%s", response.Code, response.Body)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("unmet SQL expectations: %v", err)
		}
	})
}

func TestUpdateCertificationOnlyChangesProvidedFields(t *testing.T) {
	db, mock := authTestDB(t)
	mock.ExpectExec(regexp.QuoteMeta("UPDATE certifications SET title = ? WHERE id = ?")).
		WithArgs("Updated title", uint64(42)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	expectCertificationByID(mock, 42, 1)
	response := performJSONRequest(
		authTestRouter(t, db),
		http.MethodPut,
		"/api/certifications/42",
		`{"title":" Updated title "}`,
		issueRoleToken(t, db, models.RoleAdmin),
	)
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body=%s", response.Code, response.Body)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet SQL expectations: %v", err)
	}
}

func TestDeleteCertificationSoftDeactivatesWithoutPhysicalDeletion(t *testing.T) {
	db, mock := authTestDB(t)
	mock.ExpectExec(regexp.QuoteMeta("UPDATE certifications SET status = ? WHERE id = ?")).
		WithArgs(uint8(0), uint64(42)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	expectCertificationByID(mock, 42, 0)
	response := performJSONRequest(
		authTestRouter(t, db),
		http.MethodDelete,
		"/api/certifications/42",
		"",
		issueRoleToken(t, db, models.RoleAdmin),
	)
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body=%s", response.Code, response.Body)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet SQL expectations: %v", err)
	}
}
