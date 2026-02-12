package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadFromYAMLDir_Empty(t *testing.T) {
	dir := t.TempDir()

	configs, err := LoadFromYAMLDir(dir)
	if err != nil {
		t.Fatalf("LoadFromYAMLDir failed: %v", err)
	}
	if len(configs) != 0 {
		t.Errorf("expected empty configs, got %d", len(configs))
	}
}

func TestLoadFromYAMLDir_ValidYAML(t *testing.T) {
	dir := t.TempDir()

	yamlContent := `
slug: "test-site"
name: "Test Site"
target_model: "EventSchema"
base_url: "https://example.com/"
fetcher: "http"
version: "1"
indexing:
  entry_selector: ".entries"
  container_selector: ".item"
  name_selector: ".title"
  url_selector: "a"
  next_url_selector: "a.next"
detail:
  entry_selector: ""
  fields:
    - name: title
      selector: "h1"
`
	path := filepath.Join(dir, "test.yaml")
	if err := os.WriteFile(path, []byte(yamlContent), 0644); err != nil {
		t.Fatalf("Failed to write test config: %v", err)
	}

	configs, err := LoadFromYAMLDir(dir)
	if err != nil {
		t.Fatalf("LoadFromYAMLDir failed: %v", err)
	}
	if len(configs) != 1 {
		t.Fatalf("expected 1 config, got %d", len(configs))
	}
	if configs[0].Slug != "test-site" {
		t.Errorf("slug: got %q, want test-site", configs[0].Slug)
	}
	if configs[0].Indexing.ContainerSelector != ".item" {
		t.Errorf("indexing.container_selector: got %q, want .item", configs[0].Indexing.ContainerSelector)
	}
	if len(configs[0].Detail.Fields) != 1 || configs[0].Detail.Fields[0].Name != "title" {
		t.Errorf("detail.fields: got %+v", configs[0].Detail.Fields)
	}
}

func TestLoadFromYAMLDir_InvalidYAML(t *testing.T) {
	dir := t.TempDir()

	path := filepath.Join(dir, "bad.yaml")
	if err := os.WriteFile(path, []byte("slug: [invalid: yaml: here"), 0644); err != nil {
		t.Fatalf("Failed to write test config: %v", err)
	}

	_, err := LoadFromYAMLDir(dir)
	if err == nil {
		t.Fatal("expected error for invalid YAML")
	}
}

func TestLoadFromYAMLDir_SkipsNonYAML(t *testing.T) {
	dir := t.TempDir()

	// Create a .txt file - should be skipped
	if err := os.WriteFile(filepath.Join(dir, "readme.txt"), []byte("not yaml"), 0644); err != nil {
		t.Fatalf("Failed to write file: %v", err)
	}

	configs, err := LoadFromYAMLDir(dir)
	if err != nil {
		t.Fatalf("LoadFromYAMLDir failed: %v", err)
	}
	if len(configs) != 0 {
		t.Errorf("expected 0 configs (skip non-yaml), got %d", len(configs))
	}
}
