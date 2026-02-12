package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
	"zest/internal/config"
	"zest/internal/orchestrator"
	"zest/internal/storage"

	"github.com/gin-gonic/gin"
)

// mockStorage implements storage.Storage for testing.
type mockStorage struct {
	items              []storage.Item
	siteConfigs        map[string]config.SiteConfig
	err                error
	lastParams         storage.GetItemsParams
	saveSiteConfigCalls int
	lastSaveSiteConfig config.SiteConfig
}

func (m *mockStorage) Save(_ context.Context, _ storage.Item) error {
	return nil
}

func (m *mockStorage) GetItemByID(_ context.Context, id string) (storage.Item, error) {
	for _, item := range m.items {
		if item.ID == id {
			return item, nil
		}
	}
	return storage.Item{}, storage.ErrNotFound
}

func (m *mockStorage) GetItems(_ context.Context, params storage.GetItemsParams) ([]storage.Item, error) {
	m.lastParams = params
	if m.err != nil {
		return nil, m.err
	}
	return m.items, nil
}

func (m *mockStorage) GetSiteConfig(_ context.Context, slug string) (config.SiteConfig, error) {
	if m.siteConfigs != nil {
		if cfg, ok := m.siteConfigs[slug]; ok {
			return cfg, nil
		}
	}
	return config.SiteConfig{}, storage.ErrNotFound
}

func (m *mockStorage) ListSiteConfigs(_ context.Context) ([]config.SiteConfig, error) {
	if m.siteConfigs == nil {
		return nil, nil
	}
	configs := make([]config.SiteConfig, 0, len(m.siteConfigs))
	for _, cfg := range m.siteConfigs {
		configs = append(configs, cfg)
	}
	return configs, nil
}

func (m *mockStorage) SaveSiteConfig(_ context.Context, cfg config.SiteConfig) error {
	m.saveSiteConfigCalls++
	m.lastSaveSiteConfig = cfg
	return nil
}

func (m *mockStorage) Close() error {
	return nil
}

func init() {
	gin.SetMode(gin.TestMode)
}

func newTestServer(mock *mockStorage) *Server {
	q := orchestrator.NewMemoryQueue(10)
	orch := orchestrator.NewOrchestrator(q, nil, mock)
	return NewServer(orch, mock)
}

func TestHandleGetItems_Empty(t *testing.T) {
	mock := &mockStorage{items: []storage.Item{}}
	srv := newTestServer(mock)

	req := httptest.NewRequest(http.MethodGet, "/v1/items", nil)
	w := httptest.NewRecorder()
	srv.router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}

	var body map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	items := body["items"].([]any)
	if len(items) != 0 {
		t.Fatalf("expected 0 items, got %d", len(items))
	}
	if int(body["count"].(float64)) != 0 {
		t.Fatal("expected count 0")
	}
	if int(body["limit"].(float64)) != 50 {
		t.Fatal("expected default limit 50")
	}
	if int(body["offset"].(float64)) != 0 {
		t.Fatal("expected default offset 0")
	}
}

func TestHandleGetItems_WithItems(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	mock := &mockStorage{
		items: []storage.Item{
			{
				ID:            "abc123",
				SchemaName:    "event",
				SchemaVersion: "1.0",
				SiteSlug:      "test-site",
				URL:           "https://example.com/1",
				ScrapedAt:     now,
				Data:          map[string]any{"title": "Test Event"},
			},
			{
				ID:            "def456",
				SchemaName:    "event",
				SchemaVersion: "1.0",
				SiteSlug:      "test-site",
				URL:           "https://example.com/2",
				ScrapedAt:     now,
				Data:          map[string]any{"title": "Another Event"},
			},
		},
	}
	srv := newTestServer(mock)

	req := httptest.NewRequest(http.MethodGet, "/v1/items", nil)
	w := httptest.NewRecorder()
	srv.router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}

	var body map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	items := body["items"].([]any)
	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}
	if int(body["count"].(float64)) != 2 {
		t.Fatalf("expected count 2, got %v", body["count"])
	}

	first := items[0].(map[string]any)
	if first["id"] != "abc123" {
		t.Fatalf("expected first item id abc123, got %v", first["id"])
	}
	if first["schema_name"] != "event" {
		t.Fatalf("expected schema_name event, got %v", first["schema_name"])
	}

	data := first["data"].(map[string]any)
	if data["title"] != "Test Event" {
		t.Fatalf("expected title 'Test Event', got %v", data["title"])
	}
}

