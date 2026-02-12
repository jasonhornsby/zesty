package main

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"zest/internal/config"
	"zest/internal/storage"
)

// TestImportConfigsFlow simulate the import-configs command: YAML dir -> DB -> GetSiteConfig
func TestImportConfigsFlow(t *testing.T) {
	dir := t.TempDir()

	yamlContent := `
slug: "imported-site"
name: "Imported Site"
target_model: "EventSchema"
base_url: "https://example.com/"
fetcher: "http"
version: "1"
indexing:
  entry_selector: ".list"
  container_selector: ".item"
  name_selector: ".name"
  url_selector: "a"
  next_url_selector: "a.next"
detail:
  entry_selector: ""
  fields:
    - name: title
      selector: "h1"
`
	configPath := filepath.Join(dir, "imported.yaml")
	if err := os.WriteFile(configPath, []byte(yamlContent), 0644); err != nil {
		t.Fatalf("Failed to write YAML: %v", err)
	}

	configs, err := config.LoadFromYAMLDir(dir)
	if err != nil {
		t.Fatalf("LoadFromYAMLDir failed: %v", err)
	}
	if len(configs) != 1 {
		t.Fatalf("expected 1 config, got %d", len(configs))
	}

	// Save to DB (as import-configs does)
	dbPath := filepath.Join(t.TempDir(), "import_test.db")
	s, err := storage.NewSQLiteStorage(dbPath)
	if err != nil {
		t.Fatalf("NewSQLiteStorage failed: %v", err)
	}
	defer s.Close()

	ctx := context.Background()
	for _, cfg := range configs {
		if err := s.SaveSiteConfig(ctx, cfg); err != nil {
			t.Fatalf("SaveSiteConfig failed: %v", err)
		}
	}

	// Verify via GetSiteConfig
	got, err := s.GetSiteConfig(ctx, "imported-site")
	if err != nil {
		t.Fatalf("GetSiteConfig failed: %v", err)
	}
	if got.Slug != "imported-site" || got.Name != "Imported Site" {
		t.Errorf("got slug=%q name=%q, want imported-site, Imported Site", got.Slug, got.Name)
	}
	if got.Indexing.ContainerSelector != ".item" {
		t.Errorf("indexing.container_selector: got %q, want .item", got.Indexing.ContainerSelector)
	}
}
