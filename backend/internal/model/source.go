package model

import (
	"time"

	"gorm.io/gorm"
)

// Source represents a configured data source (e.g. github, browser_history).
type Source struct {
	ID                  uint           `gorm:"primaryKey"                       json:"id"`
	Type                string         `gorm:"size:64;index;not null"           json:"type"`
	Name                string         `gorm:"size:128;not null"                json:"name"`
	Enabled             bool           `gorm:"default:true"                     json:"enabled"`
	ConfigJSON          string         `gorm:"type:text"                        json:"config_json,omitempty"`
	SyncIntervalMinutes int            `gorm:"default:60"                      json:"sync_interval_minutes"`
	LastSyncAt          *time.Time     `                                        json:"last_sync_at"`
	LastStatus          string         `gorm:"size:32"                          json:"last_status"`
	LastError           string         `gorm:"type:text"                        json:"last_error,omitempty"`
	CreatedAt           time.Time      `                                        json:"created_at"`
	UpdatedAt           time.Time      `                                        json:"updated_at"`
	DeletedAt           gorm.DeletedAt `gorm:"index"                            json:"-"`
}
