package api

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/conteman/trace-hub/internal/repository"
)

// EventHandler handles /api/events routes.
type EventHandler struct {
	eventRepo *repository.EventRepository
}

func NewEventHandler(eventRepo *repository.EventRepository) *EventHandler {
	return &EventHandler{eventRepo: eventRepo}
}

// List returns a paginated, filtered event list.
func (h *EventHandler) List(c *gin.Context) {
	f := repository.EventFilter{
		SourceType: c.Query("source_type"),
		EventType:  c.Query("event_type"),
		Query:      c.Query("q"),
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
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"items":     page.Items,
		"page":      page.Page,
		"page_size": page.PageSize,
		"total":     page.Total,
	})
}

// GetByID returns a single event.
func (h *EventHandler) GetByID(c *gin.Context) {
	id, err := parseUint(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	event, err := h.eventRepo.GetByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "event not found"})
		return
	}
	c.JSON(http.StatusOK, event)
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
