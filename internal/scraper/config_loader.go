package scraper

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"zest/internal/provider"

	"gopkg.in/yaml.v2"
)

type ConfigManager struct {
	Configs map[string]SiteConfig
}

func NewConfigManager(configDir string) (*ConfigManager, error) {
	cm := &ConfigManager{
		Configs: make(map[string]SiteConfig),
	}

	files, err := os.ReadDir(configDir)
	if err != nil {
		log.Fatalf("Failed to read config directory: %v", err)
	}

	for _, file := range files {
		if filepath.Ext(file.Name()) != ".yaml" && filepath.Ext(file.Name()) != ".yml" {
			fmt.Println("Skipping file", file.Name(), "not a yaml or yml file")
			continue
		}

		path := filepath.Join(configDir, file.Name())
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("failed to read config file: %v", err)
		}

		var config SiteConfig
		err = yaml.Unmarshal(data, &config)
		if err != nil {
			return nil, fmt.Errorf("failed to unmarshal config file: %v", err)
		}

		cm.Configs[config.Slug] = config
	}

	return cm, nil
}

func (cm *ConfigManager) GetConfig(slug string) (SiteConfig, bool) {
	config, ok := cm.Configs[slug]
	return config, ok
}

// TODO: Maybe move this to a provider package
func (cm *ConfigManager) GetFetcher(name string) (provider.Fetcher, error) {
	switch name {
	case "http":
		return provider.NewHTTPFetcher(), nil
	case "browser":
		bf, err := provider.NewBrowserFetcher()
		if err != nil {
			return nil, fmt.Errorf("failed to create browser fetcher: %w", err)
		}
		return bf, nil
	default:
		return nil, fmt.Errorf("unknown fetcher: %s", name)
	}
}
