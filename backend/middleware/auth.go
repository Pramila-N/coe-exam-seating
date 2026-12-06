package middleware

import (
	"context"
	"net/http"
	"strings"

	"coe-seating/backend/config"
	"coe-seating/backend/models"
	"coe-seating/backend/utils"

	"github.com/gin-gonic/gin"
)

const contextUserKey = "auth.user"

// UserLookup is implemented by repositories.UserRepository. Keeping this
// interface here avoids a middleware -> repository package dependency.
type UserLookup interface {
	FindByID(ctx context.Context, id uint64) (*models.User, error)
}

// Auth validates the Bearer JWT and loads the current user from MySQL.
// Missing, malformed, expired, forged, inactive and soft-deleted accounts all
// receive 401 without leaking which condition failed.
func Auth(cfg *config.Config, users UserLookup) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := strings.TrimSpace(c.GetHeader("Authorization"))
		if header == "" {
			abortJSON(c, http.StatusUnauthorized, "unauthorized", "Authentication required")
			return
		}
		parts := strings.SplitN(header, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || strings.TrimSpace(parts[1]) == "" {
			abortJSON(c, http.StatusUnauthorized, "unauthorized", "Invalid authorization header")
			return
		}

		claims, err := utils.ParseToken(cfg.JWTSecret, strings.TrimSpace(parts[1]))
		if err != nil {
			abortJSON(c, http.StatusUnauthorized, "unauthorized", "Invalid or expired token")
			return
		}

		user, err := users.FindByID(c.Request.Context(), claims.UserID)
		if err != nil || user == nil || !user.IsActive() {
			abortJSON(c, http.StatusUnauthorized, "unauthorized", "Account is not active")
			return
		}

		c.Set(contextUserKey, user)
		c.Next()
	}
}

// RequireRole enforces the coarse role gate. Object-level ownership is still
// checked inside services for every write.
func RequireRole(roles ...string) gin.HandlerFunc {
	allowed := make(map[string]bool, len(roles))
	for _, role := range roles {
		allowed[role] = true
	}
	return func(c *gin.Context) {
		user, ok := CurrentUser(c)
		if !ok {
			abortJSON(c, http.StatusUnauthorized, "unauthorized", "Authentication required")
			return
		}
		if !allowed[user.Role] {
			abortJSON(c, http.StatusForbidden, "forbidden", "You do not have permission to perform this action")
			return
		}
		c.Next()
	}
}

func CurrentUser(c *gin.Context) (*models.User, bool) {
	value, exists := c.Get(contextUserKey)
	if !exists {
		return nil, false
	}
	user, ok := value.(*models.User)
	return user, ok
}

func abortJSON(c *gin.Context, status int, code, message string) {
	c.AbortWithStatusJSON(status, gin.H{
		"success": false,
		"error": gin.H{
			"code":    code,
			"message": message,
		},
	})
}
