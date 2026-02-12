package orchestrator

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"zest/internal/config"
	"zest/internal/schema"
	"zest/internal/scraper"
	"zest/internal/storage"
)

func bennettsLaneConfig() config.SiteConfig {
	return config.SiteConfig{
		Slug:        "bennetts-lane-jazz-club",
		Name:        "Bennett's Lane Jazz Club",
		TargetModel: "EventSchema",
		BaseURL:     "https://thejazzlab.com.au/",
		Fetcher:     "http",
		Version:     "1",
		Indexing: config.IndexingConfig{
			EntrySelector:     ".tribe-events-calendar-list",
			ContainerSelector: ".tribe-events-calendar-list__event",
			NameSelector:      ".tribe-events-calendar-list__event-title",
			URLSelector:       "a.tribe-events-calendar-list__event-title-link",
			NextURLSelector:   "a.tribe-events-c-nav__next",
		},
		Detail: config.DetailConfig{
			EntrySelector: "",
			Fields: []config.FieldConfig{
				{Name: "id", Default: "hmmm"},
				{Name: "title", Selector: "h1.tribe-events-single-event-title"},
				{Name: "description", Selector: ".tribe-events-single-event-description"},
				{Name: "start_time", Selector: ".tribe-event-date-start"},
				{Name: "price", Selector: ".tribe-events-cost", Regex: "([0-9.]+)"},
				{Name: "venue_name", Selector: ".tribe-events-meta-group-venue h2.tribe-events-single-section-title a"},
				{Name: "venue_address", Selector: ".tribe-street-address"},
				{Name: "venue_city", Selector: ".tribe-locality"},
			},
		},
	}
}

func TestWorker_ProcessJob_WithDBConfig(t *testing.T) {
	// Read test HTML from scraper package
	_, filename, _, _ := runtime.Caller(0)
	testDataPath := filepath.Join(filepath.Dir(filename), "..", "scraper", "test_data", "bennets_lane.html")
	html, err := os.ReadFile(testDataPath)
	if err != nil {
		t.Fatalf("Failed to read test HTML: %v", err)
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write(html)
	}))
	defer server.Close()

	// Seed storage with config
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "test.db")
	s, err := storage.NewSQLiteStorage(dbPath)
	if err != nil {
		t.Fatalf("NewSQLiteStorage failed: %v", err)
	}
	defer s.Close()

	ctx := context.Background()
	if err := s.SaveSiteConfig(ctx, bennettsLaneConfig()); err != nil {
		t.Fatalf("SaveSiteConfig failed: %v", err)
	}

	// ConfigManager loads from storage
	cm, err := scraper.NewConfigManager(s)
	if err != nil {
		t.Fatalf("NewConfigManager failed: %v", err)
	}

	validator := schema.NewDataValidator()
	engine := scraper.NewGenericEngine(validator)
	indexer := scraper.NewGenericIndexer(validator)
	worker := NewWorker(cm, engine, indexer)

	// Create scrape job pointing to our test server
	job := NewJob("bennetts-lane-jazz-club", JobTypeScrape, server.URL+"/event/test/", "1", 0)

	result := worker.ProcessJob(job)

	if result.Error != "" {
		t.Fatalf("ProcessJob failed: %s", result.Error)
	}
	if result.Scrape == nil || result.Scrape.Model == nil {
		t.Fatal("expected scrape result with model")
	}

	event, ok := result.Scrape.Model.(*schema.EventSchema)
	if !ok {
		t.Fatalf("expected EventSchema, got %T", result.Scrape.Model)
	}
	if event.Title != "The Radiohead Project" {
		t.Errorf("title: got %q, want The Radiohead Project", event.Title)
	}
}
