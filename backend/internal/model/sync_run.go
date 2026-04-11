package model

import (
	"time"

	"gorm.io/gorm"
)

// SyncRun records the outcome of one synchronization attempt for a source.
type SyncRun struct {
	ID           uint           `gorm:"primaryKey"           json:"id"`
	SourceID     uint           `gorm:"index;not null"       json:"source_id"`
	Status       string         `gorm:"size:32;index;not null" json:"status"` // running | success | failed
	StartedAt    time.Time      `gorm:"index;not null"       json:"started_at"`
	FinishedAt   *time.Time     `                            json:"finished_at"`
	ItemsFetched int            `                            json:"items_fetched"`
	ItemsWritten int            `                            json:"items_written"`
	ErrorMessage string         `gorm:"type:text"            json:"error_message,omitempty"`
	CreatedAt    time.Time      `                            json:"created_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index"                json:"-"`
}
