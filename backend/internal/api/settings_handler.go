package api

import (
	"github.com/gin-gonic/gin"

	"github.com/conteman/trace-hub/internal/pkg/apierror"
	"github.com/conteman/trace-hub/internal/service"
)

// SettingsHandler exposes GUI-editable local settings.
type SettingsHandler struct {
	settingsSvc *service.SettingsService
}

func NewSettingsHandler(settingsSvc *service.SettingsService) *SettingsHandler {
	return &SettingsHandler{settingsSvc: settingsSvc}
}

func (h *SettingsHandler) Get(c *gin.Context) {
	c.JSON(200, h.settingsSvc.Get(c.Request.Context()))
}

func (h *SettingsHandler) Patch(c *gin.Context) {
	var req service.SettingsPatch
	if err := c.ShouldBindJSON(&req); err != nil {
		apierror.BadRequest(c, "invalid_request_body", nil)
		return
	}

	result, err := h.settingsSvc.Patch(c.Request.Context(), req)
	if err != nil {
		apierror.BadRequest(c, "validation_failed", []apierror.FieldError{
			apierror.LocalizedFieldError(c.GetHeader("Accept-Language"), "settings", "invalid_settings", nil),
		})
		return
	}
	c.JSON(200, result)
}
