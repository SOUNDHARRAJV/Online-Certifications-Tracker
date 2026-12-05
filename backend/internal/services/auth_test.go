package services

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"online-certifications-tracker/backend/internal/models"
	"online-certifications-tracker/backend/internal/repositories"
)

const testJWTSecret = "a-test-secret-that-is-at-least-thirty-two-bytes"

type memoryUsers struct {
	user      *models.User
	createErr error
	lookupErr error
	created   bool
}

func (m *memoryUsers) Create(_ context.Context, user *models.User) error {
	if m.createErr != nil {
		return m.createErr
	}
	m.created = true
	user.ID = 42
	user.Status = 1
	m.user = user
	return nil
}

func (m *memoryUsers) GetByEmail(_ context.Context, _ string) (*models.User, error) {
	if m.lookupErr != nil {
		return nil, m.lookupErr
	}
	if m.user == nil {
		return nil, repositories.ErrUserNotFound
	}
	return m.user, nil
}

func (m *memoryUsers) GetByID(_ context.Context, id uint64) (*models.User, error) {
	if m.lookupErr != nil {
		return nil, m.lookupErr
	}
	if m.user == nil || m.user.ID != id {
		return nil, repositories.ErrUserNotFound
	}
	return m.user, nil
}

func newTestAuth(t *testing.T, users *memoryUsers) *AuthService {
	t.Helper()
	auth, err := NewAuthService(users, testJWTSecret)
	if err != nil {
		t.Fatalf("NewAuthService() error: %v", err)
	}
	return auth
}

func TestRegisterNormalizesEmailAndAssignsStudentRole(t *testing.T) {
	users := &memoryUsers{}
	auth := newTestAuth(t, users)

	user, err := auth.Register(context.Background(), "  Test Student ", " Student@Example.com ", "SecurePassword123")
	if err != nil {
		t.Fatalf("Register() error: %v", err)
	}
	if user.Name != "Test Student" || user.Email != "student@example.com" {
		t.Fatalf("Register() user = %+v, want trimmed name and normalized email", user)
	}
	if user.Role != models.RoleStudent || user.PasswordHash == "SecurePassword123" {
		t.Fatalf("Register() returned unsafe or incorrect user: %+v", user)
	}
	if err := CheckPassword("SecurePassword123", user.PasswordHash); err != nil {
		t.Fatalf("stored hash does not verify: %v", err)
	}
	if !users.created {
		t.Fatal("Register() did not persist the user")
	}
}

func TestRegisterRejectsInvalidInput(t *testing.T) {
	tests := []struct {
		name, userName, email, password string
		wantErr                         error
	}{
		{name: "missing name", email: "student@example.com", password: "SecurePassword123", wantErr: ErrInvalidName},
		{name: "invalid email", userName: "Student", email: "not-an-email", password: "SecurePassword123", wantErr: ErrInvalidEmail},
		{name: "weak password", userName: "Student", email: "student@example.com", password: "short", wantErr: ErrPasswordLength},
		{name: "over bcrypt limit", userName: "Student", email: "student@example.com", password: strings.Repeat("a", 73), wantErr: ErrPasswordLength},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			users := &memoryUsers{}
			auth := newTestAuth(t, users)
			_, err := auth.Register(context.Background(), tt.userName, tt.email, tt.password)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Register() error = %v, want %v", err, tt.wantErr)
			}
			if users.created {
				t.Fatal("Register() persisted invalid input")
			}
		})
	}
}

func TestLoginCredentialAndAccountStatusHandling(t *testing.T) {
	hash, err := HashPassword("SecurePassword123")
	if err != nil {
		t.Fatalf("HashPassword() error: %v", err)
	}

	tests := []struct {
		name      string
		user      *models.User
		email     string
		password  string
		lookupErr error
		wantErr   error
	}{
		{
			name:  "valid credentials",
			user:  &models.User{ID: 8, Name: "Student", Email: "student@example.com", PasswordHash: hash, Role: models.RoleStudent, Status: 1},
			email: " Student@Example.com ", password: "SecurePassword123",
		},
		{
			name:  "incorrect password",
			user:  &models.User{ID: 8, PasswordHash: hash, Role: models.RoleStudent, Status: 1},
			email: "student@example.com", password: "IncorrectPassword123", wantErr: ErrInvalidCredentials,
		},
		{
			name:  "unknown email",
			email: "missing@example.com", password: "SecurePassword123", lookupErr: repositories.ErrUserNotFound, wantErr: ErrInvalidCredentials,
		},
		{
			name:  "disabled account",
			user:  &models.User{ID: 8, PasswordHash: hash, Role: models.RoleStudent, Status: 0},
			email: "student@example.com", password: "SecurePassword123", wantErr: ErrInvalidCredentials,
		},
		{
			name:  "invalid password input",
			email: "student@example.com", password: "", wantErr: ErrPasswordLength,
		},
		{
			name:  "invalid email input",
			email: "invalid", password: "SecurePassword123", wantErr: ErrInvalidEmail,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			users := &memoryUsers{user: tt.user, lookupErr: tt.lookupErr}
			auth := newTestAuth(t, users)
			user, token, err := auth.Login(context.Background(), tt.email, tt.password)
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("Login() error = %v, want %v", err, tt.wantErr)
				}
				if user != nil || token != "" {
					t.Fatal("Login() returned credentials on failure")
				}
				return
			}
			if err != nil {
				t.Fatalf("Login() error: %v", err)
			}
			if user.ID != 8 || token == "" {
				t.Fatalf("Login() returned user/token = %+v, %q", user, token)
			}
			if _, err := auth.ValidateToken(token); err != nil {
				t.Fatalf("issued token did not validate: %v", err)
			}
		})
	}
}

