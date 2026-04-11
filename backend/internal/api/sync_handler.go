package api

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/conteman/trace-hub/internal/repository"
)

// SyncHandler handles /api/sync-runs and /api/raw-records routes.
type SyncHandler struct {
	syncRunRepo   *repository.SyncRunRepository
	rawRecordRepo *repository.RawRecordRepository
}

func NewSyncHandler(syncRunRepo *repository.SyncRunRepository, rawRecordRepo *repository.RawRecordRepository) *SyncHandler {
	return &SyncHandler{syncRunRepo: syncRunRepo, rawRecordRepo: rawRecordRepo}
}

// ListRuns returns all sync runs (paginated).
func (h *SyncHandler) ListRuns(c *gin.Context) {
	page, _ := parseInt(c.Query("page"))
	pageSize, _ := parseInt(c.Query("page_size"))

	result, err := h.syncRunRepo.List(page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"items":     result.Items,
		"page":      result.Page,
		"page_size": result.PageSize,
		"total":     result.Total,
	})
}

// GetRawRecord returns a single raw record by ID.
func (h *SyncHandler) GetRawRecord(c *gin.Context) {
	id, err := parseUint(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	rec, err := h.rawRecordRepo.GetByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "raw record not found"})
		return
	}
	c.JSON(http.StatusOK, rec)
}
