package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

var developmentOrigins = map[string]struct{}{
	"http://localhost:5173": {},
	"http://127.0.0.1:5173": {},
}

func CORS() gin.HandlerFunc {
	return CORSWithOrigins(nil)
}

func CORSWithOrigins(allowedOrigins []string) gin.HandlerFunc {
	return CORSWithConfig(allowedOrigins, false)
}

func CORSWithConfig(allowedOrigins []string, production bool) gin.HandlerFunc {
	origins := make(map[string]struct{}, len(allowedOrigins))
	for _, origin := range allowedOrigins {
		trimmed := strings.TrimRight(strings.TrimSpace(origin), "/")
		if trimmed != "" && trimmed != "*" {
			origins[trimmed] = struct{}{}
		}
	}
	if len(origins) == 0 && !production {
		origins = developmentOrigins
	}

	return func(c *gin.Context) {
		origin := strings.TrimRight(c.GetHeader("Origin"), "/")
		if _, ok := origins[origin]; ok {
			c.Header("Access-Control-Allow-Origin", origin)
			c.Header("Vary", "Origin")
			c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
			c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Accept, Authorization")
		}

		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}
