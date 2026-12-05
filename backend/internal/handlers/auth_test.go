package handlers_test

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gin-gonic/gin"
	mysql "github.com/go-sql-driver/mysql"

	"online-certifications-tracker/backend/internal/config"
	"online-certifications-tracker/backend/internal/models"
	"online-certifications-tracker/backend/internal/repositories"
	"online-certifications-tracker/backend/internal/routes"
	"online-certifications-tracker/backend/internal/services"
)

const handlerTestSecret = "handler-test-secret-that-is-at-least-32-bytes"

var authTestMocks sync.Map

func authTestDB(t *testing.T) (*sql.DB, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("create SQL mock: %v", err)
	}
	mock.MatchExpectationsInOrder(false)
	authTestMocks.Store(db, mock)
	t.Cleanup(func() {
		authTestMocks.Delete(db)
		db.Close()
	})
	return db, mock
}

func authTestRouter(t *testing.T, db *sql.DB) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)
	router := gin.New()
	if err := routes.Register(router, db, config.Config{JWTSecret: handlerTestSecret}); err != nil {
		t.Fatalf("register routes: %v", err)
	}
	return router
}

func authUserRows(id uint64, name, email, passwordHash, role string, status uint8) *sqlmock.Rows {
	now := time.Now()
	return sqlmock.NewRows([]string{
		"id", "name", "email", "password_hash", "role", "created_at", "updated_at", "status",
	}).AddRow(id, name, email, passwordHash, role, now, now, status)
}

func expectAuthenticatedUser(t *testing.T, db *sql.DB, role models.UserRole) {
	t.Helper()
	value, ok := authTestMocks.Load(db)
	if !ok {
		t.Fatal("authentication SQL mock is not registered")
	}
	mock := value.(sqlmock.Sqlmock)
	mock.ExpectQuery(regexp.QuoteMeta(
		"SELECT id, name, email, password_hash, role,\n       created_at, updated_at, status\nFROM users\nWHERE id = ?\nLIMIT 1",
	)).
		WithArgs(uint64(2)).
		WillReturnRows(authUserRows(2, "Updated Student", "student@example.com", "hash", string(role), 1))
}

func performJSONRequest(router http.Handler, method, path, body string, token string) *httptest.ResponseRecorder {
	response := httptest.NewRecorder()
	request := httptest.NewRequest(method, path, strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	if token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}
	router.ServeHTTP(response, request)
	return response
}

