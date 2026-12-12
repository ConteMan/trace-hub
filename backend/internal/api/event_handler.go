package api

import (
	"fmt"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/conteman/trace-hub/internal/pkg/apierror"
	"github.com/conteman/trace-hub/internal/repository"
)

// EventHandler handles /api/events routes.
type EventHandler struct {
	eventRepo     *repository.EventRepository
	sourceRepo    *repository.SourceRepository
	rawRecordRepo *repository.RawRecordRepository
}

func NewEventHandler(
	eventRepo *repository.EventRepository,
	sourceRepo *repository.SourceRepository,
	rawRecordRepo *repository.RawRecordRepository,
) *EventHandler {
	return &EventHandler{eventRepo: eventRepo, sourceRepo: sourceRepo, rawRecordRepo: rawRecordRepo}
}

// List returns a paginated, filtered event list.
func (h *EventHandler) List(c *gin.Context) {
	f := repository.EventFilter{
		SourceType: c.Query("source_type"),
		EventType:  c.Query("event_type"),
		Query:      c.Query("q"),
		SortBy:     c.Query("sort_by"),
		SortDir:    c.Query("sort_dir"),
	}

	if v, err := parseInt(c.Query("page")); err == nil {
		f.Page = v
	}
	if v, err := parseInt(c.Query("page_size")); err == nil {
		f.PageSize = v
	}
	if v := c.Query("from"); v != "" {
		if t, err := time.Parse(time.RFC3339, v); err == nil {
			f.From = &t
		}
	}
	if v := c.Query("to"); v != "" {
		if t, err := time.Parse(time.RFC3339, v); err == nil {
			f.To = &t
		}
	}

	page, err := h.eventRepo.List(f)
	if err != nil {
		apierror.Internal(c, err)
		return
	}
	c.JSON(200, gin.H{
		"items":     page.Items,
		"page":      page.Page,
		"page_size": page.PageSize,
		"total":     page.Total,
	})
}

func (h *EventHandler) Calendar(c *gin.Context) {
	f := repository.EventCalendarFilter{
		SourceType: c.Query("source_type"),
		EventType:  c.Query("event_type"),
		Query:      c.Query("q"),
	}

	if v := c.Query("from"); v != "" {
		if t, err := time.Parse(time.RFC3339, v); err == nil {
			f.From = &t
		}
	}
	if v := c.Query("to"); v != "" {
		if t, err := time.Parse(time.RFC3339, v); err == nil {
			f.To = &t
		}
	}

	days, err := h.eventRepo.Calendar(f)
	if err != nil {
		apierror.Internal(c, err)
		return
	}
	c.JSON(200, days)
}

// GetByID returns a single event.
func (h *EventHandler) GetByID(c *gin.Context) {
	id, err := parseUint(c.Param("id"))
	if err != nil {
		apierror.BadRequest(c, "invalid_id", nil)
		return
	}
	event, err := h.eventRepo.GetByID(id)
	if err != nil {
		apierror.NotFound(c, "event_not_found")
		return
	}
	c.JSON(200, event)
}

func (h *EventHandler) GetDetail(c *gin.Context) {
	id, err := parseUint(c.Param("id"))
	if err != nil {
		apierror.BadRequest(c, "invalid_id", nil)
		return
	}
	event, err := h.eventRepo.GetByID(id)
	if err != nil {
		apierror.NotFound(c, "event_not_found")
		return
	}

	var source any
	if h.sourceRepo != nil {
		if src, err := h.sourceRepo.GetByID(c.Request.Context(), event.SourceID); err == nil {
			source = src
		}
	}

	var rawRecord any
	if h.rawRecordRepo != nil && event.RawRefID != nil {
		if rec, err := h.rawRecordRepo.GetByID(*event.RawRefID); err == nil {
			rawRecord = rec
		}
	}

	c.JSON(200, gin.H{
		"event":      event,
		"source":     source,
		"raw_record": rawRecord,
	})
}

func parseInt(s string) (int, error) {
	if s == "" {
		return 0, nil
	}
	var v int
	_, err := fmt.Sscanf(s, "%d", &v)
	return v, err
}

func parseUint(s string) (uint, error) {
	v, err := strconv.ParseUint(s, 10, 64)
	return uint(v), err
}
