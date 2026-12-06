package handlers

import (
	"coe-seating/backend/services"

	"github.com/gin-gonic/gin"
)

type ChartHandler struct {
	charts *services.ChartService
}

func NewChartHandler(charts *services.ChartService) *ChartHandler {
	return &ChartHandler{charts: charts}
}

func (h *ChartHandler) GetChart(c *gin.Context) {
	user, ok := actor(c)
	if !ok {
		return
	}
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	hallID, ok := parseOptionalIDQuery(c, "hall_id")
	if !ok {
		return
	}
	chart, err := h.charts.GetChart(c.Request.Context(), user, id, hallID)
	if err != nil {
		respondError(c, err)
		return
	}
	respondOK(c, "Seating chart loaded", chart)
}

func (h *ChartHandler) MySeat(c *gin.Context) {
	user, ok := actor(c)
	if !ok {
		return
	}
	seats, err := h.charts.MySeat(c.Request.Context(), user)
	if err != nil {
		respondError(c, err)
		return
	}
	respondOK(c, "Published seats loaded", seats)
}
