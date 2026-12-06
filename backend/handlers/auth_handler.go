package handlers

import (
	"strings"

	"coe-seating/backend/apperrors"
	"coe-seating/backend/services"
	"coe-seating/backend/utils"

	"github.com/gin-gonic/gin"
)

type LoginInput struct {
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type AuthHandler struct {
	auth *services.AuthService
}

func NewAuthHandler(auth *services.AuthService) *AuthHandler {
	return &AuthHandler{auth: auth}
}

func (h *AuthHandler) Login(c *gin.Context) {
	var input LoginInput
	if !bindJSON(c, &input) {
		return
	}
	email := utils.NormalizeEmail(input.Email)
	if !utils.ValidEmail(email) {
		respondError(c, apperrors.BadRequest("Please enter a valid email address"))
		return
	}
	if strings.TrimSpace(input.Password) == "" {
		respondError(c, apperrors.BadRequest("Password is required"))
		return
	}
	result, err := h.auth.Login(c.Request.Context(), email, input.Password)
	if err != nil {
		respondError(c, err)
		return
	}
	respondOK(c, "Login successful", result)
}

func (h *AuthHandler) Me(c *gin.Context) {
	user, ok := actor(c)
	if !ok {
		return
	}
	respondOK(c, "Profile loaded", h.auth.Me(user))
}
