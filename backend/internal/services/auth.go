package services

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/golang-jwt/jwt/v5"

	"online-certifications-tracker/backend/internal/models"
	"online-certifications-tracker/backend/internal/repositories"
)

const (
	JWTSecretMinBytes = 32
	tokenLifetime     = 24 * time.Hour
	maxNameRunes      = 150
	maxEmailBytes     = 254
)

var (
	ErrInvalidName        = errors.New("name must be between 1 and 150 characters")
	ErrInvalidEmail       = errors.New("invalid email address")
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrInvalidJWTSecret   = errors.New("JWT secret must be at least 32 bytes")
)

type UserStore interface {
	Create(context.Context, *models.User) error
	GetByEmail(context.Context, string) (*models.User, error)
	GetByID(context.Context, uint64) (*models.User, error)
}

type ProfileStore interface {
	UpdateName(context.Context, uint64, string) (*models.User, error)
	UpdatePasswordHash(context.Context, uint64, string) error
}

type AuthClaims struct {
	Role models.UserRole `json:"role"`
	jwt.RegisteredClaims
}

type AuthService struct {
	users          UserStore
	jwtSecret      []byte
	productionMode bool
}

func NewAuthService(users UserStore, jwtSecret string) (*AuthService, error) {
	if len(jwtSecret) < JWTSecretMinBytes {
		return nil, ErrInvalidJWTSecret
	}
	return &AuthService{users: users, jwtSecret: []byte(jwtSecret)}, nil
}

// SetProductionMode disables development seed accounts (@example.test) when running in production.
func (s *AuthService) SetProductionMode(enabled bool) {
	s.productionMode = enabled
}

func (s *AuthService) Register(ctx context.Context, name, email, password string) (*models.User, error) {
	name = strings.TrimSpace(name)
	if !utf8.ValidString(name) || utf8.RuneCountInString(name) < 1 || utf8.RuneCountInString(name) > maxNameRunes {
		return nil, ErrInvalidName
	}

	email, err := normalizeEmail(email)
	if err != nil {
		return nil, err
	}

	passwordHash, err := HashPassword(password)
	if err != nil {
		return nil, err
	}

	user := &models.User{
		Name:         name,
		Email:        email,
		PasswordHash: passwordHash,
		Role:         models.RoleStudent,
	}
	if err := s.users.Create(ctx, user); err != nil {
		return nil, err
	}
	return user, nil
}

func (s *AuthService) Login(ctx context.Context, email, password string) (*models.User, string, error) {
	email, err := normalizeEmail(email)
	if err != nil {
		return nil, "", ErrInvalidEmail
	}
	if s.productionMode && strings.HasSuffix(email, "@example.test") {
		return nil, "", ErrInvalidCredentials
	}
	if len(password) < MinPasswordBytes || len(password) > MaxPasswordBytes {
		return nil, "", ErrPasswordLength
	}

	user, err := s.users.GetByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, repositories.ErrUserNotFound) {
			return nil, "", ErrInvalidCredentials
		}
		return nil, "", fmt.Errorf("find user for login: %w", err)
	}
	if user.Status != 1 || CheckPassword(password, user.PasswordHash) != nil {
		return nil, "", ErrInvalidCredentials
	}

	token, err := s.IssueToken(user)
	if err != nil {
		return nil, "", fmt.Errorf("issue authentication token: %w", err)
	}
	return user, token, nil
}

func (s *AuthService) GetUserByID(ctx context.Context, id uint64) (*models.User, error) {
	user, err := s.users.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if user == nil || user.Status != 1 {
		return nil, repositories.ErrUserNotFound
	}
	return user, nil
}

func (s *AuthService) UpdateName(ctx context.Context, id uint64, name string) (*models.User, error) {
	name = strings.TrimSpace(name)
	if !utf8.ValidString(name) || utf8.RuneCountInString(name) < 1 || utf8.RuneCountInString(name) > maxNameRunes {
		return nil, ErrInvalidName
	}
	profileStore, ok := s.users.(ProfileStore)
	if !ok {
		return nil, errors.New("profile updates are not supported")
	}
	return profileStore.UpdateName(ctx, id, name)
}

func (s *AuthService) ChangePassword(ctx context.Context, id uint64, currentPassword, newPassword string) error {
	if len(currentPassword) < MinPasswordBytes || len(currentPassword) > MaxPasswordBytes {
		return ErrInvalidCredentials
	}
	newHash, err := HashPassword(newPassword)
	if err != nil {
		return err
	}
	user, err := s.GetUserByID(ctx, id)
	if err != nil {
		return err
	}
	if CheckPassword(currentPassword, user.PasswordHash) != nil {
		return ErrInvalidCredentials
	}
	profileStore, ok := s.users.(ProfileStore)
	if !ok {
		return errors.New("password updates are not supported")
	}
	return profileStore.UpdatePasswordHash(ctx, id, newHash)
}

func (s *AuthService) IssueToken(user *models.User) (string, error) {
	if user == nil || user.ID == 0 || !models.IsValidRole(user.Role) {
		return "", errors.New("cannot issue token for invalid user identity")
	}

	now := time.Now()
	claims := AuthClaims{
		Role: user.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   strconv.FormatUint(user.ID, 10),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(tokenLifetime)),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString(s.jwtSecret)
	if err != nil {
		return "", fmt.Errorf("sign JWT: %w", err)
	}
	return signed, nil
}

func (s *AuthService) ValidateToken(tokenString string) (*AuthClaims, error) {
	claims := &AuthClaims{}
	token, err := jwt.ParseWithClaims(
		tokenString,
		claims,
		func(token *jwt.Token) (interface{}, error) {
			if token.Method != jwt.SigningMethodHS256 {
				return nil, fmt.Errorf("unexpected signing method %q", token.Method.Alg())
			}
			return s.jwtSecret, nil
		},
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithExpirationRequired(),
		jwt.WithIssuedAt(),
	)
	if err != nil {
		return nil, fmt.Errorf("validate JWT: %w", err)
	}
	if !token.Valid || claims.Subject == "" || claims.IssuedAt == nil || claims.ExpiresAt == nil ||
		!models.IsValidRole(claims.Role) {
		return nil, errors.New("JWT is missing valid required claims")
	}
	userID, err := strconv.ParseUint(claims.Subject, 10, 64)
	if err != nil || userID == 0 {
		return nil, errors.New("JWT subject must be a positive user ID")
	}
	return claims, nil
}

func normalizeEmail(email string) (string, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	if len(email) > maxEmailBytes {
		return "", ErrInvalidEmail
	}
	address, err := mail.ParseAddress(email)
	if err != nil || address.Address != email || !strings.Contains(email, "@") {
		return "", ErrInvalidEmail
	}
	return email, nil
}
