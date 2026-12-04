package config

import "testing"

func setRequiredEnvironment(t *testing.T) {
	t.Helper()
	t.Setenv("DB_HOST", "localhost")
	t.Setenv("DB_USER", "test")
	t.Setenv("DB_PASSWORD", "")
	t.Setenv("DB_NAME", "test")
	t.Setenv("JWT_SECRET", "test-only-secret-that-is-at-least-32-bytes")
}

func TestLoadRejectsInvalidAppPort(t *testing.T) {
	setRequiredEnvironment(t)
	t.Setenv("APP_PORT", "not-a-port")

	if _, err := Load(); err == nil {
		t.Fatal("Load() accepted an invalid APP_PORT")
	}
}

func TestLoadRequiresJWTSecret(t *testing.T) {
	setRequiredEnvironment(t)
	t.Setenv("JWT_SECRET", "")

	if _, err := Load(); err == nil {
		t.Fatal("Load() accepted a missing JWT_SECRET")
	}
}

func TestLoadRejectsShortJWTSecret(t *testing.T) {
	setRequiredEnvironment(t)
	t.Setenv("JWT_SECRET", "too-short")

	if _, err := Load(); err == nil {
		t.Fatal("Load() accepted a JWT_SECRET shorter than 32 bytes")
	}
}
