package api

import (
	"context"
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/conteman/trace-hub/internal/model"
	"github.com/conteman/trace-hub/internal/service"
	"github.com/conteman/trace-hub/internal/sourceconfig"
)

type createSourceRequest struct {
	Type       string `json:"type"`
	Name       string `json:"name"`
	Enabled    *bool  `json:"enabled"`
	ConfigJSON string `json:"config_json"`
}

type updateSourceRequest struct {
	Type       *string `json:"type"`
	Name       *string `json:"name"`
	Enabled    *bool   `json:"enabled"`
	ConfigJSON *string `json:"config_json"`
}

type validateConfigRequest struct {
	ConfigJSON string `json:"config_json"`
}

// SourceHandler handles HTTP requests for Sources.
type SourceHandler struct {
	sourceSvc *service.SourceService
	syncSvc   *service.SyncService
}

// NewSourceHandler constructs a SourceHandler.
func NewSourceHandler(sourceSvc *service.SourceService, syncSvc *service.SyncService) *SourceHandler {
	return &SourceHandler{sourceSvc: sourceSvc, syncSvc: syncSvc}
}

// List returns all sources.
func (h *SourceHandler) List(c *gin.Context) {
	sources, err := h.sourceSvc.List(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, sources)
}

// ListDescriptors returns all registered source descriptors.
func (h *SourceHandler) ListDescriptors(c *gin.Context) {
	c.JSON(http.StatusOK, h.sourceSvc.ListDescriptors())
}

// GetDescriptor returns a descriptor by source type.
func (h *SourceHandler) GetDescriptor(c *gin.Context) {
	descriptor, ok := h.sourceSvc.GetDescriptor(c.Param("type"))
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "未找到对应的数据源 descriptor"})
		return
	}
	c.JSON(http.StatusOK, descriptor)
}

// ValidateDescriptor validates source config_json against a descriptor.
func (h *SourceHandler) ValidateDescriptor(c *gin.Context) {
	var req validateConfigRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := h.sourceSvc.ValidateConfig(c.Param("type"), req.ConfigJSON)
	if err != nil {
		h.writeSourceError(c, err)
		return
	}
	c.JSON(http.StatusOK, result)
}

// Create creates a new source.
func (h *SourceHandler) Create(c *gin.Context) {
	var req createSourceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	enabled := true
	if req.Enabled != nil {
		enabled = *req.Enabled
	}
	src := model.Source{
		Type:       req.Type,
		Name:       req.Name,
		Enabled:    enabled,
		ConfigJSON: req.ConfigJSON,
	}

	if err := h.sourceSvc.Create(c.Request.Context(), &src); err != nil {
		h.writeSourceError(c, err)
		return
	}
	c.JSON(http.StatusCreated, src)
}

// Update updates an existing source.
func (h *SourceHandler) Update(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var req updateSourceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	src, err := h.sourceSvc.Patch(c.Request.Context(), uint(id), service.SourcePatch{
		Type:       req.Type,
		Name:       req.Name,
		Enabled:    req.Enabled,
		ConfigJSON: req.ConfigJSON,
	})
	if err != nil {
		h.writeSourceError(c, err)
		return
	}
	c.JSON(http.StatusOK, src)
}

// TriggerSync manually triggers a sync for a source.
func (h *SourceHandler) TriggerSync(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	go func() {
		if err := h.syncSvc.SyncSource(context.Background(), uint(id)); err != nil {
			log.Printf("[sync] trigger source=%d error=%v", id, err)
		}
	}()
	c.JSON(http.StatusAccepted, gin.H{"message": "sync triggered"})
}

// Delete removes a source by ID.
func (h *SourceHandler) Delete(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	if err := h.sourceSvc.Delete(c.Request.Context(), uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}

func (h *SourceHandler) writeSourceError(c *gin.Context, err error) {
	var validationErr *sourceconfig.ValidationError
	if errors.As(err, &validationErr) {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":        validationErr.Message,
			"field_errors": validationErr.FieldErrors,
		})
		return
	}
	c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
}
