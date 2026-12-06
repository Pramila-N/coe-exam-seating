package handlers

import (
	"coe-seating/backend/services"

	"github.com/gin-gonic/gin"
)

type DashboardHandler struct {
	dashboard *services.DashboardService
	audits    *services.AuditService
}

func NewDashboardHandler(dashboard *services.DashboardService, audits *services.AuditService) *DashboardHandler {
	return &DashboardHandler{dashboard: dashboard, audits: audits}
}

func (h *DashboardHandler) Get(c *gin.Context) {
	user, ok := actor(c)
	if !ok {
		return
	}
	result, err := h.dashboard.Get(c.Request.Context(), user)
	if err != nil {
		respondError(c, err)
		return
	}
	respondOK(c, "Dashboard loaded", result)
}

func (h *DashboardHandler) AuditLogs(c *gin.Context) {
	user, ok := actor(c)
	if !ok {
		return
	}
	limit, ok := parseLimit(c, 50, 200)
	if !ok {
		return
	}
	rows, err := h.audits.List(c.Request.Context(), user, limit)
	if err != nil {
		respondError(c, err)
		return
	}
	respondOK(c, "Audit logs loaded", rows)
}
