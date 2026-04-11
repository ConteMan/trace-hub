package github

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"time"

	"github.com/conteman/trace-hub/internal/collector"
	"github.com/conteman/trace-hub/internal/model"
)

const maxPages = 20

// Config holds decoded config_json for a github_stars source.
type Config struct {
	Username string `json:"username"`
	Token    string `json:"token"`
	PerPage  int    `json:"per_page"`
}

// Collector fetches starred repositories from GitHub.
type Collector struct{}

func New() *Collector { return &Collector{} }

func (c *Collector) Name() string       { return "GitHub Stars" }
func (c *Collector) SourceType() string { return model.SourceTypeGitHubStars }

func (c *Collector) Collect(ctx context.Context, cfg collector.SourceConfig) ([]collector.CollectedItem, error) {
	var gcfg Config
	if err := json.Unmarshal([]byte(cfg.RawJSON), &gcfg); err != nil {
		return nil, fmt.Errorf("github: decode config: %w", err)
	}

	if gcfg.Username == "" {
		return nil, fmt.Errorf("github: username not configured")
	}

	perPage := gcfg.PerPage
	if perPage <= 0 {
		perPage = 100
	}

	client := &http.Client{Timeout: 30 * time.Second}

	var all []collector.CollectedItem
	nextURL := fmt.Sprintf("https://api.github.com/users/%s/starred?per_page=%d&page=1&sort=created&direction=desc", gcfg.Username, perPage)

	for page := 0; page < maxPages && nextURL != ""; page++ {
		if ctx.Err() != nil {
			return all, ctx.Err()
		}

		items, next, err := fetchPage(ctx, client, nextURL, gcfg.Token)
		if err != nil {
			return nil, err
		}
		all = append(all, items...)
		nextURL = next

		// If we got fewer items than per_page, we've reached the last page.
		if len(items) < perPage {
			break
		}
	}
	return all, nil
}

type starredRepo struct {
	ID          int64  `json:"id"`
	FullName    string `json:"full_name"`
	HTMLURL     string `json:"html_url"`
	Description string `json:"description"`
	Language    string `json:"language"`
}

var linkNextRE = regexp.MustCompile(`<([^>]+)>;\s*rel="next"`)

func fetchPage(ctx context.Context, client *http.Client, url, token string) ([]collector.CollectedItem, string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, "", err
	}
	req.Header.Set("Accept", "application/vnd.github.star+json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, "", fmt.Errorf("github request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, "", fmt.Errorf("github API status %d", resp.StatusCode)
	}

	// Parse Link header for next page URL.
	var nextURL string
	if link := resp.Header.Get("Link"); link != "" {
		if m := linkNextRE.FindStringSubmatch(link); len(m) == 2 {
			nextURL = m[1]
		}
	}

	var repos []struct {
		Repo      starredRepo `json:"repo"`
		StarredAt time.Time   `json:"starred_at"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&repos); err != nil {
		return nil, "", fmt.Errorf("decode response: %w", err)
	}

	var items []collector.CollectedItem
	for _, r := range repos {
		raw, _ := json.Marshal(r)
		items = append(items, collector.CollectedItem{
			ExternalID:  fmt.Sprintf("%d", r.Repo.ID),
			Title:       r.Repo.FullName,
			URL:         r.Repo.HTMLURL,
			OccurredAt:  r.StarredAt,
			PayloadJSON: string(raw),
			Metadata: map[string]any{
				"full_name":   r.Repo.FullName,
				"html_url":    r.Repo.HTMLURL,
				"description": r.Repo.Description,
				"language":    r.Repo.Language,
			},
		})
	}
	return items, nextURL, nil
}
