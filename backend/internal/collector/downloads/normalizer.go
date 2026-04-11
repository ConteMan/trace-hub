package downloads

import (
	"fmt"
	"strings"
	"time"

	"github.com/conteman/trace-hub/internal/collector"
	"github.com/conteman/trace-hub/internal/pkg/fingerprint"
	"github.com/conteman/trace-hub/internal/pkg/timeutil"
)

// Normalizer converts Downloads CollectedItems to EventInputs.
type Normalizer struct{}

func NewNormalizer() *Normalizer { return &Normalizer{} }

func (n *Normalizer) Normalize(items []collector.CollectedItem, sourceID uint) ([]collector.EventInput, []collector.RawRecordInput, error) {
	now := time.Now().UTC()
	events := make([]collector.EventInput, 0, len(items))
	raws := make([]collector.RawRecordInput, 0, len(items))

	for _, item := range items {
		absPath, _ := item.Metadata["abs_path"].(string)
		size, _ := item.Metadata["size"].(int64)
		ext, _ := item.Metadata["ext"].(string)

		summary := formatSummary(ext, size)

		fp := fingerprint.Compute(
			"downloads",
			"download",
			absPath,
			timeutil.RFC3339(item.OccurredAt),
		)

		events = append(events, collector.EventInput{
			SourceID:    sourceID,
			EventType:   "download",
			ObjectType:  "file",
			ObjectID:    absPath,
			Title:       item.Title,
			Summary:     summary,
			URL:         item.URL,
			OccurredAt:  item.OccurredAt,
			Fingerprint: fp,
		})

		raws = append(raws, collector.RawRecordInput{
			SourceID:    sourceID,
			ExternalID:  fmt.Sprintf("download_%s", absPath),
			PayloadJSON: item.PayloadJSON,
			FetchedAt:   now,
		})
	}

	return events, raws, nil
}

func formatSummary(ext string, size int64) string {
	extLabel := strings.ToUpper(strings.TrimPrefix(ext, "."))
	sizeLabel := formatSize(size)
	if extLabel == "" {
		return sizeLabel
	}
	return extLabel + " · " + sizeLabel
}

func formatSize(bytes int64) string {
	const (
		kb = 1024
		mb = 1024 * kb
		gb = 1024 * mb
	)
	switch {
	case bytes >= gb:
		return fmt.Sprintf("%.1f GB", float64(bytes)/gb)
	case bytes >= mb:
		return fmt.Sprintf("%.1f MB", float64(bytes)/mb)
	case bytes >= kb:
		return fmt.Sprintf("%.1f KB", float64(bytes)/kb)
	default:
		return fmt.Sprintf("%d B", bytes)
	}
}
