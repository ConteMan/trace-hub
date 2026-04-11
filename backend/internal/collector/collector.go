package collector

import (
	"context"
	"time"
)

// CollectedItem is the raw output from any Collector.
type CollectedItem struct {
	ExternalID  string
	Title       string
	URL         string
	OccurredAt  time.Time
	PayloadJSON string
	Metadata    map[string]any
}

// SourceConfig carries the decoded config_json for a source.
type SourceConfig struct {
	SourceID   uint
	SourceType string
	RawJSON    string
}

// EventInput is a normalised event ready to be written to DB.
type EventInput struct {
	SourceID     uint
	EventType    string
	ObjectType   string
	ObjectID     string
	Title        string
	Summary      string
	URL          string
	OccurredAt   time.Time
	Fingerprint  string
	MetadataJSON string
}

// RawRecordInput is the raw payload ready to be persisted.
type RawRecordInput struct {
	SourceID    uint
	ExternalID  string
	PayloadJSON string
	FetchedAt   time.Time
}

// Collector is implemented by every data source connector.
type Collector interface {
	Name() string
	SourceType() string
	Collect(ctx context.Context, cfg SourceConfig) ([]CollectedItem, error)
}

// Normalizer converts collected items into Event and RawRecord inputs.
type Normalizer interface {
	Normalize(items []CollectedItem, sourceID uint) ([]EventInput, []RawRecordInput, error)
}
