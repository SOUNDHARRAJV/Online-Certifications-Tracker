package middleware

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func TestSecurityHeadersMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(SecurityHeaders())
	router.GET("/ping", func(c *gin.Context) { c.Status(http.StatusOK) })

	res := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/ping", nil)
	router.ServeHTTP(res, req)

	if res.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("missing X-Content-Type-Options header")
	}
	if res.Header().Get("X-Frame-Options") != "DENY" {
		t.Fatalf("missing X-Frame-Options header")
	}
	if res.Header().Get("Referrer-Policy") != "strict-origin-when-cross-origin" {
		t.Fatalf("missing Referrer-Policy header")
	}
	if res.Header().Get("Content-Security-Policy") == "" {
		t.Fatalf("missing Content-Security-Policy header")
	}

	httpsRes := httptest.NewRecorder()
	httpsReq := httptest.NewRequest(http.MethodGet, "/ping", nil)
	httpsReq.Header.Set("X-Forwarded-Proto", "https")
	router.ServeHTTP(httpsRes, httpsReq)
	if httpsRes.Header().Get("Strict-Transport-Security") == "" {
		t.Fatalf("missing Strict-Transport-Security header on HTTPS request")
	}
}

func TestCORSWithOrigins(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(CORSWithOrigins([]string{"https://app.example.com/", "*"}))
	router.GET("/data", func(c *gin.Context) { c.Status(http.StatusOK) })

	t.Run("allows configured origin", func(t *testing.T) {
		res := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/data", nil)
		req.Header.Set("Origin", "https://app.example.com")
		router.ServeHTTP(res, req)
		if got := res.Header().Get("Access-Control-Allow-Origin"); got != "https://app.example.com" {
			t.Fatalf("Access-Control-Allow-Origin = %q, want https://app.example.com", got)
		}
	})

	t.Run("rejects unconfigured origin and wildcard", func(t *testing.T) {
		res := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/data", nil)
		req.Header.Set("Origin", "https://evil.example.com")
		router.ServeHTTP(res, req)
		if got := res.Header().Get("Access-Control-Allow-Origin"); got != "" {
			t.Fatalf("Access-Control-Allow-Origin = %q, want empty", got)
		}
	})

	t.Run("production mode does not fall back to localhost origins", func(t *testing.T) {
		prodRouter := gin.New()
		prodRouter.Use(CORSWithConfig(nil, true))
		prodRouter.GET("/data", func(c *gin.Context) { c.Status(http.StatusOK) })

		res := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/data", nil)
		req.Header.Set("Origin", "http://localhost:5173")
		prodRouter.ServeHTTP(res, req)
		if got := res.Header().Get("Access-Control-Allow-Origin"); got != "" {
			t.Fatalf("production Access-Control-Allow-Origin = %q, want empty", got)
		}
	})
}

func TestIPRateLimiter(t *testing.T) {
	gin.SetMode(gin.TestMode)
	limiter := NewIPRateLimiter(2, time.Minute)
	now := time.Unix(1700000000, 0)
	limiter.nowFunc = func() time.Time { return now }

	router := gin.New()
	router.POST("/login", RateLimit(limiter), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	for i := 0; i < 2; i++ {
		res := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/login", nil)
		req.RemoteAddr = "203.0.113.10:1234"
		router.ServeHTTP(res, req)
		if res.Code != http.StatusOK {
			t.Fatalf("request %d status = %d, want 200", i+1, res.Code)
		}
	}

	blocked := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/login", nil)
	req.RemoteAddr = "203.0.113.10:1234"
	router.ServeHTTP(blocked, req)
	if blocked.Code != http.StatusTooManyRequests || blocked.Header().Get("Retry-After") == "" {
		t.Fatalf("blocked status = %d retry-after = %q, want 429 with Retry-After",
			blocked.Code, blocked.Header().Get("Retry-After"))
	}

	now = now.Add(61 * time.Second)
	reset := httptest.NewRecorder()
	reqReset := httptest.NewRequest(http.MethodPost, "/login", nil)
	reqReset.RemoteAddr = "203.0.113.10:1234"
	router.ServeHTTP(reset, reqReset)
	if reset.Code != http.StatusOK {
		t.Fatalf("post-window status = %d, want 200", reset.Code)
	}
}

func TestMaxBodyBytesRejectsOversizedPayload(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(MaxBodyBytes(16))
	router.POST("/echo", func(c *gin.Context) {
		var body map[string]any
		if err := c.ShouldBindJSON(&body); err != nil {
			c.Status(http.StatusBadRequest)
			return
		}
		c.Status(http.StatusOK)
	})

	res := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/echo", strings.NewReader(`{"data":"0123456789abcdef"}`))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(res, req)
	if res.Code != http.StatusBadRequest {
		t.Fatalf("oversized payload status = %d, want 400", res.Code)
	}
}
