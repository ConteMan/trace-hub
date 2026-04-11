package downloads

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"

	"github.com/conteman/trace-hub/internal/collector"
	"github.com/conteman/trace-hub/internal/model"
	"github.com/conteman/trace-hub/internal/pkg/fsutil"
)

// Config holds decoded config_json for a downloads source.
type Config struct {
	Path  string `json:"path"`
	Days  int    `json:"days"`
	Limit int    `json:"limit"`
}

// Collector scans a downloads folder for recently created files.
type Collector struct{}

func New() *Collector { return &Collector{} }

func (c *Collector) Name() string       { return "Downloads" }
func (c *Collector) SourceType() string { return model.SourceTypeDownloads }

func (c *Collector) Collect(ctx context.Context, cfg collector.SourceConfig) ([]collector.CollectedItem, error) {
	var dcfg Config
	if err := json.Unmarshal([]byte(cfg.RawJSON), &dcfg); err != nil {
		return nil, fmt.Errorf("downloads: decode config: %w", err)
	}

	dlPath := dcfg.Path
	if dlPath == "" {
		dlPath = "~/Downloads"
	}
	dir, err := fsutil.ExpandHome(dlPath)
	if err != nil {
		return nil, fmt.Errorf("downloads: expand path: %w", err)
	}

	days := dcfg.Days
	if days <= 0 {
		days = 7
	}

	limit := dcfg.Limit
	if limit <= 0 {
		limit = 100
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("downloads: read dir %q: %w", dir, err)
	}

	cutoff := time.Now().AddDate(0, 0, -days)

	type fileEntry struct {
		name    string
		absPath string
		size    int64
		modTime time.Time
	}

	var matched []fileEntry
	for _, entry := range entries {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if entry.IsDir() {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			continue
		}
		if info.ModTime().After(cutoff) {
			matched = append(matched, fileEntry{
				name:    entry.Name(),
				absPath: filepath.Join(dir, entry.Name()),
				size:    info.Size(),
				modTime: info.ModTime(),
			})
		}
	}

	// Sort newest first
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].modTime.After(matched[j].modTime)
	})

	if len(matched) > limit {
		matched = matched[:limit]
	}

	var items []collector.CollectedItem
	for _, fe := range matched {
		raw, _ := json.Marshal(map[string]any{
			"name":     fe.name,
			"abs_path": fe.absPath,
			"size":     fe.size,
			"mod_time": fe.modTime,
		})
		items = append(items, collector.CollectedItem{
			ExternalID:  fe.absPath,
			Title:       fe.name,
			URL:         "",
			OccurredAt:  fe.modTime,
			PayloadJSON: string(raw),
			Metadata: map[string]any{
				"name":     fe.name,
				"abs_path": fe.absPath,
				"size":     fe.size,
				"ext":      filepath.Ext(fe.name),
			},
		})
	}
	return items, nil
}
