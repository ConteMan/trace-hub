package selftest

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const requestIDHeader = "X-Request-ID"

type SmokeReport struct {
	GeneratedAt string         `json:"generated_at"`
	BaseURL     string         `json:"base_url"`
	Passed      bool           `json:"passed"`
	Checks      []SmokeCheck   `json:"checks"`
	Artifacts   SmokeArtifacts `json:"artifacts"`
}

type SmokeArtifacts struct {
	LogFile       string `json:"log_file,omitempty"`
	ScreenshotDir string `json:"screenshot_dir,omitempty"`
	ChecklistFile string `json:"checklist_file,omitempty"`
}

type SmokeCheck struct {
	Name      string `json:"name"`
	Method    string `json:"method"`
	URL       string `json:"url"`
	Passed    bool   `json:"passed"`
	Status    int    `json:"status"`
	RequestID string `json:"request_id,omitempty"`
	Detail    string `json:"detail,omitempty"`
}

type SmokeOptions struct {
	BaseURL       string
	ReportPath    string
	LogFile       string
	ScreenshotDir string
	ChecklistFile string
}

func RunSmoke(opts SmokeOptions, now time.Time) error {
	baseURL := strings.TrimRight(opts.BaseURL, "/")
	expect := BuildFixtureSet(now).Expectations
	client := &http.Client{Timeout: 15 * time.Second}

	report := SmokeReport{
		GeneratedAt: time.Now().UTC().Format(time.RFC3339),
		BaseURL:     baseURL,
		Passed:      true,
		Artifacts: SmokeArtifacts{
			LogFile:       opts.LogFile,
			ScreenshotDir: opts.ScreenshotDir,
			ChecklistFile: opts.ChecklistFile,
		},
	}

	record := func(check SmokeCheck) {
		report.Checks = append(report.Checks, check)
		if !check.Passed {
			report.Passed = false
		}
	}

	record(checkHealth(client, baseURL))
	record(checkSummary(client, baseURL, expect))
	record(checkRecent(client, baseURL))
	record(checkDomains(client, baseURL, expect))
	record(checkEventsPage(client, baseURL, expect))
	record(checkVisitSearch(client, baseURL, expect))
	record(checkEventsSort(client, baseURL))
	record(checkEventsCalendar(client, baseURL, expect))
	record(checkSources(client, baseURL, expect))
	record(checkSourceDescriptors(client, baseURL))
	record(checkSettings(client, baseURL))
	record(checkSyncRuns(client, baseURL, expect))
	record(checkFailedSyncRunsFilter(client, baseURL, expect))
	record(checkRawRecordsBySyncRun(client, baseURL))
	record(checkEventDetail(client, baseURL))
	record(checkRawRecord(client, baseURL, expect))

	if opts.ReportPath != "" {
		if err := writeReport(opts.ReportPath, report); err != nil {
			return err
		}
	}

	if !report.Passed {
		return fmt.Errorf("selftest smoke failed, see %s", opts.ReportPath)
	}
	return nil
}

func checkHealth(client *http.Client, baseURL string) SmokeCheck {
	check := SmokeCheck{Name: "health", Method: http.MethodGet, URL: baseURL + "/health"}
	var payload struct {
		Status string `json:"status"`
	}
	status, reqID, err := getJSON(client, check.URL, &payload)
	check.Status = status
	check.RequestID = reqID
	if err != nil {
		check.Detail = err.Error()
		return check
	}
	if payload.Status != "ok" {
		check.Detail = fmt.Sprintf("unexpected status=%q", payload.Status)
		return check
	}
	check.Passed = true
	return check
}

func checkSummary(client *http.Client, baseURL string, expect Expectations) SmokeCheck {
	check := SmokeCheck{Name: "dashboard-summary", Method: http.MethodGet, URL: baseURL + "/api/dashboard/summary"}
	var payload struct {
		EventsToday int `json:"events_today"`
		Events7D    int `json:"events_7d"`
	}
	status, reqID, err := getJSON(client, check.URL, &payload)
	check.Status = status
	check.RequestID = reqID
	if err != nil {
		check.Detail = err.Error()
		return check
	}
	if payload.EventsToday != expect.EventsToday || payload.Events7D != expect.Events7D {
		check.Detail = fmt.Sprintf("unexpected summary today=%d 7d=%d", payload.EventsToday, payload.Events7D)
		return check
	}
	check.Passed = true
	return check
}

