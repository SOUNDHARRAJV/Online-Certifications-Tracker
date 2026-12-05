package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

const defaultDBConnectTimeout = 5 * time.Second

type Config struct {
	AppPort            int
	AppEnv             string
	DBHost             string
	DBPort             int
	DBUser             string
	DBPassword         string
	DBName             string
	DBTLS              string
	JWTSecret          string
	DBConnectTimeout   time.Duration
	CORSAllowedOrigins []string
	ProofUploadDir     string
	ProofMaxBytes      int64
}

func Load() (Config, error) {
	if _, err := os.Stat(".env"); err == nil {
		if err := godotenv.Load(".env"); err != nil {
			return Config{}, fmt.Errorf("load .env file: %w", err)
		}
	} else if !os.IsNotExist(err) {
		return Config{}, fmt.Errorf("read .env file: %w", err)
	}

	appPort, err := intEnv("APP_PORT", 0)
	if err != nil {
		return Config{}, fmt.Errorf("APP_PORT must be an integer between 1 and 65535")
	}
	if appPort == 0 {
		appPort, err = intEnv("PORT", 8080)
		if err != nil {
			return Config{}, fmt.Errorf("PORT must be an integer between 1 and 65535")
		}
	}
	if appPort < 1 || appPort > 65535 {
		return Config{}, fmt.Errorf("APP_PORT must be an integer between 1 and 65535")
	}

	dbPort, err := intEnv("DB_PORT", 3306)
	if err != nil || dbPort < 1 || dbPort > 65535 {
		return Config{}, fmt.Errorf("DB_PORT must be an integer between 1 and 65535")
	}

	timeout, err := durationEnv("DB_CONNECT_TIMEOUT", defaultDBConnectTimeout)
	if err != nil || timeout <= 0 {
		return Config{}, fmt.Errorf("DB_CONNECT_TIMEOUT must be a positive duration (for example, 5s)")
	}

	proofMaxBytes, err := intEnv("PROOF_MAX_BYTES", 5*1024*1024)
	if err != nil || proofMaxBytes < 1024 || proofMaxBytes > 25*1024*1024 {
		return Config{}, fmt.Errorf("PROOF_MAX_BYTES must be an integer between 1024 and 26214400")
	}

	cfg := Config{
		AppPort:            appPort,
		AppEnv:             strings.ToLower(stringEnv("APP_ENV", "development")),
		DBHost:             strings.TrimSpace(os.Getenv("DB_HOST")),
		DBPort:             dbPort,
		DBUser:             strings.TrimSpace(os.Getenv("DB_USER")),
		DBPassword:         os.Getenv("DB_PASSWORD"),
		DBName:             strings.TrimSpace(os.Getenv("DB_NAME")),
		DBTLS:              strings.TrimSpace(os.Getenv("DB_TLS")),
		JWTSecret:          os.Getenv("JWT_SECRET"),
		DBConnectTimeout:   timeout,
		CORSAllowedOrigins: csvEnv("CORS_ALLOWED_ORIGINS"),
		ProofUploadDir:     stringEnv("PROOF_UPLOAD_DIR", "data/proofs"),
		ProofMaxBytes:      int64(proofMaxBytes),
	}

	for _, field := range []struct {
		name  string
		value string
	}{
		{"DB_HOST", cfg.DBHost},
		{"DB_USER", cfg.DBUser},
		{"DB_NAME", cfg.DBName},
		{"JWT_SECRET", cfg.JWTSecret},
	} {
		if field.value == "" {
			return Config{}, fmt.Errorf("%s is required", field.name)
		}
	}
	if len(cfg.JWTSecret) < 32 {
		return Config{}, fmt.Errorf("JWT_SECRET must be at least 32 bytes")
	}
	if isPlaceholderSecret(cfg.JWTSecret) {
		return Config{}, fmt.Errorf("JWT_SECRET must not use a placeholder value")
	}
	if cfg.AppEnv == "production" {
		if len(cfg.CORSAllowedOrigins) == 0 {
			return Config{}, fmt.Errorf("CORS_ALLOWED_ORIGINS must configure at least one explicit origin in production")
		}
		for _, origin := range cfg.CORSAllowedOrigins {
			if origin == "*" {
				return Config{}, fmt.Errorf("CORS_ALLOWED_ORIGINS must not contain wildcard '*' in production")
			}
		}
	}

	return cfg, nil
}

func isPlaceholderSecret(secret string) bool {
	lower := strings.ToLower(strings.TrimSpace(secret))
	return strings.HasPrefix(lower, "replace_with_") ||
		strings.Contains(lower, "changeme")
}

func intEnv(key string, fallback int) (int, error) {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback, nil
	}
	return strconv.Atoi(value)
}

func durationEnv(key string, fallback time.Duration) (time.Duration, error) {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback, nil
	}
	return time.ParseDuration(value)
}

func stringEnv(key, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	return value
}

func csvEnv(key string) []string {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		trimmed := strings.TrimRight(strings.TrimSpace(part), "/")
		if trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}
