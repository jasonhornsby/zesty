package scraper

import "zest/internal/config"

// Re-export config types for use by engine, indexer, and orchestrator.
type (
	SiteConfig      = config.SiteConfig
	IndexingConfig  = config.IndexingConfig
	DetailConfig    = config.DetailConfig
	FieldConfig     = config.FieldConfig
)