func checkRecent(client *http.Client, baseURL string) SmokeCheck {
	check := SmokeCheck{Name: "dashboard-recent", Method: http.MethodGet, URL: baseURL + "/api/dashboard/recent"}
	var payload []struct {
		EventType string            `json:"event_type"`
		Items     []json.RawMessage `json:"items"`
	}
	status, reqID, err := getJSON(client, check.URL, &payload)
	check.Status = status
	check.RequestID = reqID
	if err != nil {
		check.Detail = err.Error()
		return check
	}
	if len(payload) < 4 {
		check.Detail = fmt.Sprintf("expected >=4 event groups, got %d", len(payload))
		return check
	}
	check.Passed = true
	return check
}

func checkDomains(client *http.Client, baseURL string, expect Expectations) SmokeCheck {
	check := SmokeCheck{Name: "dashboard-domains", Method: http.MethodGet, URL: baseURL + "/api/dashboard/domains"}
	var payload []struct {
		Domain string `json:"domain"`
		Count  int    `json:"count"`
	}
	status, reqID, err := getJSON(client, check.URL, &payload)
	check.Status = status
	check.RequestID = reqID
	if err != nil {
		check.Detail = err.Error()
		return check
	}
	if len(payload) == 0 || payload[0].Domain != expect.TopDomain {
		check.Detail = fmt.Sprintf("unexpected top domain: %+v", payload)
		return check
	}
	check.Passed = true
	return check
}

func checkEventsPage(client *http.Client, baseURL string, expect Expectations) SmokeCheck {
	check := SmokeCheck{Name: "events-page", Method: http.MethodGet, URL: baseURL + "/api/events?page=1&page_size=20"}
	var payload struct {
		Items []json.RawMessage `json:"items"`
		Total int               `json:"total"`
	}
	status, reqID, err := getJSON(client, check.URL, &payload)
	check.Status = status
	check.RequestID = reqID
	if err != nil {
		check.Detail = err.Error()
		return check
	}
	if payload.Total != expect.TotalEvents || len(payload.Items) != expect.TotalEvents {
		check.Detail = fmt.Sprintf("unexpected events total=%d items=%d", payload.Total, len(payload.Items))
		return check
	}
	check.Passed = true
	return check
}

func checkVisitSearch(client *http.Client, baseURL string, expect Expectations) SmokeCheck {
	query := url.Values{}
	query.Set("event_type", "visit")
	query.Set("q", expect.VisitQuery)
	check := SmokeCheck{Name: "events-search", Method: http.MethodGet, URL: baseURL + "/api/events?" + query.Encode()}
	var payload struct {
		Items []json.RawMessage `json:"items"`
		Total int               `json:"total"`
	}
	status, reqID, err := getJSON(client, check.URL, &payload)
	check.Status = status
	check.RequestID = reqID
	if err != nil {
		check.Detail = err.Error()
		return check
	}
	if payload.Total != expect.VisitQueryResult {
		check.Detail = fmt.Sprintf("unexpected visit search total=%d", payload.Total)
		return check
	}
	check.Passed = true
	return check
}

func checkEventsSort(client *http.Client, baseURL string) SmokeCheck {
	query := url.Values{}
	query.Set("page", "1")
	query.Set("page_size", "20")
	query.Set("sort_by", "created_at")
	query.Set("sort_dir", "asc")
	check := SmokeCheck{Name: "events-sort", Method: http.MethodGet, URL: baseURL + "/api/events?" + query.Encode()}
	var payload struct {
		Items []struct {
			ID uint `json:"id"`
		} `json:"items"`
	}
	status, reqID, err := getJSON(client, check.URL, &payload)
	check.Status = status
	check.RequestID = reqID
	if err != nil {
		check.Detail = err.Error()
		return check
	}
	if len(payload.Items) == 0 || payload.Items[0].ID != 8 {
		check.Detail = fmt.Sprintf("unexpected first sorted event: %+v", payload.Items)
		return check
	}
	check.Passed = true
	return check
}

func checkEventsCalendar(client *http.Client, baseURL string, expect Expectations) SmokeCheck {
	query := url.Values{}
	query.Set("from", "2000-01-01T00:00:00Z")
	query.Set("to", "2100-01-01T00:00:00Z")
	query.Set("event_type", "visit")
	query.Set("q", expect.VisitQuery)
	check := SmokeCheck{Name: "events-calendar", Method: http.MethodGet, URL: baseURL + "/api/events/calendar?" + query.Encode()}
	var payload []struct {
		Date  string `json:"date"`
		Count int    `json:"count"`
	}
	status, reqID, err := getJSON(client, check.URL, &payload)
	check.Status = status
	check.RequestID = reqID
	if err != nil {
		check.Detail = err.Error()
		return check
	}
	if len(payload) != 1 || payload[0].Count != expect.VisitQueryResult {
		check.Detail = fmt.Sprintf("unexpected calendar payload: %+v", payload)
		return check
	}
	check.Passed = true
	return check
}

