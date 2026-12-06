package handlers

import (
	"coe-seating/backend/services"

	"github.com/gin-gonic/gin"
)

type AllocationHandler struct {
	allocations *services.AllocationService
}

func NewAllocationHandler(allocations *services.AllocationService) *AllocationHandler {
	return &AllocationHandler{allocations: allocations}
}

func (h *AllocationHandler) Allocate(c *gin.Context) {
	user, ok := actor(c)
	if !ok {
		return
	}
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	summary, err := h.allocations.Allocate(c.Request.Context(), user, id)
	if err != nil {
		respondError(c, err)
		return
	}
	respondOK(c, "Allocation completed successfully", summary)
}

func (h *AllocationHandler) Move(c *gin.Context) {
	user, ok := actor(c)
	if !ok {
		return
	}
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	var input services.MoveSeatInput
	if !bindJSON(c, &input) {
		return
	}
	result, err := h.allocations.MoveSeat(c.Request.Context(), user, id, input)
	if err != nil {
		respondError(c, err)
		return
	}
	respondOK(c, "Seat moved successfully", result)
}

func (h *AllocationHandler) Clear(c *gin.Context) {
	user, ok := actor(c)
	if !ok {
		return
	}
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	if err := h.allocations.Clear(c.Request.Context(), user, id); err != nil {
		respondError(c, err)
		return
	}
	respondOK(c, "Allocations cleared successfully", nil)
}

func (h *AllocationHandler) Publish(c *gin.Context) {
	user, ok := actor(c)
	if !ok {
		return
	}
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	result, err := h.allocations.Publish(c.Request.Context(), user, id)
	if err != nil {
		respondError(c, err)
		return
	}
	respondOK(c, result.Message, result)
}
