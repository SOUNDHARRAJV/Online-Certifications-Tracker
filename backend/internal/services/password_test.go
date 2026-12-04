package services

import (
	"errors"
	"strings"
	"testing"
)

func TestPasswordHashingAndVerification(t *testing.T) {
	hash, err := HashPassword("SecurePassword123")
	if err != nil {
		t.Fatalf("HashPassword() error: %v", err)
	}
	if hash == "SecurePassword123" || !strings.HasPrefix(hash, "$2") {
		t.Fatal("HashPassword() did not return a bcrypt hash")
	}
	if err := CheckPassword("SecurePassword123", hash); err != nil {
		t.Fatalf("CheckPassword() rejected the correct password: %v", err)
	}
	if err := CheckPassword("DifferentPassword123", hash); err == nil {
		t.Fatal("CheckPassword() accepted an incorrect password")
	}
	if err := CheckPassword("SecurePassword123", "not-a-bcrypt-hash"); err == nil {
		t.Fatal("CheckPassword() accepted an invalid hash")
	}
}

func TestPasswordLengthValidation(t *testing.T) {
	tests := []struct {
		name     string
		password string
		wantErr  bool
	}{
		{name: "empty", password: "", wantErr: true},
		{name: "short", password: "short", wantErr: true},
		{name: "minimum", password: strings.Repeat("a", MinPasswordBytes)},
		{name: "maximum", password: strings.Repeat("a", MaxPasswordBytes)},
		{name: "over bcrypt limit", password: strings.Repeat("a", MaxPasswordBytes+1), wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := HashPassword(tt.password)
			if (err != nil) != tt.wantErr {
				t.Fatalf("HashPassword() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr && !errors.Is(err, ErrPasswordLength) {
				t.Fatalf("HashPassword() error = %v, want ErrPasswordLength", err)
			}
		})
	}
}
