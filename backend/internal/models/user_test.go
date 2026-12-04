package models

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestUserJSONDoesNotExposePasswordHash(t *testing.T) {
	user := User{
		ID:           1,
		Name:         "Test Student",
		Email:        "student@example.com",
		PasswordHash: "secret-hash",
		Role:         RoleStudent,
		Status:       1,
	}

	data, err := json.Marshal(user)
	if err != nil {
		t.Fatalf("failed to marshal user: %v", err)
	}

	if strings.Contains(string(data), "secret-hash") {
		t.Fatal("password hash must not be exposed in JSON")
	}

	if strings.Contains(string(data), "password_hash") {
		t.Fatal("password_hash field must not appear in JSON")
	}
}

func TestRoleConstantsAndValidation(t *testing.T) {
	tests := []struct {
		role  UserRole
		value string
	}{
		{role: RoleStudent, value: "student"},
		{role: RoleMentor, value: "mentor"},
		{role: RoleAdmin, value: "admin"},
	}
	for _, tt := range tests {
		if string(tt.role) != tt.value || !IsValidRole(tt.role) {
			t.Errorf("role = %q, valid = %v; want %q and valid", tt.role, IsValidRole(tt.role), tt.value)
		}
	}
	if IsValidRole("owner") {
		t.Fatal("IsValidRole() accepted an unsupported role")
	}
}
