package scraper

import (
	"context"
	"fmt"
	"zest/internal/provider"
	"zest/internal/storage"
)

type ConfigManager struct {
	Configs map[string]SiteConfig
}

func NewConfigManager(s storage.Storage) (*ConfigManager, error) {
	cm := &ConfigManager{
		Configs: make(map[string]SiteConfig),
	}

	configs, err := s.ListSiteConfigs(context.Background())
	if err != nil {
		return nil, fmt.Errorf("failed to list site configs: %w", err)
	}

	for _, cfg := range configs {
		cm.Configs[cfg.Slug] = cfg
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
