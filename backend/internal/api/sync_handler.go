package api

import (
	"github.com/gin-gonic/gin"

	"github.com/conteman/trace-hub/internal/pkg/apierror"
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
	sourceID, _ := parseUint(c.Query("source_id"))

	result, err := h.syncRunRepo.ListFiltered(repository.SyncRunFilter{
		SourceID: sourceID,
		Status:   c.Query("status"),
		Page:     page,
		PageSize: pageSize,
	})
	if err != nil {
		apierror.Internal(c, err)
		return
	}
	c.JSON(200, gin.H{
		"items":     result.Items,
		"page":      result.Page,
		"page_size": result.PageSize,
		"total":     result.Total,
	})
}

// GetRun returns a single sync run by ID.
func (h *SyncHandler) GetRun(c *gin.Context) {
	id, err := parseUint(c.Param("id"))
	if err != nil {
		apierror.BadRequest(c, "invalid_id", nil)
		return
	}
	run, err := h.syncRunRepo.GetByID(id)
	if err != nil {
		apierror.NotFound(c, "sync_run_not_found")
		return
	}
	c.JSON(200, run)
}

func (h *SyncHandler) ListRawRecordsByRun(c *gin.Context) {
	id, err := parseUint(c.Param("id"))
	if err != nil {
		apierror.BadRequest(c, "invalid_id", nil)
		return
	}
	page, _ := parseInt(c.Query("page"))
	pageSize, _ := parseInt(c.Query("page_size"))
	result, err := h.rawRecordRepo.ListBySyncRun(id, page, pageSize)
	if err != nil {
		apierror.Internal(c, err)
		return
	}
	c.JSON(200, gin.H{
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
		apierror.BadRequest(c, "invalid_id", nil)
		return
	}
	rec, err := h.rawRecordRepo.GetByID(id)
	if err != nil {
		apierror.NotFound(c, "raw_record_not_found")
		return
	}
	c.JSON(200, rec)
}
