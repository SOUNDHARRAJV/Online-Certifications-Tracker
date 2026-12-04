package database

import (
	"strings"
	"testing"
	"time"

	"online-certifications-tracker/backend/internal/config"
)

func TestConnectReturnsClearErrorWhenMySQLIsUnavailable(t *testing.T) {
	_, err := Connect(config.Config{
		DBHost:           "127.0.0.1",
		DBPort:           1,
		DBUser:           "test",
		DBName:           "test",
		DBConnectTimeout: time.Second,
	})
	if err == nil {
		t.Fatal("Connect() succeeded without a MySQL server")
	}
	if !strings.Contains(err.Error(), "ping mysql database") {
		t.Fatalf("Connect() error = %q, want it to identify the failed database ping", err)
	}
}
