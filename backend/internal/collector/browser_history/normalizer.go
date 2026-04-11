package browser_history

import (
	"fmt"
	"net/url"
	"time"

	"github.com/conteman/trace-hub/internal/collector"
	"github.com/conteman/trace-hub/internal/pkg/fingerprint"
	"github.com/conteman/trace-hub/internal/pkg/timeutil"
)

// Normalizer converts browser history CollectedItems to EventInputs.
type Normalizer struct{}

func NewNormalizer() *Normalizer { return &Normalizer{} }

func (n *Normalizer) Normalize(items []collector.CollectedItem, sourceID uint) ([]collector.EventInput, []collector.RawRecordInput, error) {
	now := time.Now().UTC()
	events := make([]collector.EventInput, 0, len(items))
	raws := make([]collector.RawRecordInput, 0, len(items))

	for _, item := range items {
		domain := extractDomain(item.URL)

		fp := fingerprint.Compute(
			"browser_history",
			"visit",
			item.Title,
			item.URL,
			timeutil.RFC3339(item.OccurredAt),
		)

		events = append(events, collector.EventInput{
			SourceID:    sourceID,
			EventType:   "visit",
			ObjectType:  "webpage",
			ObjectID:    item.URL,
			Title:       item.Title,
			Summary:     domain,
			URL:         item.URL,
			OccurredAt:  item.OccurredAt,
			Fingerprint: fp,
		})

		raws = append(raws, collector.RawRecordInput{
			SourceID:    sourceID,
			ExternalID:  fmt.Sprintf("browser_history_visit_%s", item.ExternalID),
			PayloadJSON: item.PayloadJSON,
			FetchedAt:   now,
		})
	}

	return events, raws, nil
}

func extractDomain(rawURL string) string {
	u, err := url.Parse(rawURL)
	if err != nil || u.Host == "" {
		return rawURL
	}
	return u.Hostname()
}
