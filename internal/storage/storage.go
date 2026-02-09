package storage

import (
	"context"
	"time"
)

type Item struct {
	// Meta
	ID            string    `json:"id"`
	SchemaName    string    `json:"schema_name"`
	SchemaVersion string    `json:"schema_version"`
	SiteSlug      string    `json:"site_slug"`
	URL           string    `json:"url"`
	ScrapedAt     time.Time `json:"scraped_at"`
	Dirty         bool      `json:"dirty"`
	// Data
	Data any `json:"data"`
}

type Storage interface {
	Save(context.Context, Item) error
	GetItemByID(context.Context, string) (Item, error)

	Close() error
}
