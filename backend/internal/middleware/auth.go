package middleware

import (
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"online-certifications-tracker/backend/internal/models"
	"online-certifications-tracker/backend/internal/repositories"
	"online-certifications-tracker/backend/internal/services"
)

type Identity struct {
	UserID uint64
	Role   models.UserRole
}

const identityContextKey = "authenticatedIdentity"

func Authenticate(auth *services.AuthService) gin.HandlerFunc {
	return func(c *gin.Context) {
		fields := strings.Fields(c.GetHeader("Authorization"))
		if len(fields) != 2 || !strings.EqualFold(fields[0], "Bearer") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"message": "Authentication required"})
			return
		}

		claims, err := auth.ValidateToken(fields[1])
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"message": "Invalid or expired token"})
			return
		}
		userID, err := strconv.ParseUint(claims.Subject, 10, 64)
		if err != nil || userID == 0 {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"message": "Invalid or expired token"})
			return
		}

		user, err := auth.GetUserByID(c.Request.Context(), userID)
		if errors.Is(err, repositories.ErrUserNotFound) ||
			(err == nil && (user == nil || user.Role != claims.Role)) {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"message": "Invalid or expired token"})
			return
		}
		if err != nil {
			log.Printf("validate authenticated account failed: %v", err)
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"message": "Internal server error"})
			return
		}
		c.Set(identityContextKey, Identity{UserID: user.ID, Role: user.Role})
		c.Next()
	}
}

func OptionalAuthenticate(auth *services.AuthService) gin.HandlerFunc {
	return func(c *gin.Context) {
		if strings.TrimSpace(c.GetHeader("Authorization")) == "" {
			c.Next()
			return
		}
		Authenticate(auth)(c)
	}
}

func RequireRoles(roles ...models.UserRole) gin.HandlerFunc {
	allowed := roleSet(roles...)

	return func(c *gin.Context) {
		if !checkRoleSet(c, allowed) {
			return
		}
		c.Next()
	}
}

func CheckRoles(c *gin.Context, roles ...models.UserRole) bool {
	return checkRoleSet(c, roleSet(roles...))
}

func roleSet(roles ...models.UserRole) map[models.UserRole]struct{} {
	allowed := make(map[models.UserRole]struct{}, len(roles))
	for _, role := range roles {
		if models.IsValidRole(role) {
			allowed[role] = struct{}{}
		}
	}
	return allowed
}

func checkRoleSet(c *gin.Context, allowed map[models.UserRole]struct{}) bool {
	identity, ok := CurrentIdentity(c)
	if !ok {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"message": "Authentication required"})
		return false
	}
	if !models.IsValidRole(identity.Role) {
		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"message": "Insufficient permissions"})
		return false
	}
	if _, ok := allowed[identity.Role]; !ok {
		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"message": "Insufficient permissions"})
		return false
	}
	return true
}

func CurrentIdentity(c *gin.Context) (Identity, bool) {
	value, exists := c.Get(identityContextKey)
	if !exists {
		return Identity{}, false
	}
	identity, ok := value.(Identity)
	return identity, ok
}
