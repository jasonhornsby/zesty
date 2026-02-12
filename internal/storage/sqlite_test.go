package storage

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"zest/internal/config"
)

func testStorage(t *testing.T) (*SQLiteStorage, func()) {
	t.Helper()
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "test.db")

	s, err := NewSQLiteStorage(dbPath)
	if err != nil {
		t.Fatalf("Failed to create storage: %v", err)
	}

	cleanup := func() {
		s.Close()
		os.RemoveAll(dir)
	}

	return s, cleanup
}

func sampleSiteConfig() config.SiteConfig {
	return config.SiteConfig{
		Slug:        "test-site",
		Name:        "Test Site",
		TargetModel: "EventSchema",
		BaseURL:     "https://example.com/",
		Fetcher:     "http",
		Version:     "1",
		Indexing: config.IndexingConfig{
			EntrySelector:     ".entries",
			ContainerSelector: ".item",
			NameSelector:      ".title",
			URLSelector:       "a.url",
			NextURLSelector:   "a.next",
		},
		Detail: config.DetailConfig{
			EntrySelector: ".main",
			Fields: []config.FieldConfig{
				{Name: "title", Selector: "h1"},
				{Name: "price", Selector: ".price", Regex: "([0-9.]+)"},
				{Name: "link", Selector: "a", Attr: "href"},
			},
		},
	}
}

func TestSaveSiteConfig_GetSiteConfig(t *testing.T) {
	s, cleanup := testStorage(t)
	defer cleanup()
	ctx := context.Background()

	cfg := sampleSiteConfig()

	if err := s.SaveSiteConfig(ctx, cfg); err != nil {
		t.Fatalf("SaveSiteConfig failed: %v", err)
	}

	got, err := s.GetSiteConfig(ctx, cfg.Slug)
	if err != nil {
		t.Fatalf("GetSiteConfig failed: %v", err)
	}

	if got.Slug != cfg.Slug || got.Name != cfg.Name {
		t.Errorf("got slug=%q name=%q, want slug=%q name=%q", got.Slug, got.Name, cfg.Slug, cfg.Name)
	}
	if got.Indexing.ContainerSelector != cfg.Indexing.ContainerSelector {
		t.Errorf("indexing.container_selector: got %q, want %q", got.Indexing.ContainerSelector, cfg.Indexing.ContainerSelector)
	}
	if len(got.Detail.Fields) != len(cfg.Detail.Fields) {
		t.Errorf("detail.fields: got %d, want %d", len(got.Detail.Fields), len(cfg.Detail.Fields))
	}
	if len(got.Detail.Fields) > 0 && got.Detail.Fields[0].Name != cfg.Detail.Fields[0].Name {
		t.Errorf("detail.fields[0].name: got %q, want %q", got.Detail.Fields[0].Name, cfg.Detail.Fields[0].Name)
	}
}

func TestGetSiteConfig_NotFound(t *testing.T) {
	s, cleanup := testStorage(t)
	defer cleanup()
	ctx := context.Background()

	_, err := s.GetSiteConfig(ctx, "nonexistent-slug")
	if err == nil {
		t.Fatal("expected error for nonexistent slug")
	}
	if err != nil && err.Error() == "" {
		t.Fatal("expected non-empty error message")
	}
}

func TestListSiteConfigs_Empty(t *testing.T) {
	s, cleanup := testStorage(t)
	defer cleanup()
	ctx := context.Background()

	configs, err := s.ListSiteConfigs(ctx)
	if err != nil {
		t.Fatalf("ListSiteConfigs failed: %v", err)
	}
	if len(configs) != 0 {
		t.Errorf("expected empty list, got %d configs", len(configs))
	}
}

