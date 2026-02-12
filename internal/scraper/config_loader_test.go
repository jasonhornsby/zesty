package scraper

import (
	"context"
	"path/filepath"
	"runtime"
	"testing"
	"zest/internal/config"
	"zest/internal/storage"
)

// assertEqual fails the test if got != want, with a clear message.
func assertEqual[T comparable](t *testing.T, got, want T, msg string) {
	t.Helper()
	if got != want {
		t.Fatalf("%s: got %v, want %v", msg, got, want)
	}
}

func storageWithConfig(t *testing.T, cfg config.SiteConfig) storage.Storage {
	t.Helper()
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "test.db")

	s, err := storage.NewSQLiteStorage(dbPath)
	if err != nil {
		t.Fatalf("Failed to create storage: %v", err)
	}

	if err := s.SaveSiteConfig(context.Background(), cfg); err != nil {
		s.Close()
		t.Fatalf("Failed to seed config: %v", err)
	}

	return s
}

func storageEmpty(t *testing.T) storage.Storage {
	t.Helper()
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "test.db")

	s, err := storage.NewSQLiteStorage(dbPath)
	if err != nil {
		t.Fatalf("Failed to create storage: %v", err)
	}

	return s
}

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

func TestConfigManager_LoadFromStorage(t *testing.T) {
	cfg := bennettsLaneConfig()
	s := storageWithConfig(t, cfg)
	defer s.Close()

	cm, err := NewConfigManager(s)
	if err != nil {
		t.Fatalf("Failed to create config manager: %v", err)
	}

	got, ok := cm.GetConfig("bennetts-lane-jazz-club")
	if !ok {
		t.Fatal("Config not found: bennetts-lane-jazz-club")
	}

	assertEqual(t, got.Name, "Bennett's Lane Jazz Club", "config name")
}

func TestConfigManager_EmptyStorage(t *testing.T) {
	s := storageEmpty(t)
	defer s.Close()

	cm, err := NewConfigManager(s)
	if err != nil {
		t.Fatalf("Failed to create config manager: %v", err)
	}

	_, ok := cm.GetConfig("any-slug")
	if ok {
		t.Fatal("expected GetConfig to return false for empty storage")
	}
}

func TestConfigManager_MultipleConfigs(t *testing.T) {
	cfg1 := bennettsLaneConfig()
	cfg2 := bennettsLaneConfig()
	cfg2.Slug = "other-site"
	cfg2.Name = "Other Site"

	s := storageEmpty(t)
	defer s.Close()

	ctx := context.Background()
	if err := s.SaveSiteConfig(ctx, cfg1); err != nil {
		t.Fatalf("SaveSiteConfig 1 failed: %v", err)
	}
	if err := s.SaveSiteConfig(ctx, cfg2); err != nil {
		t.Fatalf("SaveSiteConfig 2 failed: %v", err)
	}

	cm, err := NewConfigManager(s)
	if err != nil {
		t.Fatalf("Failed to create config manager: %v", err)
	}

	got1, ok1 := cm.GetConfig("bennetts-lane-jazz-club")
	if !ok1 {
		t.Fatal("Config 1 not found")
	}
	assertEqual(t, got1.Name, "Bennett's Lane Jazz Club", "config 1 name")

	got2, ok2 := cm.GetConfig("other-site")
	if !ok2 {
		t.Fatal("Config 2 not found")
	}
	assertEqual(t, got2.Name, "Other Site", "config 2 name")
}

func TestConfigManager_GetFetcher(t *testing.T) {
	s := storageEmpty(t)
	defer s.Close()

	cm, err := NewConfigManager(s)
	if err != nil {
		t.Fatalf("Failed to create config manager: %v", err)
	}

	httpFetcher, err := cm.GetFetcher("http")
	if err != nil {
		t.Fatalf("GetFetcher(http) failed: %v", err)
	}
	if httpFetcher == nil {
		t.Fatal("expected http fetcher, got nil")
	}

	_, err = cm.GetFetcher("unknown")
	if err == nil {
		t.Fatal("expected error for unknown fetcher")
	}
}

func TestConfigManager_LoadFromYAMLImport(t *testing.T) {
	// Simulate import-configs: load from YAML dir, save to DB, then load via ConfigManager
	_, filename, _, _ := runtime.Caller(0)
	testDir := filepath.Join(filepath.Dir(filename), "test_configs")

	configs, err := config.LoadFromYAMLDir(testDir)
	if err != nil {
		t.Fatalf("LoadFromYAMLDir failed: %v", err)
	}
	if len(configs) == 0 {
		t.Skip("no configs in test_configs")
	}

	s := storageEmpty(t)
	defer s.Close()

	ctx := context.Background()
	for _, cfg := range configs {
		if err := s.SaveSiteConfig(ctx, cfg); err != nil {
			t.Fatalf("SaveSiteConfig failed: %v", err)
		}
	}

	cm, err := NewConfigManager(s)
	if err != nil {
		t.Fatalf("NewConfigManager failed: %v", err)
	}

	// At least bennetts-lane-jazz-club should be present
	got, ok := cm.GetConfig("bennetts-lane-jazz-club")
	if !ok {
		t.Fatal("Config bennetts-lane-jazz-club not found after YAML import")
	}
	assertEqual(t, got.Name, "Bennett's Lane Jazz Club", "config name from YAML import")
}
