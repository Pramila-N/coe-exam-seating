package handlers

import (
	"coe-seating/backend/services"

	"github.com/gin-gonic/gin"
)

type HallHandler struct {
	halls *services.HallService
}

func NewHallHandler(halls *services.HallService) *HallHandler {
	return &HallHandler{halls: halls}
}

func (h *HallHandler) Create(c *gin.Context) {
	user, ok := actor(c)
	if !ok {
		return
	}
	var input services.HallInput
	if !bindJSON(c, &input) {
		return
	}
	hall, err := h.halls.Create(c.Request.Context(), user, input)
	if err != nil {
		respondError(c, err)
		return
	}
	respondCreated(c, "Hall created successfully", hall)
}

func (h *HallHandler) List(c *gin.Context) {
	user, ok := actor(c)
	if !ok {
		return
	}
	rows, err := h.halls.List(c.Request.Context(), user, c.Query("search"))
	if err != nil {
		respondError(c, err)
		return
	}
	respondOK(c, "Halls loaded", rows)
}

func (h *HallHandler) Get(c *gin.Context) {
	user, ok := actor(c)
	if !ok {
		return
	}
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	hall, err := h.halls.Get(c.Request.Context(), user, id)
	if err != nil {
		respondError(c, err)
		return
	}
	respondOK(c, "Hall loaded", hall)
}

func (h *HallHandler) Update(c *gin.Context) {
	user, ok := actor(c)
	if !ok {
		return
	}
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	var input services.HallInput
	if !bindJSON(c, &input) {
		return
	}
	hall, err := h.halls.Update(c.Request.Context(), user, id, input)
	if err != nil {
		respondError(c, err)
		return
	}
	respondOK(c, "Hall updated successfully", hall)
}

func (h *HallHandler) Delete(c *gin.Context) {
	user, ok := actor(c)
	if !ok {
		return
	}
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	if err := h.halls.Delete(c.Request.Context(), user, id); err != nil {
		respondError(c, err)
		return
	}
	respondOK(c, "Hall deleted successfully", nil)
}
