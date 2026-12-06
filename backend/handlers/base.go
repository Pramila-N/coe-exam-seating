package handlers

import (
	"log"
	"net/http"
	"strconv"
	"strings"

	"coe-seating/backend/apperrors"
	"coe-seating/backend/middleware"
	"coe-seating/backend/models"
	"coe-seating/backend/utils"

	"github.com/gin-gonic/gin"
)

func respondOK(c *gin.Context, message string, data any) {
	c.JSON(http.StatusOK, gin.H{"success": true, "message": message, "data": data})
}

func respondCreated(c *gin.Context, message string, data any) {
	c.JSON(http.StatusCreated, gin.H{"success": true, "message": message, "data": data})
}

// respondError is the single error boundary. AppErrors are safe to expose;
// anything else is logged internally and returned as a generic 500.
func respondError(c *gin.Context, err error) {
	if appErr, ok := apperrors.As(err); ok {
		body := gin.H{"code": appErr.Code, "message": appErr.Message}
		if appErr.Details != nil {
			body["details"] = appErr.Details
		}
		c.JSON(appErr.Status, gin.H{"success": false, "error": body})
		return
	}
	log.Printf("internal error on %s %s: %v", c.Request.Method, c.Request.URL.Path, err)
	c.JSON(http.StatusInternalServerError, gin.H{
		"success": false,
		"error": gin.H{
			"code":    "internal_error",
			"message": "An unexpected error occurred",
		},
	})
}

func parseIDParam(c *gin.Context, name string) (uint64, bool) {
	id, err := utils.ParseID(c.Param(name))
	if err != nil {
		respondError(c, apperrors.BadRequest("Invalid "+name+": "+err.Error()))
		return 0, false
	}
	return id, true
}

func parseOptionalIDQuery(c *gin.Context, name string) (*uint64, bool) {
	raw := strings.TrimSpace(c.Query(name))
	if raw == "" {
		return nil, true
	}
	id, err := utils.ParseID(raw)
	if err != nil {
		respondError(c, apperrors.BadRequest("Invalid "+name+": "+err.Error()))
		return nil, false
	}
	return &id, true
}

func bindJSON(c *gin.Context, target any) bool {
	if err := c.ShouldBindJSON(target); err != nil {
		respondError(c, apperrors.BadRequest("Invalid request body", err.Error()))
		return false
	}
	return true
}

func actor(c *gin.Context) (*models.User, bool) {
	user, ok := middleware.CurrentUser(c)
	if !ok {
		respondError(c, apperrors.Unauthorized("Authentication required"))
		return nil, false
	}
	return user, true
}

func parseLimit(c *gin.Context, fallback, max int) (int, bool) {
	raw := strings.TrimSpace(c.Query("limit"))
	if raw == "" {
		return fallback, true
	}
	value, err := strconv.Atoi(raw)
	if err != nil || value <= 0 || value > max {
		respondError(c, apperrors.BadRequest("limit must be a positive integer no greater than "+strconv.Itoa(max)))
		return 0, false
	}
	return value, true
}
