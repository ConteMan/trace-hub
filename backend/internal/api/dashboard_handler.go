package api

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/conteman/trace-hub/internal/service"
)

// DashboardHandler handles /api/dashboard/* routes.
type DashboardHandler struct {
	dashboardSvc *service.DashboardService
}

func NewDashboardHandler(dashboardSvc *service.DashboardService) *DashboardHandler {
	return &DashboardHandler{dashboardSvc: dashboardSvc}
}

// Summary returns aggregated event counts and top sources/event_types.
func (h *DashboardHandler) Summary(c *gin.Context) {
	summary, err := h.dashboardSvc.Summary()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, summary)
}

// Domains returns the top domains from browser history.
func (h *DashboardHandler) Domains(c *gin.Context) {
	limit := 20
	if v, err := parseInt(c.Query("limit")); err == nil && v > 0 {
		limit = v
	}
	domains, err := h.dashboardSvc.TopDomains(limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, domains)
}

// Recent returns the most recent events per event_type.
func (h *DashboardHandler) Recent(c *gin.Context) {
	limit := 5
	if v, err := parseInt(c.Query("limit")); err == nil && v > 0 {
		limit = v
	}
	recent, err := h.dashboardSvc.Recent(limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, recent)
}
