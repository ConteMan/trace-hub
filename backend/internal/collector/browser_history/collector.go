package browser_history

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	// Use the standard library sqlite driver via CGO (loaded by gorm sqlite driver already).
	_ "github.com/mattn/go-sqlite3"

	"github.com/conteman/trace-hub/internal/collector"
	"github.com/conteman/trace-hub/internal/model"
	"github.com/conteman/trace-hub/internal/pkg/fsutil"
)

// Config holds decoded config_json for a browser_history source.
type Config struct {
	Browser string `json:"browser"`
	Profile string `json:"profile"`
	DBPath  string `json:"db_path"`
	Limit   int    `json:"limit"`
}

// browserPaths maps browser names to macOS History DB path templates.
// %s is replaced with the profile name.
var browserPaths = map[string]string{
	"chrome": "~/Library/Application Support/Google/Chrome/%s/History",
	"brave":  "~/Library/Application Support/BraveSoftware/Brave-Browser/%s/History",
	"edge":   "~/Library/Application Support/Microsoft Edge/%s/History",
}

// Collector reads browser history from a local Chromium SQLite History file.
type Collector struct{}

func New() *Collector { return &Collector{} }

func (c *Collector) Name() string       { return "Browser History" }
func (c *Collector) SourceType() string { return model.SourceTypeBrowserHistory }

func (c *Collector) Collect(ctx context.Context, cfg collector.SourceConfig) ([]collector.CollectedItem, error) {
	var bcfg Config
	if err := json.Unmarshal([]byte(cfg.RawJSON), &bcfg); err != nil {
		return nil, fmt.Errorf("browser_history: decode config: %w", err)
	}

	browser := strings.ToLower(bcfg.Browser)
	if browser == "" {
		browser = "chrome"
	}

	profile := bcfg.Profile
	if profile == "" {
		profile = "Default"
	}

	limit := bcfg.Limit
	if limit <= 0 {
		limit = 200
	}

	dbPath := bcfg.DBPath
	if dbPath == "" {
		tmpl, ok := browserPaths[browser]
		if !ok {
			return nil, fmt.Errorf("browser_history: unsupported browser %q", browser)
		}
		expanded, err := fsutil.ExpandHome(fmt.Sprintf(tmpl, profile))
		if err != nil {
			return nil, fmt.Errorf("browser_history: expand path: %w", err)
		}
		dbPath = expanded
	} else {
		expanded, err := fsutil.ExpandHome(dbPath)
		if err != nil {
			return nil, fmt.Errorf("browser_history: expand path: %w", err)
		}
		dbPath = expanded
	}

	if _, err := os.Stat(dbPath); err != nil {
		return nil, fmt.Errorf("browser_history: DB not found at %s: %w", dbPath, err)
	}

	// Copy DB to temp file to avoid "database is locked" from browser process.
	tmpPath, err := copyToTemp(dbPath)
	if err != nil {
		return nil, fmt.Errorf("browser_history: copy DB: %w", err)
	}
	defer os.Remove(tmpPath)

	return queryHistory(ctx, tmpPath, limit)
}

// copyToTemp duplicates src into a temp file and returns its path.
func copyToTemp(src string) (string, error) {
	homeDir, _ := os.UserHomeDir()
	cacheDir := filepath.Join(homeDir, ".trace-hub", "cache")
	_ = os.MkdirAll(cacheDir, 0750)

	tmp, err := os.CreateTemp(cacheDir, "browser_history_*.db")
	if err != nil {
		return "", err
	}
	defer tmp.Close()

	f, err := os.Open(src)
	if err != nil {
		os.Remove(tmp.Name())
		return "", err
	}
	defer f.Close()

	if _, err := io.Copy(tmp, f); err != nil {
		os.Remove(tmp.Name())
		return "", err
	}

	return tmp.Name(), nil
}

type historyRow struct {
	VisitID   int64
	URL       string
	Title     string
	VisitTime int64 // Chromium epoch (microseconds since 1601-01-01)
}

// chromiumEpochOffset is the difference in microseconds between 1601-01-01 and 1970-01-01.
const chromiumEpochOffset = int64(11644473600 * 1e6)

func queryHistory(ctx context.Context, dbPath string, limit int) ([]collector.CollectedItem, error) {
	db, err := sql.Open("sqlite3", dbPath+"?mode=ro&_journal=WAL")
	if err != nil {
		return nil, err
	}
	defer db.Close()

	rows, err := db.QueryContext(ctx, `
		SELECT v.id, u.url, COALESCE(u.title,''), v.visit_time
		FROM visits v
		JOIN urls u ON v.url = u.id
		ORDER BY v.visit_time DESC
		LIMIT ?`, limit)
	if err != nil {
		return nil, fmt.Errorf("query history: %w", err)
	}
	defer rows.Close()

	var items []collector.CollectedItem
	for rows.Next() {
		if ctx.Err() != nil {
			return items, ctx.Err()
		}

		var row historyRow
		if err := rows.Scan(&row.VisitID, &row.URL, &row.Title, &row.VisitTime); err != nil {
			continue
		}

		occurredAt := time.UnixMicro(row.VisitTime - chromiumEpochOffset).UTC()
		payload, _ := json.Marshal(row)

		items = append(items, collector.CollectedItem{
			ExternalID:  fmt.Sprintf("%d", row.VisitID),
			Title:       row.Title,
			URL:         row.URL,
			OccurredAt:  occurredAt,
			PayloadJSON: string(payload),
			Metadata: map[string]any{
				"url":   row.URL,
				"title": row.Title,
			},
		})
	}

	return items, rows.Err()
}
