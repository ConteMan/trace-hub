package model

import (
	"time"

	"gorm.io/gorm"
)

// RawRecord stores the original payload from a collector for debugging.
type RawRecord struct {
	ID          uint           `gorm:"primaryKey"           json:"id"`
	SourceID    uint           `gorm:"index;not null"       json:"source_id"`
	SyncRunID   *uint          `gorm:"index"                json:"sync_run_id,omitempty"`
	ExternalID  string         `gorm:"size:255;index"       json:"external_id"`
	PayloadJSON string         `gorm:"type:text;not null"   json:"payload_json"`
	FetchedAt   time.Time      `gorm:"index;not null"       json:"fetched_at"`
	CreatedAt   time.Time      `                            json:"created_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index"                json:"-"`
}