func TestHandleGetItems_QueryParams(t *testing.T) {
	mock := &mockStorage{items: []storage.Item{}}
	srv := newTestServer(mock)

	req := httptest.NewRequest(http.MethodGet, "/v1/items?schema_name=event&site_slug=my-site&limit=10&offset=20", nil)
	w := httptest.NewRecorder()
	srv.router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}

	if mock.lastParams.SchemaName != "event" {
		t.Fatalf("expected schema_name 'event', got %q", mock.lastParams.SchemaName)
	}
	if mock.lastParams.SiteSlug != "my-site" {
		t.Fatalf("expected site_slug 'my-site', got %q", mock.lastParams.SiteSlug)
	}
	if mock.lastParams.Limit != 10 {
		t.Fatalf("expected limit 10, got %d", mock.lastParams.Limit)
	}
	if mock.lastParams.Offset != 20 {
		t.Fatalf("expected offset 20, got %d", mock.lastParams.Offset)
	}

	var body map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if int(body["limit"].(float64)) != 10 {
		t.Fatalf("expected limit 10 in response, got %v", body["limit"])
	}
	if int(body["offset"].(float64)) != 20 {
		t.Fatalf("expected offset 20 in response, got %v", body["offset"])
	}
}

func TestHandleGetItems_StorageError(t *testing.T) {
	mock := &mockStorage{err: fmt.Errorf("database connection lost")}
	srv := newTestServer(mock)

	req := httptest.NewRequest(http.MethodGet, "/v1/items", nil)
	w := httptest.NewRecorder()
	srv.router.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected status 500, got %d", w.Code)
	}

	var body map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if body["error"] != "database connection lost" {
		t.Fatalf("expected error message 'database connection lost', got %v", body["error"])
	}
}

func TestHandleGetStatus(t *testing.T) {
	mock := &mockStorage{}
	srv := newTestServer(mock)

	req := httptest.NewRequest(http.MethodGet, "/admin/status", nil)
	w := httptest.NewRecorder()
	srv.router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}

	var body orchestrator.Status
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if body.ActiveWorkers != 0 {
		t.Fatalf("expected active_workers 0, got %d", body.ActiveWorkers)
	}
	if body.TotalDone != 0 {
		t.Fatalf("expected total_done 0, got %d", body.TotalDone)
	}
	if body.QueueLen != 0 {
		t.Fatalf("expected queue_len 0, got %d", body.QueueLen)
	}
}

func TestHandleGetItemByID_Success(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	mock := &mockStorage{
		items: []storage.Item{
			{
				ID:            "abc123",
				SchemaName:    "event",
				SchemaVersion: "1.0",
				SiteSlug:      "test-site",
				URL:           "https://example.com/1",
				ScrapedAt:     now,
				Data:          map[string]any{"title": "Test Event"},
			},
		},
	}
	srv := newTestServer(mock)

	req := httptest.NewRequest(http.MethodGet, "/v1/items/abc123", nil)
	w := httptest.NewRecorder()
	srv.router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}

	var body map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if body["id"] != "abc123" {
		t.Fatalf("expected id abc123, got %v", body["id"])
	}
	data := body["data"].(map[string]any)
	if data["title"] != "Test Event" {
		t.Fatalf("expected title 'Test Event', got %v", data["title"])
	}
}

func TestHandleGetItemByID_NotFound(t *testing.T) {
	mock := &mockStorage{items: []storage.Item{}}
	srv := newTestServer(mock)

	req := httptest.NewRequest(http.MethodGet, "/v1/items/nonexistent", nil)
	w := httptest.NewRecorder()
	srv.router.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected status 404, got %d", w.Code)
	}
}

func TestHandleListSiteConfigs_Success(t *testing.T) {
	mock := &mockStorage{
		siteConfigs: map[string]config.SiteConfig{
			"test-site": {
				Slug:        "test-site",
				Name:        "Test Site",
				TargetModel: "event",
				Fetcher:     "http",
				Version:     "1.0",
			},
		},
	}
	srv := newTestServer(mock)

	req := httptest.NewRequest(http.MethodGet, "/admin/sites", nil)
	w := httptest.NewRecorder()
	srv.router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}

	var body map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	sites := body["sites"].([]any)
	if len(sites) != 1 {
		t.Fatalf("expected 1 site, got %d", len(sites))
	}
	site := sites[0].(map[string]any)
	if site["slug"] != "test-site" {
		t.Fatalf("expected slug test-site, got %v", site["slug"])
	}
}

func TestHandleGetSiteConfig_Success(t *testing.T) {
	mock := &mockStorage{
		siteConfigs: map[string]config.SiteConfig{
			"test-site": {
				Slug:        "test-site",
				Name:        "Test Site",
				TargetModel: "event",
				Fetcher:     "http",
				Version:     "1.0",
			},
		},
	}
	srv := newTestServer(mock)

	req := httptest.NewRequest(http.MethodGet, "/admin/sites/test-site", nil)
	w := httptest.NewRecorder()
	srv.router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}

	var body map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if body["slug"] != "test-site" {
		t.Fatalf("expected slug test-site, got %v", body["slug"])
	}
}

