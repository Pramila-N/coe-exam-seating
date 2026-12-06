package handlers

import (
	"coe-seating/backend/services"

	"github.com/gin-gonic/gin"
)

type InvigilatorHandler struct {
	invigilators *services.InvigilatorService
}

func NewInvigilatorHandler(invigilators *services.InvigilatorService) *InvigilatorHandler {
	return &InvigilatorHandler{invigilators: invigilators}
}

func (h *InvigilatorHandler) Assign(c *gin.Context) {
	user, ok := actor(c)
	if !ok {
		return
	}
	examID, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	var input services.InvigilatorInput
	if !bindJSON(c, &input) {
		return
	}
	assignment, err := h.invigilators.Assign(c.Request.Context(), user, examID, input)
	if err != nil {
		respondError(c, err)
		return
	}
	respondCreated(c, "Invigilator assigned successfully", assignment)
}

func (h *InvigilatorHandler) List(c *gin.Context) {
	user, ok := actor(c)
	if !ok {
		return
	}
	examID, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	rows, err := h.invigilators.List(c.Request.Context(), user, examID)
	if err != nil {
		respondError(c, err)
		return
	}
	respondOK(c, "Invigilator assignments loaded", rows)
}

func (h *InvigilatorHandler) Remove(c *gin.Context) {
	user, ok := actor(c)
	if !ok {
		return
	}
	examID, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	assignmentID, ok := parseIDParam(c, "assignment_id")
	if !ok {
		return
	}
	if err := h.invigilators.Remove(c.Request.Context(), user, examID, assignmentID); err != nil {
		respondError(c, err)
		return
	}
	respondOK(c, "Invigilator assignment removed", nil)
}

func (h *InvigilatorHandler) MyAssignments(c *gin.Context) {
	user, ok := actor(c)
	if !ok {
		return
	}
	rows, err := h.invigilators.MyAssignments(c.Request.Context(), user)
	if err != nil {
		respondError(c, err)
		return
	}
	respondOK(c, "Assigned examinations loaded", rows)
}
