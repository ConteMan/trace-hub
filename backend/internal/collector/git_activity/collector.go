package git_activity

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/conteman/trace-hub/internal/collector"
	"github.com/conteman/trace-hub/internal/model"
	"github.com/conteman/trace-hub/internal/pkg/fsutil"
)

// Config holds decoded config_json for a git_activity source.
type Config struct {
	Roots             []string `json:"roots"`
	MaxRepos          int      `json:"max_repos"`
	MaxCommitsPerRepo int      `json:"max_commits_per_repo"`
}

// commitEntry holds parsed git log data.
type commitEntry struct {
	Hash       string
	AuthorName string
	AuthorDate time.Time
	Subject    string
	RepoPath   string
	RepoName   string
}

// Collector scans git repos under configured roots and reads recent commits.
type Collector struct{}

func New() *Collector { return &Collector{} }

func (c *Collector) Name() string       { return "Git Activity" }
func (c *Collector) SourceType() string { return model.SourceTypeGitActivity }

func (c *Collector) Collect(ctx context.Context, cfg collector.SourceConfig) ([]collector.CollectedItem, error) {
	var gcfg Config
	if err := json.Unmarshal([]byte(cfg.RawJSON), &gcfg); err != nil {
		return nil, fmt.Errorf("git_activity: decode config: %w", err)
	}

	if len(gcfg.Roots) == 0 {
		return nil, nil
	}

	maxRepos := gcfg.MaxRepos
	if maxRepos <= 0 {
		maxRepos = 50
	}

	maxCommits := gcfg.MaxCommitsPerRepo
	if maxCommits <= 0 {
		maxCommits = 20
	}

	// Check git is available.
	if _, err := exec.LookPath("git"); err != nil {
		return nil, fmt.Errorf("git_activity: git binary not found in PATH")
	}

	var repos []string
	for _, root := range gcfg.Roots {
		expanded, err := fsutil.ExpandHome(root)
		if err != nil {
			continue
		}
		found, err := findGitRepos(expanded, 3)
		if err != nil {
			continue
		}
		repos = append(repos, found...)
		if len(repos) >= maxRepos {
			repos = repos[:maxRepos]
			break
		}
	}

	var items []collector.CollectedItem
	for _, repoPath := range repos {
		if ctx.Err() != nil {
			return items, ctx.Err()
		}

		commits, err := readCommits(ctx, repoPath, maxCommits)
		if err != nil {
			// Skip repos that throw errors (e.g. detached HEAD).
			continue
		}

		for _, c := range commits {
			payload, _ := json.Marshal(c)
			items = append(items, collector.CollectedItem{
				ExternalID:  c.Hash,
				Title:       c.Subject,
				URL:         "",
				OccurredAt:  c.AuthorDate,
				PayloadJSON: string(payload),
				Metadata: map[string]any{
					"hash":        c.Hash,
					"author_name": c.AuthorName,
					"repo_name":   c.RepoName,
					"repo_path":   c.RepoPath,
					"subject":     c.Subject,
				},
			})
		}
	}

	return items, nil
}

// findGitRepos discovers .git directories up to maxDepth levels below root.
func findGitRepos(root string, maxDepth int) ([]string, error) {
	var repos []string
	err := walk(root, 0, maxDepth, &repos)
	return repos, err
}

func walk(dir string, depth, maxDepth int, repos *[]string) error {
	if depth > maxDepth {
		return nil
	}

	gitDir := filepath.Join(dir, ".git")
	if fi, err := os.Stat(gitDir); err == nil && fi.IsDir() {
		*repos = append(*repos, dir)
		return nil // don't recurse into git repos
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil // ignore permission errors
	}

	for _, e := range entries {
		if !e.IsDir() || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		walk(filepath.Join(dir, e.Name()), depth+1, maxDepth, repos)
	}

	return nil
}

// readCommits runs git log and parses the output.
func readCommits(ctx context.Context, repoPath string, n int) ([]commitEntry, error) {
	cmd := exec.CommandContext(ctx,
		"git", "-C", repoPath,
		"log",
		"--format=%H|%ae|%an|%aI|%s",
		fmt.Sprintf("-n%d", n),
		"--no-merges",
	)

	out, err := cmd.Output()
	if err != nil {
		return nil, err
	}

	repoName := filepath.Base(repoPath)
	var commits []commitEntry

	scanner := bufio.NewScanner(strings.NewReader(string(out)))
	for scanner.Scan() {
		line := scanner.Text()
		parts := strings.SplitN(line, "|", 5)
		if len(parts) < 5 {
			continue
		}

		t, err := time.Parse(time.RFC3339, parts[3])
		if err != nil {
			continue
		}

		commits = append(commits, commitEntry{
			Hash:       parts[0],
			AuthorName: parts[2],
			AuthorDate: t.UTC(),
			Subject:    parts[4],
			RepoPath:   repoPath,
			RepoName:   repoName,
		})
	}

	return commits, scanner.Err()
}
