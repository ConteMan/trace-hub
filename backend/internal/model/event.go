package model

import (
	"time"

	"gorm.io/gorm"
)

// Event is the normalised representation of any activity across all sources.
type Event struct {
	ID           uint           `gorm:"primaryKey"                                json:"id"`
	SourceID     uint           `gorm:"index;not null"                            json:"source_id"`
	EventType    string         `gorm:"size:64;index;not null"                    json:"event_type"`
	Actor        string         `gorm:"size:64;default:'me'"                      json:"actor"`
	ObjectType   string         `gorm:"size:64;index;not null"                    json:"object_type"`
	ObjectID     string         `gorm:"size:255;index"                            json:"object_id"`
	Title        string         `gorm:"size:500"                                  json:"title"`
	Summary      string         `gorm:"type:text"                                 json:"summary"`
	URL          string         `gorm:"size:1000"                                 json:"url"`
	OccurredAt   time.Time      `gorm:"index;not null"                            json:"occurred_at"`
	Fingerprint  string         `gorm:"size:255;uniqueIndex;not null"             json:"fingerprint"`
	RawRefID     *uint          `gorm:"index"                                     json:"raw_ref_id,omitempty"`
	MetadataJSON string         `gorm:"type:text"                                 json:"metadata_json,omitempty"`
	CreatedAt    time.Time      `                                                 json:"created_at"`
	UpdatedAt    time.Time      `                                                 json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index"                                     json:"-"`
}
