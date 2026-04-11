package github

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/conteman/trace-hub/internal/collector"
	"github.com/conteman/trace-hub/internal/pkg/fingerprint"
	"github.com/conteman/trace-hub/internal/pkg/timeutil"
)

// Normalizer converts GitHub CollectedItems to EventInputs.
type Normalizer struct{}

func NewNormalizer() *Normalizer { return &Normalizer{} }

func (n *Normalizer) Normalize(items []collector.CollectedItem, sourceID uint) ([]collector.EventInput, []collector.RawRecordInput, error) {
	now := time.Now().UTC()
	events := make([]collector.EventInput, 0, len(items))
	raws := make([]collector.RawRecordInput, 0, len(items))

	for _, item := range items {
		// Decode metadata for summary.
		description, _ := item.Metadata["description"].(string)
		language, _ := item.Metadata["language"].(string)
		summary := description
		if language != "" && summary == "" {
			summary = language
		}

		fp := fingerprint.Compute(
			"github",
			"star",
			item.Title, // full_name is stable
			timeutil.RFC3339(item.OccurredAt),
		)

		meta, _ := json.Marshal(item.Metadata)

		events = append(events, collector.EventInput{
			SourceID:     sourceID,
			EventType:    "star",
			ObjectType:   "repo",
			ObjectID:     item.Title, // full_name
			Title:        item.Title,
			Summary:      summary,
			URL:          item.URL,
			OccurredAt:   item.OccurredAt,
			Fingerprint:  fp,
			MetadataJSON: string(meta),
		})

		raws = append(raws, collector.RawRecordInput{
			SourceID:    sourceID,
			ExternalID:  fmt.Sprintf("github_star_%s", item.ExternalID),
			PayloadJSON: item.PayloadJSON,
			FetchedAt:   now,
		})
	}

	return events, raws, nil
}
