package git_activity

import (
	"fmt"
	"time"

	"github.com/conteman/trace-hub/internal/collector"
	"github.com/conteman/trace-hub/internal/pkg/fingerprint"
	"github.com/conteman/trace-hub/internal/pkg/timeutil"
)

// Normalizer converts Git Activity CollectedItems to EventInputs.
type Normalizer struct{}

func NewNormalizer() *Normalizer { return &Normalizer{} }

func (n *Normalizer) Normalize(items []collector.CollectedItem, sourceID uint) ([]collector.EventInput, []collector.RawRecordInput, error) {
	now := time.Now().UTC()
	events := make([]collector.EventInput, 0, len(items))
	raws := make([]collector.RawRecordInput, 0, len(items))

	for _, item := range items {
		hash, _ := item.Metadata["hash"].(string)
		repoName, _ := item.Metadata["repo_name"].(string)
		authorName, _ := item.Metadata["author_name"].(string)

		summary := repoName
		if authorName != "" {
			summary = repoName + " · " + authorName
		}

		fp := fingerprint.Compute(
			"git_activity",
			"git_commit",
			hash,
			timeutil.RFC3339(item.OccurredAt),
		)

		events = append(events, collector.EventInput{
			SourceID:    sourceID,
			EventType:   "git_commit",
			ObjectType:  "commit",
			ObjectID:    hash,
			Title:       item.Title,
			Summary:     summary,
			URL:         "",
			OccurredAt:  item.OccurredAt,
			Fingerprint: fp,
		})

		raws = append(raws, collector.RawRecordInput{
			SourceID:    sourceID,
			ExternalID:  fmt.Sprintf("git_commit_%s", hash),
			PayloadJSON: item.PayloadJSON,
			FetchedAt:   now,
		})
	}

	return events, raws, nil
}
