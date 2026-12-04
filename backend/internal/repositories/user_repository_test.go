package repositories

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	mysql "github.com/go-sql-driver/mysql"

	"online-certifications-tracker/backend/internal/models"
)

func newMockUserRepository(t *testing.T) (*UserRepository, sqlmock.Sqlmock) {
	t.Helper()

	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create SQL mock: %v", err)
	}

	t.Cleanup(func() {
		db.Close()
	})

	return NewUserRepository(db), mock
}

func checkMockExpectations(t *testing.T, mock sqlmock.Sqlmock) {
	t.Helper()

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled database expectations: %v", err)
	}
}

func userColumns() []string {
	return []string{
		"id",
		"name",
		"email",
		"password_hash",
		"role",
		"created_at",
		"updated_at",
		"status",
	}
}

func addUserRow(rows *sqlmock.Rows, id uint64, name, email string) *sqlmock.Rows {
	now := time.Now()

	return rows.AddRow(
		id,
		name,
		email,
		"bcrypt-hash",
		"student",
		now,
		now,
		1,
	)
}

func TestUserRepositoryCreate(t *testing.T) {
	repo, mock := newMockUserRepository(t)

	user := &models.User{
		Name:         "Test Student",
		Email:        "student@example.com",
		PasswordHash: "bcrypt-hash",
		Role:         models.RoleStudent,
	}

	mock.ExpectExec(regexp.QuoteMeta(
		"INSERT INTO users (name, email, password_hash, role)\nVALUES (?, ?, ?, ?)",
	)).
		WithArgs(
			user.Name,
			user.Email,
			user.PasswordHash,
			user.Role,
		).
		WillReturnResult(sqlmock.NewResult(10, 1))

	mock.ExpectQuery(regexp.QuoteMeta(
		"SELECT id, name, email, password_hash, role,\n       created_at, updated_at, status\nFROM users\nWHERE id = ?\nLIMIT 1",
	)).
		WithArgs(uint64(10)).
		WillReturnRows(
			addUserRow(sqlmock.NewRows(userColumns()), 10, "Test Student", "student@example.com"),
		)

	err := repo.Create(context.Background(), user)
	if err != nil {
		t.Fatalf("Create() returned an error: %v", err)
	}

	if user.ID != 10 {
		t.Errorf("user ID = %d, want 10", user.ID)
	}

	if user.Email != "student@example.com" {
		t.Errorf("user email = %q, want student@example.com", user.Email)
	}

	checkMockExpectations(t, mock)
}

func TestUserRepositoryCreateDuplicateEmail(t *testing.T) {
	repo, mock := newMockUserRepository(t)

	user := &models.User{
		Name:         "Duplicate Student",
		Email:        "student@example.com",
		PasswordHash: "bcrypt-hash",
		Role:         models.RoleStudent,
	}

	mock.ExpectExec(regexp.QuoteMeta(
		"INSERT INTO users (name, email, password_hash, role)\nVALUES (?, ?, ?, ?)",
	)).
		WithArgs(
			user.Name,
			user.Email,
			user.PasswordHash,
			user.Role,
		).
		WillReturnError(&mysql.MySQLError{Number: 1062})

	err := repo.Create(context.Background(), user)

	if !errors.Is(err, ErrEmailAlreadyExists) {
		t.Fatalf("Create() error = %v, want ErrEmailAlreadyExists", err)
	}

	checkMockExpectations(t, mock)
}

func TestUserRepositoryGetByEmail(t *testing.T) {
	repo, mock := newMockUserRepository(t)

	mock.ExpectQuery(regexp.QuoteMeta(
		"SELECT id, name, email, password_hash, role,\n       created_at, updated_at, status\nFROM users\nWHERE email = ?\nLIMIT 1",
	)).
		WithArgs("student@example.com").
		WillReturnRows(
			addUserRow(sqlmock.NewRows(userColumns()), 5, "Test Student", "student@example.com"),
		)

	user, err := repo.GetByEmail(context.Background(), "student@example.com")
	if err != nil {
		t.Fatalf("GetByEmail() returned an error: %v", err)
	}

	if user.ID != 5 {
		t.Errorf("user ID = %d, want 5", user.ID)
	}

	if user.PasswordHash != "bcrypt-hash" {
		t.Errorf("password hash was not retrieved correctly")
	}

	checkMockExpectations(t, mock)
}

func TestUserRepositoryGetByID(t *testing.T) {
	repo, mock := newMockUserRepository(t)

	mock.ExpectQuery(regexp.QuoteMeta(
		"SELECT id, name, email, password_hash, role,\n       created_at, updated_at, status\nFROM users\nWHERE id = ?\nLIMIT 1",
	)).
		WithArgs(uint64(5)).
		WillReturnRows(
			addUserRow(sqlmock.NewRows(userColumns()), 5, "Test Student", "student@example.com"),
		)

	user, err := repo.GetByID(context.Background(), 5)
	if err != nil {
		t.Fatalf("GetByID() returned an error: %v", err)
	}

	if user.ID != 5 {
		t.Errorf("user ID = %d, want 5", user.ID)
	}

	checkMockExpectations(t, mock)
}