func TestRegisterCreatesStudentAndDoesNotExposeHash(t *testing.T) {
	db, mock := authTestDB(t)
	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO users (name, email, password_hash, role)\nVALUES (?, ?, ?, ?)")).
		WithArgs("Test Student", "student@example.com", sqlmock.AnyArg(), models.RoleStudent).
		WillReturnResult(sqlmock.NewResult(14, 1))
	mock.ExpectQuery(regexp.QuoteMeta("SELECT id, name, email, password_hash, role,\n       created_at, updated_at, status\nFROM users\nWHERE id = ?\nLIMIT 1")).
		WithArgs(uint64(14)).
		WillReturnRows(authUserRows(14, "Test Student", "student@example.com", "$2a$hash", "student", 1))

	router := authTestRouter(t, db)
	response := performJSONRequest(router, http.MethodPost, "/api/auth/register",
		`{"name":" Test Student ","email":" Student@Example.com ","password":"SecurePassword123","role":"admin"}`, "")
	if response.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201; body=%s", response.Code, response.Body)
	}
	if strings.Contains(response.Body.String(), "password") || strings.Contains(response.Body.String(), "admin") {
		t.Fatalf("response leaked a password or accepted injected role: %s", response.Body)
	}
	var body struct {
		User struct {
			ID    uint64          `json:"id"`
			Role  models.UserRole `json:"role"`
			Email string          `json:"email"`
		} `json:"user"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if body.User.ID != 14 || body.User.Role != models.RoleStudent || body.User.Email != "student@example.com" {
		t.Fatalf("unexpected registration user: %+v", body.User)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet SQL expectations: %v", err)
	}
}

func TestRegisterValidationAndDuplicateEmail(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		setup      func(sqlmock.Sqlmock)
		wantStatus int
	}{
		{
			name:       "missing name",
			body:       `{"email":"student@example.com","password":"SecurePassword123"}`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "invalid email",
			body:       `{"name":"Student","email":"invalid","password":"SecurePassword123"}`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "weak password",
			body:       `{"name":"Student","email":"student@example.com","password":"short"}`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name: "duplicate email",
			body: `{"name":"Student","email":"student@example.com","password":"SecurePassword123"}`,
			setup: func(mock sqlmock.Sqlmock) {
				mock.ExpectExec(regexp.QuoteMeta("INSERT INTO users (name, email, password_hash, role)\nVALUES (?, ?, ?, ?)")).
					WithArgs("Student", "student@example.com", sqlmock.AnyArg(), models.RoleStudent).
					WillReturnError(&mysql.MySQLError{Number: 1062})
			},
			wantStatus: http.StatusConflict,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, mock := authTestDB(t)
			if tt.setup != nil {
				tt.setup(mock)
			}
			response := performJSONRequest(authTestRouter(t, db), http.MethodPost, "/api/auth/register", tt.body, "")
			if response.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d; body=%s", response.Code, tt.wantStatus, response.Body)
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Fatalf("unmet SQL expectations: %v", err)
			}
		})
	}
}

func TestLoginCredentialAndDisabledAccountResponses(t *testing.T) {
	hash, err := services.HashPassword("SecurePassword123")
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}
	tests := []struct {
		name       string
		email      string
		password   string
		status     uint8
		missing    bool
		wantStatus int
	}{
		{name: "valid login", email: "student@example.com", password: "SecurePassword123", status: 1, wantStatus: http.StatusOK},
		{name: "incorrect password", email: "student@example.com", password: "WrongPassword123", status: 1, wantStatus: http.StatusUnauthorized},
		{name: "disabled account", email: "student@example.com", password: "SecurePassword123", status: 0, wantStatus: http.StatusUnauthorized},
		{name: "unknown email", email: "missing@example.com", password: "SecurePassword123", missing: true, wantStatus: http.StatusUnauthorized},
		{name: "missing password", email: "student@example.com", wantStatus: http.StatusBadRequest},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, mock := authTestDB(t)
			if tt.email != "" && tt.password != "" {
				if tt.missing {
					mock.ExpectQuery(regexp.QuoteMeta("SELECT id, name, email, password_hash, role,\n       created_at, updated_at, status\nFROM users\nWHERE email = ?\nLIMIT 1")).
						WithArgs(tt.email).
						WillReturnError(sql.ErrNoRows)
				} else {
					mock.ExpectQuery(regexp.QuoteMeta("SELECT id, name, email, password_hash, role,\n       created_at, updated_at, status\nFROM users\nWHERE email = ?\nLIMIT 1")).
						WithArgs(tt.email).
						WillReturnRows(authUserRows(2, "Student", tt.email, hash, "student", tt.status))
				}
			}
			body, _ := json.Marshal(map[string]string{"email": tt.email, "password": tt.password})
			response := performJSONRequest(authTestRouter(t, db), http.MethodPost, "/api/auth/login", string(body), "")
			if response.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d; body=%s", response.Code, tt.wantStatus, response.Body)
			}
			if tt.wantStatus == http.StatusUnauthorized && strings.TrimSpace(response.Body.String()) != `{"message":"Invalid email or password"}` {
				t.Fatalf("credential failures should have one generic response, got: %s", response.Body)
			}
			if tt.wantStatus == http.StatusOK && (strings.Contains(response.Body.String(), "password_hash") || strings.Contains(response.Body.String(), hash)) {
				t.Fatalf("login response exposed password hash: %s", response.Body)
			}
			if tt.wantStatus == http.StatusOK && !strings.Contains(response.Body.String(), `"status":1`) {
				t.Fatalf("login response omitted active account status: %s", response.Body)
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Fatalf("unmet SQL expectations: %v", err)
			}
		})
	}
}

func TestMeRequiresAuthenticationAndReturnsLatestSafeUser(t *testing.T) {
	db, mock := authTestDB(t)
	auth, err := services.NewAuthService(repositories.NewUserRepository(db), handlerTestSecret)
	if err != nil {
		t.Fatalf("NewAuthService(): %v", err)
	}
	token, err := auth.IssueToken(&models.User{ID: 2, Role: models.RoleStudent})
	if err != nil {
		t.Fatalf("IssueToken(): %v", err)
	}
	mock.ExpectQuery(regexp.QuoteMeta("SELECT id, name, email, password_hash, role,\n       created_at, updated_at, status\nFROM users\nWHERE id = ?\nLIMIT 1")).
		WithArgs(uint64(2)).
		WillReturnRows(authUserRows(2, "Updated Student", "student@example.com", "private-hash", "student", 1))
	expectAuthenticatedUser(t, db, models.RoleStudent)

	router := authTestRouter(t, db)
	unauthenticated := performJSONRequest(router, http.MethodGet, "/api/auth/me", "", "")
	if unauthenticated.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated status = %d, want 401", unauthenticated.Code)
	}

	response := performJSONRequest(router, http.MethodGet, "/api/auth/me", "", token)
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body=%s", response.Code, response.Body)
	}
	if strings.Contains(response.Body.String(), "private-hash") || strings.Contains(response.Body.String(), "password_hash") {
		t.Fatalf("profile response exposed password hash: %s", response.Body)
	}
	if !strings.Contains(response.Body.String(), `"name":"Updated Student"`) ||
		!strings.Contains(response.Body.String(), `"status":1`) {
		t.Fatalf("profile did not contain latest account fields: %s", response.Body)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet SQL expectations: %v", err)
	}
}

func TestAuthHandlersHideDatabaseErrors(t *testing.T) {
	tests := []struct {
		name       string
		path       string
		method     string
		body       string
		setup      func(sqlmock.Sqlmock)
		wantStatus int
	}{
		{
			name:       "registration database error",
			path:       "/api/auth/register",
			method:     http.MethodPost,
			body:       `{"name":"Student","email":"student@example.com","password":"SecurePassword123"}`,
			wantStatus: http.StatusInternalServerError,
			setup: func(mock sqlmock.Sqlmock) {
				mock.ExpectExec(regexp.QuoteMeta("INSERT INTO users (name, email, password_hash, role)\nVALUES (?, ?, ?, ?)")).
					WithArgs("Student", "student@example.com", sqlmock.AnyArg(), models.RoleStudent).
					WillReturnError(errors.New("sensitive database detail"))
			},
		},
		{
			name:       "login database error",
			path:       "/api/auth/login",
			method:     http.MethodPost,
			body:       `{"email":"student@example.com","password":"SecurePassword123"}`,
			wantStatus: http.StatusInternalServerError,
			setup: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(regexp.QuoteMeta("SELECT id, name, email, password_hash, role,\n       created_at, updated_at, status\nFROM users\nWHERE email = ?\nLIMIT 1")).
					WithArgs("student@example.com").
					WillReturnError(errors.New("sensitive database detail"))
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, mock := authTestDB(t)
			tt.setup(mock)
			response := performJSONRequest(authTestRouter(t, db), tt.method, tt.path, tt.body, "")
			if response.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d; body=%s", response.Code, tt.wantStatus, response.Body)
			}
			if strings.Contains(response.Body.String(), "sensitive database detail") {
				t.Fatalf("response leaked internal database error: %s", response.Body)
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Fatalf("unmet SQL expectations: %v", err)
			}
		})
	}
}

func TestMeRejectsDeletedAndDisabledUsers(t *testing.T) {
	tests := []struct {
		name string
		rows *sqlmock.Rows
		err  error
	}{
		{name: "deleted user", err: sql.ErrNoRows},
		{name: "disabled user", rows: authUserRows(2, "Student", "student@example.com", "private-hash", "student", 0)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, mock := authTestDB(t)
			auth, err := services.NewAuthService(repositories.NewUserRepository(db), handlerTestSecret)
			if err != nil {
				t.Fatalf("NewAuthService(): %v", err)
			}
			token, err := auth.IssueToken(&models.User{ID: 2, Role: models.RoleStudent})
			if err != nil {
				t.Fatalf("IssueToken(): %v", err)
			}
			query := mock.ExpectQuery(regexp.QuoteMeta("SELECT id, name, email, password_hash, role,\n       created_at, updated_at, status\nFROM users\nWHERE id = ?\nLIMIT 1")).WithArgs(uint64(2))
			if tt.err != nil {
				query.WillReturnError(tt.err)
			} else {
				query.WillReturnRows(tt.rows)
			}
			response := performJSONRequest(authTestRouter(t, db), http.MethodGet, "/api/auth/me", "", token)
			if response.Code != http.StatusUnauthorized {
				t.Fatalf("status = %d, want 401; body=%s", response.Code, response.Body)
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Fatalf("unmet SQL expectations: %v", err)
			}
		})
	}
}
