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

func TestLoadSupportsPortFallbackAndCORSOrigins(t *testing.T) {
	setRequiredEnvironment(t)
	t.Setenv("APP_PORT", "")
	t.Setenv("PORT", "9090")
	t.Setenv("CORS_ALLOWED_ORIGINS", "https://app.example.com/, https://admin.example.com ")
	t.Setenv("DB_TLS", "true")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error: %v", err)
	}
	if cfg.AppPort != 9090 {
		t.Fatalf("AppPort = %d, want 9090", cfg.AppPort)
	}
	if cfg.DBTLS != "true" {
		t.Fatalf("DBTLS = %q, want true", cfg.DBTLS)
	}
	if len(cfg.CORSAllowedOrigins) != 2 || cfg.CORSAllowedOrigins[0] != "https://app.example.com" {
		t.Fatalf("CORSAllowedOrigins = %+v, want trimmed origins", cfg.CORSAllowedOrigins)
	}
}

func TestLoadRejectsPlaceholderSecretAndUnsafeProductionCORS(t *testing.T) {
	t.Run("rejects placeholder JWT_SECRET", func(t *testing.T) {
		setRequiredEnvironment(t)
		t.Setenv("JWT_SECRET", "replace_with_at_least_32_random_bytes")
		if _, err := Load(); err == nil {
			t.Fatal("Load() accepted placeholder JWT_SECRET")
		}
	})

	t.Run("requires explicit CORS_ALLOWED_ORIGINS in production", func(t *testing.T) {
		setRequiredEnvironment(t)
		t.Setenv("APP_ENV", "production")
		t.Setenv("CORS_ALLOWED_ORIGINS", "")
		if _, err := Load(); err == nil {
			t.Fatal("Load() allowed empty CORS_ALLOWED_ORIGINS in production")
		}
	})

	t.Run("rejects wildcard CORS origin in production", func(t *testing.T) {
		setRequiredEnvironment(t)
		t.Setenv("APP_ENV", "production")
		t.Setenv("CORS_ALLOWED_ORIGINS", "https://app.example.com,*")
		if _, err := Load(); err == nil {
			t.Fatal("Load() allowed wildcard CORS origin in production")
		}
	})
}