func TestListSiteConfigs_Multiple(t *testing.T) {
	s, cleanup := testStorage(t)
	defer cleanup()
	ctx := context.Background()

	cfg1 := sampleSiteConfig()
	cfg1.Slug = "site-a"
	cfg2 := sampleSiteConfig()
	cfg2.Slug = "site-b"
	cfg2.Name = "Site B"

	if err := s.SaveSiteConfig(ctx, cfg1); err != nil {
		t.Fatalf("SaveSiteConfig 1 failed: %v", err)
	}
	if err := s.SaveSiteConfig(ctx, cfg2); err != nil {
		t.Fatalf("SaveSiteConfig 2 failed: %v", err)
	}

	configs, err := s.ListSiteConfigs(ctx)
	if err != nil {
		t.Fatalf("ListSiteConfigs failed: %v", err)
	}
	if len(configs) != 2 {
		t.Fatalf("expected 2 configs, got %d", len(configs))
	}
	if configs[0].Slug != "site-a" {
		t.Errorf("expected first config slug site-a, got %q", configs[0].Slug)
	}
	if configs[1].Slug != "site-b" {
		t.Errorf("expected second config slug site-b, got %q", configs[1].Slug)
	}
}

func TestSaveSiteConfig_Overwrite(t *testing.T) {
	s, cleanup := testStorage(t)
	defer cleanup()
	ctx := context.Background()

	cfg := sampleSiteConfig()
	cfg.Name = "Original Name"

	if err := s.SaveSiteConfig(ctx, cfg); err != nil {
		t.Fatalf("SaveSiteConfig failed: %v", err)
	}

	cfg.Name = "Updated Name"
	if err := s.SaveSiteConfig(ctx, cfg); err != nil {
		t.Fatalf("SaveSiteConfig overwrite failed: %v", err)
	}

	got, err := s.GetSiteConfig(ctx, cfg.Slug)
	if err != nil {
		t.Fatalf("GetSiteConfig failed: %v", err)
	}
	if got.Name != "Updated Name" {
		t.Errorf("expected overwritten name 'Updated Name', got %q", got.Name)
	}
}

func TestSiteConfig_JSONRoundTrip(t *testing.T) {
	s, cleanup := testStorage(t)
	defer cleanup()
	ctx := context.Background()

	cfg := config.SiteConfig{
		Slug:        "full-config",
		Name:        "Full Config Test",
		TargetModel: "EventSchema",
		BaseURL:     "https://example.com/",
		Fetcher:     "browser",
		Version:     "2",
		Indexing: config.IndexingConfig{
			EntrySelector:     "e",
			ContainerSelector: "c",
			NameSelector:      "n",
			URLSelector:       "u",
			NextURLSelector:   "nu",
		},
		Detail: config.DetailConfig{
			EntrySelector: "de",
			Fields: []config.FieldConfig{
				{Name: "f1", Selector: "s1"},
				{Name: "f2", Selector: "s2", Attr: "href"},
				{Name: "f3", Selector: "s3", Regex: "([0-9]+)"},
				{Name: "f4", Selector: "s4", Format: "date"},
				{Name: "f5", Selector: "s5", Default: "fallback"},
			},
		},
	}

	if err := s.SaveSiteConfig(ctx, cfg); err != nil {
		t.Fatalf("SaveSiteConfig failed: %v", err)
	}

	got, err := s.GetSiteConfig(ctx, cfg.Slug)
	if err != nil {
		t.Fatalf("GetSiteConfig failed: %v", err)
	}

	if got.Slug != cfg.Slug || got.Name != cfg.Name || got.Fetcher != cfg.Fetcher {
		t.Errorf("got %+v, want %+v", got, cfg)
	}
	if got.Indexing != cfg.Indexing {
		t.Errorf("indexing: got %+v, want %+v", got.Indexing, cfg.Indexing)
	}
	if len(got.Detail.Fields) != len(cfg.Detail.Fields) {
		t.Fatalf("fields count: got %d, want %d", len(got.Detail.Fields), len(cfg.Detail.Fields))
	}
	for i := range cfg.Detail.Fields {
		expected := cfg.Detail.Fields[i]
		actual := got.Detail.Fields[i]
		if actual.Name != expected.Name || actual.Selector != expected.Selector ||
			actual.Attr != expected.Attr || actual.Regex != expected.Regex ||
			actual.Format != expected.Format || actual.Default != expected.Default {
			t.Errorf("fields[%d]: got %+v, want %+v", i, actual, expected)
		}
	}
}
