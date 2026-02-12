package config

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v2"
)

// LoadFromYAMLDir reads all YAML files from a directory and returns the parsed configs.
// Used by the import-configs CLI command.
func LoadFromYAMLDir(dir string) ([]SiteConfig, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("failed to read config directory: %w", err)
	}

	var configs []SiteConfig
	for _, entry := range entries {
		ext := filepath.Ext(entry.Name())
		if ext != ".yaml" && ext != ".yml" {
			continue
		}

		path := filepath.Join(dir, entry.Name())
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("failed to read config file %s: %w", path, err)
		}

		var cfg SiteConfig
		if err := yaml.Unmarshal(data, &cfg); err != nil {
			return nil, fmt.Errorf("failed to unmarshal config file %s: %w", path, err)
		}

		configs = append(configs, cfg)
	}

	return configs, nil
}

// SiteConfig defines the configuration for a scrapable site.
type SiteConfig struct {
	Slug        string `json:"slug" yaml:"slug"`
	Name        string `json:"name" yaml:"name"`
	TargetModel string `json:"target_model" yaml:"target_model"`
	BaseURL     string `json:"base_url" yaml:"base_url"`
	Fetcher     string `json:"fetcher" yaml:"fetcher"`
	Version     string `json:"version" yaml:"version"`

	Indexing IndexingConfig `json:"indexing" yaml:"indexing"`
	Detail   DetailConfig   `json:"detail" yaml:"detail"`
}

// IndexingConfig defines selectors for index/list pages.
type IndexingConfig struct {
	EntrySelector     string `json:"entry_selector" yaml:"entry_selector"`
	ContainerSelector string `json:"container_selector" yaml:"container_selector"`
	NameSelector      string `json:"name_selector" yaml:"name_selector"`
	URLSelector       string `json:"url_selector" yaml:"url_selector"`
	NextURLSelector   string `json:"next_url_selector" yaml:"next_url_selector"`
}

// DetailConfig defines selectors for detail pages.
type DetailConfig struct {
	EntrySelector string        `json:"entry_selector" yaml:"entry_selector"`
	Fields        []FieldConfig `json:"fields" yaml:"fields"`
}

// FieldConfig defines a single field to extract from a detail page.
type FieldConfig struct {
	Name     string `json:"name" yaml:"name"`
	Selector string `json:"selector" yaml:"selector"`
	Attr     string `json:"attr,omitempty" yaml:"attr,omitempty"`
	Regex    string `json:"regex,omitempty" yaml:"regex,omitempty"`
	Format   string `json:"format,omitempty" yaml:"format,omitempty"`
	Default  string `json:"default,omitempty" yaml:"default,omitempty"`
}