func checkSources(client *http.Client, baseURL string, expect Expectations) SmokeCheck {
	check := SmokeCheck{Name: "sources-list", Method: http.MethodGet, URL: baseURL + "/api/sources"}
	var payload []json.RawMessage
	status, reqID, err := getJSON(client, check.URL, &payload)
	check.Status = status
	check.RequestID = reqID
	if err != nil {
		check.Detail = err.Error()
		return check
	}
	if len(payload) != expect.TotalSources {
		check.Detail = fmt.Sprintf("unexpected sources count=%d", len(payload))
		return check
	}
	check.Passed = true
	return check
}

func checkSourceDescriptors(client *http.Client, baseURL string) SmokeCheck {
	check := SmokeCheck{Name: "source-descriptors", Method: http.MethodGet, URL: baseURL + "/api/source-descriptors"}
	var payload []struct {
		Type                       string `json:"type"`
		DefaultSyncIntervalMinutes int    `json:"default_sync_interval_minutes"`
		Events                     []struct {
			EventType string `json:"event_type"`
		} `json:"events"`
	}
	status, reqID, err := getJSON(client, check.URL, &payload)
	check.Status = status
	check.RequestID = reqID
	if err != nil {
		check.Detail = err.Error()
		return check
	}
	if len(payload) != 4 {
		check.Detail = fmt.Sprintf("unexpected descriptor count=%d", len(payload))
		return check
	}
	for _, item := range payload {
		if item.DefaultSyncIntervalMinutes <= 0 || len(item.Events) == 0 {
			check.Detail = fmt.Sprintf("descriptor missing metadata: %+v", item)
			return check
		}
	}
	check.Passed = true
	return check
}

func checkSettings(client *http.Client, baseURL string) SmokeCheck {
	check := SmokeCheck{Name: "settings", Method: http.MethodGet, URL: baseURL + "/api/settings"}
	var payload struct {
		Settings struct {
			SchedulerEnabled             bool   `json:"scheduler_enabled"`
			SchedulerPollIntervalSeconds int    `json:"scheduler_poll_interval_seconds"`
			LogLevel                     string `json:"log_level"`
		} `json:"settings"`
		Fields []struct {
			Key             string `json:"key"`
			RequiresRestart bool   `json:"requires_restart"`
		} `json:"fields"`
	}
	status, reqID, err := getJSON(client, check.URL, &payload)
	check.Status = status
	check.RequestID = reqID
	if err != nil {
		check.Detail = err.Error()
		return check
	}
	if payload.Settings.LogLevel == "" || payload.Settings.SchedulerPollIntervalSeconds <= 0 || len(payload.Fields) == 0 {
		check.Detail = "settings response missing fields"
		return check
	}
	check.Passed = true
	return check
}

func checkSyncRuns(client *http.Client, baseURL string, expect Expectations) SmokeCheck {
	check := SmokeCheck{Name: "sync-runs", Method: http.MethodGet, URL: baseURL + "/api/sync-runs?page=1&page_size=20"}
	var payload struct {
		Items []struct {
			Status     string `json:"status"`
			Trigger    string `json:"trigger"`
			ErrorCode  string `json:"error_code"`
			ErrorPhase string `json:"error_phase"`
		} `json:"items"`
		Total int `json:"total"`
	}
	status, reqID, err := getJSON(client, check.URL, &payload)
	check.Status = status
	check.RequestID = reqID
	if err != nil {
		check.Detail = err.Error()
		return check
	}
	failed := 0
	hasTrigger := false
	for _, item := range payload.Items {
		if item.Trigger != "" {
			hasTrigger = true
		}
		if item.Status == "failed" {
			failed++
			if item.ErrorCode == "" || item.ErrorPhase == "" {
				check.Detail = fmt.Sprintf("failed sync run missing diagnostics: %+v", item)
				return check
			}
		}
	}
	if payload.Total != expect.SyncRunCount || failed != expect.FailedSyncRuns || !hasTrigger {
		check.Detail = fmt.Sprintf("unexpected sync-runs total=%d failed=%d hasTrigger=%v", payload.Total, failed, hasTrigger)
		return check
	}
	check.Passed = true
	return check
}

