package handlers_test

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	_ "github.com/go-sql-driver/mysql"

	"online-certifications-tracker/backend/internal/config"
	"online-certifications-tracker/backend/internal/routes"
)

func TestHealthEndpointReportsUnavailableDatabase(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db, err := sql.Open("mysql", "test:test@tcp(127.0.0.1:1)/test?timeout=200ms")
	if err != nil {
		t.Fatalf("open MySQL connection: %v", err)
	}
	defer db.Close()

	router := gin.New()
	if err := routes.Register(router, db, config.Config{JWTSecret: "test-only-secret-that-is-at-least-32-bytes"}); err != nil {
		t.Fatalf("register routes: %v", err)
	}
	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	router.ServeHTTP(response, request)

	if response.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusServiceUnavailable)
	}

	var body struct {
		Success  bool   `json:"success"`
		Message  string `json:"message"`
		Database string `json:"database"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode health response: %v", err)
	}
	if body.Success || body.Message != "Database unavailable" || body.Database != "disconnected" {
		t.Fatalf("unexpected health response: %+v", body)
	}
}
