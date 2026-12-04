package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"

	"online-certifications-tracker/backend/internal/models"
	"online-certifications-tracker/backend/internal/services"
)

const middlewareTestSecret = "middleware-test-secret-at-least-32-bytes-long"

type unusedUsers struct{}

func (unusedUsers) Create(_ context.Context, _ *models.User) error { return nil }
func (unusedUsers) GetByEmail(_ context.Context, _ string) (*models.User, error) {
	return nil, nil
}
func (unusedUsers) GetByID(_ context.Context, _ uint64) (*models.User, error) {
	return &models.User{ID: 17, Role: models.RoleStudent, Status: 1}, nil
}

type roleUsers struct {
	role     models.UserRole
	inactive bool
}

func (roleUsers) Create(_ context.Context, _ *models.User) error { return nil }
func (roleUsers) GetByEmail(_ context.Context, _ string) (*models.User, error) {
	return nil, nil
}
func (u roleUsers) GetByID(_ context.Context, id uint64) (*models.User, error) {
	status := uint8(1)
	if u.inactive {
		status = 0
	}
	return &models.User{ID: id, Role: u.role, Status: status}, nil
}

func TestAuthenticateMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)
	auth, err := services.NewAuthService(unusedUsers{}, middlewareTestSecret)
	if err != nil {
		t.Fatalf("NewAuthService(): %v", err)
	}
	validToken, err := auth.IssueToken(&models.User{ID: 17, Role: models.RoleStudent})
	if err != nil {
		t.Fatalf("IssueToken(): %v", err)
	}

	expiredToken := signMiddlewareToken(t, jwt.MapClaims{
		"sub": "17", "role": "student", "iat": time.Now().Add(-2 * time.Hour).Unix(), "exp": time.Now().Add(-time.Hour).Unix(),
	}, jwt.SigningMethodHS256)
	invalidRoleToken := signMiddlewareToken(t, jwt.MapClaims{
		"sub": "17", "role": "owner", "iat": time.Now().Unix(), "exp": time.Now().Add(time.Hour).Unix(),
	}, jwt.SigningMethodHS256)

	tests := []struct {
		name       string
		header     string
		wantStatus int
		wantUserID uint64
	}{
		{name: "missing authorization", wantStatus: http.StatusUnauthorized},
		{name: "invalid bearer format", header: "Token " + validToken, wantStatus: http.StatusUnauthorized},
		{name: "malformed bearer token", header: "Bearer malformed", wantStatus: http.StatusUnauthorized},
		{name: "expired token", header: "Bearer " + expiredToken, wantStatus: http.StatusUnauthorized},
		{name: "invalid role claim", header: "Bearer " + invalidRoleToken, wantStatus: http.StatusUnauthorized},
		{name: "valid token", header: "Bearer " + validToken, wantStatus: http.StatusOK, wantUserID: 17},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			router := gin.New()
			router.GET("/private", Authenticate(auth), func(c *gin.Context) {
				identity, ok := CurrentIdentity(c)
				if !ok {
					t.Error("authenticated identity missing from Gin context")
				} else if identity.UserID != tt.wantUserID {
					t.Errorf("identity user ID = %d, want %d", identity.UserID, tt.wantUserID)
				}
				c.Status(http.StatusOK)
			})

			response := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodGet, "/private", nil)
			if tt.header != "" {
				request.Header.Set("Authorization", tt.header)
			}
			router.ServeHTTP(response, request)
			if response.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", response.Code, tt.wantStatus)
			}
		})
	}
}

func TestRequireRoles(t *testing.T) {
	gin.SetMode(gin.TestMode)
	tests := []struct {
		name          string
		role          models.UserRole
		path          string
		authenticated bool
		wantStatus    int
	}{
		{name: "student accesses student endpoint", role: models.RoleStudent, path: "/student", authenticated: true, wantStatus: http.StatusOK},
		{name: "mentor accesses mentor endpoint", role: models.RoleMentor, path: "/mentor", authenticated: true, wantStatus: http.StatusOK},
		{name: "admin accesses admin endpoint", role: models.RoleAdmin, path: "/admin", authenticated: true, wantStatus: http.StatusOK},
		{name: "student denied admin endpoint", role: models.RoleStudent, path: "/admin", authenticated: true, wantStatus: http.StatusForbidden},
		{name: "mentor denied admin endpoint", role: models.RoleMentor, path: "/admin", authenticated: true, wantStatus: http.StatusForbidden},
		{name: "missing authentication", path: "/admin", wantStatus: http.StatusUnauthorized},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			auth, err := services.NewAuthService(roleUsers{role: tt.role}, middlewareTestSecret)
			if err != nil {
				t.Fatalf("NewAuthService(): %v", err)
			}
			router := gin.New()
			registerRoleRoute := func(path string, role models.UserRole) {
				router.GET(path, Authenticate(auth), RequireRoles(role), func(c *gin.Context) {
					c.Status(http.StatusOK)
				})
			}
			registerRoleRoute("/student", models.RoleStudent)
			registerRoleRoute("/mentor", models.RoleMentor)
			registerRoleRoute("/admin", models.RoleAdmin)

			request := httptest.NewRequest(http.MethodGet, tt.path, nil)
			if tt.authenticated {
				token, err := auth.IssueToken(&models.User{ID: 1, Role: tt.role})
				if err != nil {
					t.Fatalf("IssueToken(): %v", err)
				}
				request.Header.Set("Authorization", "Bearer "+token)
			}
			response := httptest.NewRecorder()
			router.ServeHTTP(response, request)
			if response.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", response.Code, tt.wantStatus)
			}
		})
	}
	if models.IsValidRole("invalid") {
		t.Fatal("IsValidRole accepted an unsupported role")
	}
}

func TestAuthenticateRejectsDisabledAccountsAndStaleRoles(t *testing.T) {
	tests := []struct {
		name        string
		currentRole models.UserRole
		inactive    bool
	}{
		{name: "disabled account", currentRole: models.RoleStudent, inactive: true},
		{name: "role changed after token issue", currentRole: models.RoleMentor},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			auth, err := services.NewAuthService(
				roleUsers{role: tt.currentRole, inactive: tt.inactive},
				middlewareTestSecret,
			)
			if err != nil {
				t.Fatalf("NewAuthService(): %v", err)
			}
			token, err := auth.IssueToken(&models.User{ID: 11, Role: models.RoleStudent})
			if err != nil {
				t.Fatalf("IssueToken(): %v", err)
			}
			router := gin.New()
			router.GET("/private", Authenticate(auth), func(c *gin.Context) {
				c.Status(http.StatusOK)
			})
			request := httptest.NewRequest(http.MethodGet, "/private", nil)
			request.Header.Set("Authorization", "Bearer "+token)
			response := httptest.NewRecorder()
			router.ServeHTTP(response, request)
			if response.Code != http.StatusUnauthorized {
				t.Fatalf("status = %d, want 401; body=%s", response.Code, response.Body)
			}
		})
	}
}

func signMiddlewareToken(t *testing.T, claims jwt.MapClaims, method jwt.SigningMethod) string {
	t.Helper()
	token, err := jwt.NewWithClaims(method, claims).SignedString([]byte(middlewareTestSecret))
	if err != nil {
		t.Fatalf("sign test token: %v", err)
	}
	return token
}