func TestHandleGetSiteConfig_NotFound(t *testing.T) {
	mock := &mockStorage{}
	srv := newTestServer(mock)

	req := httptest.NewRequest(http.MethodGet, "/admin/sites/nonexistent", nil)
	w := httptest.NewRecorder()
	srv.router.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected status 404, got %d", w.Code)
	}
}

func TestHandleSaveSiteConfig_Success(t *testing.T) {
	mock := &mockStorage{}
	srv := newTestServer(mock)

	body := `{"slug":"new-site","name":"New Site","target_model":"event","fetcher":"http","version":"1.0","indexing":{},"detail":{"entry_selector":"","fields":[]}}`
	req := httptest.NewRequest(http.MethodPut, "/admin/sites/new-site", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	srv.router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d, body: %s", w.Code, w.Body.String())
	}
	if mock.saveSiteConfigCalls != 1 {
		t.Fatalf("expected SaveSiteConfig to be called once, got %d", mock.saveSiteConfigCalls)
	}
	if mock.lastSaveSiteConfig.Slug != "new-site" || mock.lastSaveSiteConfig.Name != "New Site" {
		t.Fatalf("expected SaveSiteConfig to be called with slug=new-site, name=New Site, got slug=%q name=%q",
			mock.lastSaveSiteConfig.Slug, mock.lastSaveSiteConfig.Name)
	}
}

func TestHandleSaveSiteConfig_SlugMismatch(t *testing.T) {
	mock := &mockStorage{}
	srv := newTestServer(mock)

	body := `{"slug":"other-site","name":"New Site","target_model":"event","fetcher":"http","version":"1.0","indexing":{},"detail":{"entry_selector":"","fields":[]}}`
	req := httptest.NewRequest(http.MethodPut, "/admin/sites/new-site", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	srv.router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d, body: %s", w.Code, w.Body.String())
	}
	if mock.saveSiteConfigCalls != 0 {
		t.Fatalf("expected SaveSiteConfig not to be called, got %d calls", mock.saveSiteConfigCalls)
	}
}

func TestHandleEnqueueIndex_Success(t *testing.T) {
	mock := &mockStorage{
		siteConfigs: map[string]config.SiteConfig{
			"test-site": {
				Slug:        "test-site",
				Name:        "Test Site",
				TargetModel: "event",
				Fetcher:     "http",
				Version:     "1.0",
			},
		},
	}
	srv := newTestServer(mock)

	body := `{"site_slug":"test-site","url":"https://example.com/events"}`
	req := httptest.NewRequest(http.MethodPost, "/admin/jobs/index", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	srv.router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d, body: %s", w.Code, w.Body.String())
	}

	var resp map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if resp["status"] != "enqueued" {
		t.Fatalf("expected status enqueued, got %v", resp["status"])
	}
	if _, ok := resp["job_id"]; !ok {
		t.Fatal("expected job_id in response")
	}
}

func TestHandleEnqueueIndex_SiteNotFound(t *testing.T) {
	mock := &mockStorage{}
	srv := newTestServer(mock)

	body := `{"site_slug":"nonexistent","url":"https://example.com/events"}`
	req := httptest.NewRequest(http.MethodPost, "/admin/jobs/index", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	srv.router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d, body: %s", w.Code, w.Body.String())
	}
}

func TestHandleEnqueueScrape_Success(t *testing.T) {
	mock := &mockStorage{
		siteConfigs: map[string]config.SiteConfig{
			"test-site": {
				Slug:        "test-site",
				Name:        "Test Site",
				TargetModel: "event",
				Fetcher:     "http",
				Version:     "1.0",
			},
		},
	}
	srv := newTestServer(mock)

	body := `{"site_slug":"test-site","url":"https://example.com/event/123"}`
	req := httptest.NewRequest(http.MethodPost, "/admin/jobs/scrape", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	srv.router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d, body: %s", w.Code, w.Body.String())
	}

	var resp map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if resp["status"] != "enqueued" {
		t.Fatalf("expected status enqueued, got %v", resp["status"])
	}
	if _, ok := resp["job_id"]; !ok {
		t.Fatal("expected job_id in response")
	}
}

func TestHandleEnqueueScrape_SiteNotFound(t *testing.T) {
	mock := &mockStorage{}
	srv := newTestServer(mock)

	body := `{"site_slug":"nonexistent","url":"https://example.com/event/123"}`
	req := httptest.NewRequest(http.MethodPost, "/admin/jobs/scrape", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	srv.router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d, body: %s", w.Code, w.Body.String())
	}
}