func checkFailedSyncRunsFilter(client *http.Client, baseURL string, expect Expectations) SmokeCheck {
	check := SmokeCheck{Name: "sync-runs-filter", Method: http.MethodGet, URL: baseURL + "/api/sync-runs?status=failed&page=1&page_size=20"}
	var payload struct {
		Items []struct {
			Status string `json:"status"`
		} `json:"items"`
		Total int `json:"total"`
	}
	status, reqID, err := getJSON(client, check.URL, &payload)
	check.Status = status
	check.RequestID = reqID
	if err != nil {
		check.Detail = err.Error()
		return check
	}
	if payload.Total != expect.FailedSyncRuns || len(payload.Items) != expect.FailedSyncRuns {
		check.Detail = fmt.Sprintf("unexpected failed filter total=%d items=%d", payload.Total, len(payload.Items))
		return check
	}
	check.Passed = true
	return check
}

func checkRawRecordsBySyncRun(client *http.Client, baseURL string) SmokeCheck {
	check := SmokeCheck{Name: "sync-run-raw-records", Method: http.MethodGet, URL: baseURL + "/api/sync-runs/2001/raw-records?page=1&page_size=20"}
	var payload struct {
		Items []struct {
			SyncRunID uint `json:"sync_run_id"`
		} `json:"items"`
		Total int `json:"total"`
	}
	status, reqID, err := getJSON(client, check.URL, &payload)
	check.Status = status
	check.RequestID = reqID
	if err != nil {
		check.Detail = err.Error()
		return check
	}
	if payload.Total == 0 || payload.Items[0].SyncRunID != 2001 {
		check.Detail = fmt.Sprintf("unexpected raw records by run: %+v", payload)
		return check
	}
	check.Passed = true
	return check
}

func checkEventDetail(client *http.Client, baseURL string) SmokeCheck {
	check := SmokeCheck{Name: "event-detail", Method: http.MethodGet, URL: baseURL + "/api/events/1/detail"}
	var payload struct {
		Event struct {
			ID uint `json:"id"`
		} `json:"event"`
		Source struct {
			ID uint `json:"id"`
		} `json:"source"`
		RawRecord struct {
			ID uint `json:"id"`
		} `json:"raw_record"`
	}
	status, reqID, err := getJSON(client, check.URL, &payload)
	check.Status = status
	check.RequestID = reqID
	if err != nil {
		check.Detail = err.Error()
		return check
	}
	if payload.Event.ID != 1 || payload.Source.ID != 1 || payload.RawRecord.ID == 0 {
		check.Detail = fmt.Sprintf("unexpected event detail: %+v", payload)
		return check
	}
	check.Passed = true
	return check
}

func checkRawRecord(client *http.Client, baseURL string, expect Expectations) SmokeCheck {
	check := SmokeCheck{
		Name:   "raw-record",
		Method: http.MethodGet,
		URL:    fmt.Sprintf("%s/api/raw-records/%d", baseURL, expect.RawRecordID),
	}
	var payload struct {
		ID          uint   `json:"id"`
		PayloadJSON string `json:"payload_json"`
	}
	status, reqID, err := getJSON(client, check.URL, &payload)
	check.Status = status
	check.RequestID = reqID
	if err != nil {
		check.Detail = err.Error()
		return check
	}
	if payload.ID != expect.RawRecordID || !strings.Contains(payload.PayloadJSON, "conteman/trace-hub") {
		check.Detail = fmt.Sprintf("unexpected raw record payload for id=%d", payload.ID)
		return check
	}
	check.Passed = true
	return check
}

func getJSON(client *http.Client, target string, out any) (int, string, error) {
	resp, err := client.Get(target)
	if err != nil {
		return 0, "", err
	}
	defer resp.Body.Close()

	requestID := resp.Header.Get(requestIDHeader)
	if resp.StatusCode >= http.StatusBadRequest {
		return resp.StatusCode, requestID, fmt.Errorf("unexpected http status %d", resp.StatusCode)
	}
	if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
		return resp.StatusCode, requestID, err
	}
	return resp.StatusCode, requestID, nil
}

func writeReport(path string, report SmokeReport) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		return fmt.Errorf("create report dir: %w", err)
	}
	data, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal report: %w", err)
	}
	if err := os.WriteFile(path, data, 0o640); err != nil {
		return fmt.Errorf("write report: %w", err)
	}
	return nil
}