func TestJWTValidation(t *testing.T) {
	users := &memoryUsers{}
	auth := newTestAuth(t, users)
	user := &models.User{ID: 9, Role: models.RoleMentor}
	valid, err := auth.IssueToken(user)
	if err != nil {
		t.Fatalf("IssueToken() error: %v", err)
	}

	parts := strings.Split(valid, ".")
	if len(parts) != 3 {
		t.Fatalf("issued token has %d parts", len(parts))
	}
	tampered := parts[0] + "." + parts[1] + "." + strings.Repeat("A", len(parts[2]))
	wrongAlgorithm := signClaims(t, jwt.SigningMethodHS384, jwt.MapClaims{
		"sub": "9", "role": "mentor", "iat": time.Now().Unix(), "exp": time.Now().Add(time.Hour).Unix(),
	})
	expired := signClaims(t, jwt.SigningMethodHS256, jwt.MapClaims{
		"sub": "9", "role": "mentor", "iat": time.Now().Add(-2 * time.Hour).Unix(), "exp": time.Now().Add(-time.Hour).Unix(),
	})
	missingClaims := signClaims(t, jwt.SigningMethodHS256, jwt.MapClaims{
		"role": "mentor", "iat": time.Now().Unix(), "exp": time.Now().Add(time.Hour).Unix(),
	})
	invalidRole := signClaims(t, jwt.SigningMethodHS256, jwt.MapClaims{
		"sub": "9", "role": "owner", "iat": time.Now().Unix(), "exp": time.Now().Add(time.Hour).Unix(),
	})

	tests := []struct {
		name  string
		token string
		valid bool
	}{
		{name: "valid", token: valid, valid: true},
		{name: "expired", token: expired},
		{name: "invalid signature", token: tampered},
		{name: "malformed", token: "not-a-jwt"},
		{name: "incorrect signing algorithm", token: wrongAlgorithm},
		{name: "missing subject", token: missingClaims},
		{name: "invalid role", token: invalidRole},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			claims, err := auth.ValidateToken(tt.token)
			if tt.valid {
				if err != nil || claims.Subject != "9" || claims.Role != models.RoleMentor || claims.ExpiresAt == nil || claims.IssuedAt == nil {
					t.Fatalf("ValidateToken() claims=%+v error=%v", claims, err)
				}
				return
			}
			if err == nil {
				t.Fatal("ValidateToken() accepted an invalid token")
			}
		})
	}
}

func signClaims(t *testing.T, method jwt.SigningMethod, claims jwt.MapClaims) string {
	t.Helper()
	token := jwt.NewWithClaims(method, claims)
	signed, err := token.SignedString([]byte(testJWTSecret))
	if err != nil {
		t.Fatalf("sign test token: %v", err)
	}
	return signed
}

func TestNewAuthServiceRejectsWeakSecret(t *testing.T) {
	if _, err := NewAuthService(&memoryUsers{}, "too-short"); !errors.Is(err, ErrInvalidJWTSecret) {
		t.Fatalf("NewAuthService() error = %v, want ErrInvalidJWTSecret", err)
	}
}

func TestProductionModeBlocksDevSeedAccounts(t *testing.T) {
	hash, err := HashPassword("password")
	if err != nil {
		t.Fatalf("HashPassword(): %v", err)
	}
	users := &memoryUsers{
		user: &models.User{
			ID:           5,
			Name:         "Casey Student",
			Email:        "casey.student@example.test",
			PasswordHash: hash,
			Role:         models.RoleStudent,
			Status:       1,
		},
	}
	auth := newTestAuth(t, users)
	auth.SetProductionMode(true)

	if _, _, err := auth.Login(context.Background(), "casey.student@example.test", "password"); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("production login for @example.test seed account err = %v, want ErrInvalidCredentials", err)
	}

	auth.SetProductionMode(false)
	if _, token, err := auth.Login(context.Background(), "casey.student@example.test", "password"); err != nil || token == "" {
		t.Fatalf("development login for @example.test failed: err=%v token=%q", err, token)
	}
}
