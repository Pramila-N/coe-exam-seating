package handlers

import (
	"coe-seating/backend/services"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	users *services.UserService
}

func NewUserHandler(users *services.UserService) *UserHandler {
	return &UserHandler{users: users}
}

func (h *UserHandler) Students(c *gin.Context) {
	user, ok := actor(c)
	if !ok {
		return
	}
	rows, err := h.users.ListStudents(c.Request.Context(), user, c.Query("search"))
	if err != nil {
		respondError(c, err)
		return
	}
	respondOK(c, "Students loaded", rows)
}

func (h *UserHandler) Invigilators(c *gin.Context) {
	user, ok := actor(c)
	if !ok {
		return
	}
	rows, err := h.users.ListInvigilators(c.Request.Context(), user, c.Query("search"))
	if err != nil {
		respondError(c, err)
		return
	}
	respondOK(c, "Invigilators loaded", rows)
}
