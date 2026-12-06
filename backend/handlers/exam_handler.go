package handlers

import (
	"coe-seating/backend/repositories"
	"coe-seating/backend/services"

	"github.com/gin-gonic/gin"
)

type ExamHandler struct {
	exams *services.ExamService
}

func NewExamHandler(exams *services.ExamService) *ExamHandler {
	return &ExamHandler{exams: exams}
}

func (h *ExamHandler) Create(c *gin.Context) {
	user, ok := actor(c)
	if !ok {
		return
	}
	var input services.ExamInput
	if !bindJSON(c, &input) {
		return
	}
	exam, err := h.exams.Create(c.Request.Context(), user, input)
	if err != nil {
		respondError(c, err)
		return
	}
	respondCreated(c, "Examination created successfully", exam)
}

func (h *ExamHandler) List(c *gin.Context) {
	user, ok := actor(c)
	if !ok {
		return
	}
	rows, err := h.exams.List(c.Request.Context(), user, repositories.ExamFilters{
		Search: c.Query("search"),
		Status: c.Query("status"),
		Date:   c.Query("date"),
	})
	if err != nil {
		respondError(c, err)
		return
	}
	respondOK(c, "Examinations loaded", rows)
}

func (h *ExamHandler) Get(c *gin.Context) {
	user, ok := actor(c)
	if !ok {
		return
	}
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	exam, err := h.exams.Get(c.Request.Context(), user, id)
	if err != nil {
		respondError(c, err)
		return
	}
	respondOK(c, "Examination loaded", exam)
}

func (h *ExamHandler) Update(c *gin.Context) {
	user, ok := actor(c)
	if !ok {
		return
	}
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	var input services.ExamInput
	if !bindJSON(c, &input) {
		return
	}
	exam, err := h.exams.Update(c.Request.Context(), user, id, input)
	if err != nil {
		respondError(c, err)
		return
	}
	respondOK(c, "Examination updated successfully", exam)
}

func (h *ExamHandler) Delete(c *gin.Context) {
	user, ok := actor(c)
	if !ok {
		return
	}
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	if err := h.exams.Delete(c.Request.Context(), user, id); err != nil {
		respondError(c, err)
		return
	}
	respondOK(c, "Examination deleted successfully", nil)
}

func (h *ExamHandler) Cancel(c *gin.Context) {
	user, ok := actor(c)
	if !ok {
		return
	}
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	if err := h.exams.Cancel(c.Request.Context(), user, id); err != nil {
		respondError(c, err)
		return
	}
	respondOK(c, "Examination cancelled successfully", nil)
}

func (h *ExamHandler) AddCandidates(c *gin.Context) {
	user, ok := actor(c)
	if !ok {
		return
	}
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	var input services.AddCandidatesInput
	if !bindJSON(c, &input) {
		return
	}
	rows, err := h.exams.AddCandidates(c.Request.Context(), user, id, input)
	if err != nil {
		respondError(c, err)
		return
	}
	respondCreated(c, "Candidates added successfully", rows)
}

func (h *ExamHandler) ListCandidates(c *gin.Context) {
	user, ok := actor(c)
	if !ok {
		return
	}
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	rows, err := h.exams.ListCandidates(c.Request.Context(), user, id, c.Query("search"))
	if err != nil {
		respondError(c, err)
		return
	}
	respondOK(c, "Candidates loaded", rows)
}
