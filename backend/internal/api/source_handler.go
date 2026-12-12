package api

import (
	"context"
	"errors"
	"log"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/conteman/trace-hub/internal/model"
	"github.com/conteman/trace-hub/internal/pkg/apierror"
	"github.com/conteman/trace-hub/internal/service"
	"github.com/conteman/trace-hub/internal/sourceconfig"
)

type createSourceRequest struct {
	Type                string `json:"type"`
	Name                string `json:"name"`
	Enabled             *bool  `json:"enabled"`
	ConfigJSON          string `json:"config_json"`
	SyncIntervalMinutes int    `json:"sync_interval_minutes"`
}

type updateSourceRequest struct {
	Type                *string `json:"type"`
	Name                *string `json:"name"`
	Enabled             *bool   `json:"enabled"`
	ConfigJSON          *string `json:"config_json"`
	SyncIntervalMinutes *int    `json:"sync_interval_minutes"`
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
		apierror.Internal(c, err)
		return
	}
	c.JSON(200, sources)
}

// ListDescriptors returns all registered source descriptors.
func (h *SourceHandler) ListDescriptors(c *gin.Context) {
	c.JSON(200, h.sourceSvc.ListDescriptors())
}

// GetDescriptor returns a descriptor by source type.
func (h *SourceHandler) GetDescriptor(c *gin.Context) {
	descriptor, ok := h.sourceSvc.GetDescriptor(c.Param("type"))
	if !ok {
		apierror.NotFound(c, "source_descriptor_not_found")
		return
	}
	c.JSON(200, descriptor)
}

// ValidateDescriptor validates source config_json against a descriptor.
func (h *SourceHandler) ValidateDescriptor(c *gin.Context) {
	var req validateConfigRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apierror.BadRequest(c, "invalid_request_body", nil)
		return
	}

	result, err := h.sourceSvc.ValidateConfig(c.Param("type"), req.ConfigJSON)
	if err != nil {
		h.writeSourceError(c, err)
		return
	}
	c.JSON(200, result)
}

// Create creates a new source.
func (h *SourceHandler) Create(c *gin.Context) {
	var req createSourceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apierror.BadRequest(c, "invalid_request_body", nil)
		return
	}

	enabled := true
	if req.Enabled != nil {
		enabled = *req.Enabled
	}
	src := model.Source{
		Type:                req.Type,
		Name:                req.Name,
		Enabled:             enabled,
		ConfigJSON:          req.ConfigJSON,
		SyncIntervalMinutes: req.SyncIntervalMinutes,
	}

	if err := h.sourceSvc.Create(c.Request.Context(), &src); err != nil {
		h.writeSourceError(c, err)
		return
	}
	c.JSON(201, src)
}

// Update updates an existing source.
func (h *SourceHandler) Update(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		apierror.BadRequest(c, "invalid_id", nil)
		return
	}
	var req updateSourceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apierror.BadRequest(c, "invalid_request_body", nil)
		return
	}
	src, err := h.sourceSvc.Patch(c.Request.Context(), uint(id), service.SourcePatch{
		Type:                req.Type,
		Name:                req.Name,
		Enabled:             req.Enabled,
		ConfigJSON:          req.ConfigJSON,
		SyncIntervalMinutes: req.SyncIntervalMinutes,
	})
	if err != nil {
		h.writeSourceError(c, err)
		return
	}
	c.JSON(200, src)
}

// TriggerSync manually triggers a sync for a source.
func (h *SourceHandler) TriggerSync(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		apierror.BadRequest(c, "invalid_id", nil)
		return
	}
	requestID, _ := c.Get("X-Request-ID")
	requestIDString, _ := requestID.(string)
	go func() {
		if err := h.syncSvc.SyncSourceWithTrigger(context.Background(), uint(id), "manual", requestIDString); err != nil {
			log.Printf("[sync] trigger source=%d error=%v", id, err)
		}
	}()
	c.JSON(202, gin.H{"message": "sync triggered"})
}

// Delete removes a source by ID.
func (h *SourceHandler) Delete(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		apierror.BadRequest(c, "invalid_id", nil)
		return
	}
	if err := h.sourceSvc.Delete(c.Request.Context(), uint(id)); err != nil {
		apierror.Internal(c, err)
		return
	}
	c.JSON(200, gin.H{"message": "deleted"})
}

func (h *SourceHandler) writeSourceError(c *gin.Context, err error) {
	var validationErr *sourceconfig.ValidationError
	if errors.As(err, &validationErr) {
		fieldErrors := make([]apierror.FieldError, 0, len(validationErr.FieldErrors))
		locale := c.GetHeader("Accept-Language")
		for _, item := range validationErr.FieldErrors {
			fieldErrors = append(fieldErrors, apierror.LocalizedFieldError(locale, item.Field, item.Code, item.Meta))
		}
		apierror.BadRequest(c, validationErr.Code, fieldErrors)
		return
	}
	apierror.Internal(c, err)
}