func TestUserRepositoryGetUserNotFound(t *testing.T) {
	tests := []struct {
		name  string
		query string
		args  []driver.Value
		call  func(*UserRepository) error
	}{
		{
			name:  "by email",
			query: "SELECT id, name, email, password_hash, role,\n       created_at, updated_at, status\nFROM users\nWHERE email = ?\nLIMIT 1",
			args:  []driver.Value{"missing@example.com"},
			call: func(repo *UserRepository) error {
				_, err := repo.GetByEmail(context.Background(), "missing@example.com")
				return err
			},
		},
		{
			name:  "by ID",
			query: "SELECT id, name, email, password_hash, role,\n       created_at, updated_at, status\nFROM users\nWHERE id = ?\nLIMIT 1",
			args:  []driver.Value{uint64(999)},
			call: func(repo *UserRepository) error {
				_, err := repo.GetByID(context.Background(), 999)
				return err
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo, mock := newMockUserRepository(t)

			mock.ExpectQuery(regexp.QuoteMeta(tt.query)).
				WithArgs(tt.args...).
				WillReturnError(sql.ErrNoRows)

			err := tt.call(repo)

			if !errors.Is(err, ErrUserNotFound) {
				t.Fatalf("error = %v, want ErrUserNotFound", err)
			}

			checkMockExpectations(t, mock)
		})
	}
}

func TestUserRepositoryEmailExists(t *testing.T) {
	tests := []struct {
		name           string
		existsInDB     bool
		expectedResult bool
	}{
		{
			name:           "email exists",
			existsInDB:     true,
			expectedResult: true,
		},
		{
			name:           "email does not exist",
			existsInDB:     false,
			expectedResult: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo, mock := newMockUserRepository(t)

			mock.ExpectQuery(regexp.QuoteMeta(
				"SELECT EXISTS(SELECT 1 FROM users WHERE email = ?)",
			)).
				WithArgs("student@example.com").
				WillReturnRows(
					sqlmock.NewRows([]string{"exists"}).AddRow(tt.existsInDB),
				)

			exists, err := repo.EmailExists(context.Background(), "student@example.com")
			if err != nil {
				t.Fatalf("EmailExists() returned an error: %v", err)
			}

			if exists != tt.expectedResult {
				t.Errorf("EmailExists() = %v, want %v", exists, tt.expectedResult)
			}

			checkMockExpectations(t, mock)
		})
	}
}

func TestUserRepositoryReturnsDatabaseErrors(t *testing.T) {
	tests := []struct {
		name string
		call func(*UserRepository, sqlmock.Sqlmock, error) error
	}{
		{
			name: "create",
			call: func(repo *UserRepository, mock sqlmock.Sqlmock, dbErr error) error {
				mock.ExpectExec(regexp.QuoteMeta(
					"INSERT INTO users (name, email, password_hash, role)\nVALUES (?, ?, ?, ?)",
				)).
					WithArgs("Student", "student@example.com", "bcrypt-hash", models.RoleStudent).
					WillReturnError(dbErr)
				return repo.Create(context.Background(), &models.User{
					Name: "Student", Email: "student@example.com", PasswordHash: "bcrypt-hash", Role: models.RoleStudent,
				})
			},
		},
		{
			name: "lookup",
			call: func(repo *UserRepository, mock sqlmock.Sqlmock, dbErr error) error {
				mock.ExpectQuery(regexp.QuoteMeta(
					"SELECT id, name, email, password_hash, role,\n       created_at, updated_at, status\nFROM users\nWHERE email = ?\nLIMIT 1",
				)).
					WithArgs("student@example.com").
					WillReturnError(dbErr)
				_, err := repo.GetByEmail(context.Background(), "student@example.com")
				return err
			},
		},
		{
			name: "email exists",
			call: func(repo *UserRepository, mock sqlmock.Sqlmock, dbErr error) error {
				mock.ExpectQuery(regexp.QuoteMeta("SELECT EXISTS(SELECT 1 FROM users WHERE email = ?)")).
					WithArgs("student@example.com").
					WillReturnError(dbErr)
				_, err := repo.EmailExists(context.Background(), "student@example.com")
				return err
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo, mock := newMockUserRepository(t)
			dbErr := errors.New("database unavailable")
			err := tt.call(repo, mock, dbErr)
			if !errors.Is(err, dbErr) {
				t.Fatalf("error = %v, want wrapped database error", err)
			}
			checkMockExpectations(t, mock)
		})
	}
}
