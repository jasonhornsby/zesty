package storage

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"zest/internal/config"

	_ "modernc.org/sqlite"
)

type SQLiteStorage struct {
	db *sql.DB
}

func NewSQLiteStorage(dbPath string) (*SQLiteStorage, error) {
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	queries := []string{
		`CREATE TABLE IF NOT EXISTS items (
			id TEXT PRIMARY KEY,
			schema_name TEXT NOT NULL,
			schema_version TEXT NOT NULL,
			site_slug TEXT NOT NULL,
			url TEXT NOT NULL,
			scraped_at TEXT NOT NULL,
			data TEXT NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS site_configs (
			slug TEXT PRIMARY KEY,
			name TEXT NOT NULL,
			target_model TEXT NOT NULL,
			base_url TEXT,
			fetcher TEXT NOT NULL,
			version TEXT,
			indexing TEXT NOT NULL,
			detail TEXT NOT NULL
		)`,
	}

	for _, query := range queries {
		_, err = db.Exec(query)
		if err != nil {
			return nil, fmt.Errorf("failed to create table: %w", err)
		}
	}

	slog.Info("Database initialized")

	return &SQLiteStorage{db: db}, nil
}

func (s *SQLiteStorage) Save(ctx context.Context, item Item) error {
	jsonData, err := json.Marshal(item.Data)
	if err != nil {
		return fmt.Errorf("failed to marshal data: %w", err)
	}

	scrapedAt := item.ScrapedAt.UTC().Format(time.RFC3339Nano)

	query := `
		INSERT INTO items (id, schema_name, schema_version, site_slug, url, scraped_at, data)
		VALUES (?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
		data = excluded.data,
		scraped_at = excluded.scraped_at
	`

	_, err = s.db.ExecContext(ctx, query, item.ID, item.SchemaName, item.SchemaVersion, item.SiteSlug, item.URL, scrapedAt, jsonData)
	if err != nil {
		return fmt.Errorf("failed to save item: %w", err)
	}

	return nil
}

func (s *SQLiteStorage) GetItemByID(ctx context.Context, id string) (Item, error) {
	slog.Debug("Getting item by ID", "id", id)
	query := `
		SELECT id, schema_name, schema_version, site_slug, url, scraped_at, data
		FROM items
		WHERE id = ?
	`

	row := s.db.QueryRowContext(ctx, query, id)

	var (
		item         Item
		scrapedAtStr string
		dataStr      string
	)

	err := row.Scan(
		&item.ID,
		&item.SchemaName,
		&item.SchemaVersion,
		&item.SiteSlug,
		&item.URL,
		&scrapedAtStr,
		&dataStr,
	)
	if err != nil {
		slog.Debug("Failed to get item", "error", err)
		if errors.Is(err, sql.ErrNoRows) {
			return Item{}, ErrNotFound
		}
		return Item{}, fmt.Errorf("failed to get item: %w", err)
	}

	// Parse scraped_at back into time.Time.
	if scrapedAtStr != "" {
		parsedTime, parseErr := time.Parse(time.RFC3339Nano, scrapedAtStr)
		if parseErr != nil {
			slog.Error("Failed to parse scraped_at", "value", scrapedAtStr, "error", parseErr)
			return Item{}, fmt.Errorf("failed to parse scraped_at: %w", parseErr)
		}
		item.ScrapedAt = parsedTime
	}

	// Unmarshal JSON data into the generic Data field.
	if dataStr != "" {
		if err := json.Unmarshal([]byte(dataStr), &item.Data); err != nil {
			slog.Error("Failed to unmarshal item data", "error", err)
			return Item{}, fmt.Errorf("failed to unmarshal item data: %w", err)
		}
	}

	return item, nil
}

func (s *SQLiteStorage) GetItems(ctx context.Context, params GetItemsParams) ([]Item, error) {
	query := `SELECT id, schema_name, schema_version, site_slug, url, scraped_at, data FROM items WHERE 1=1`
	args := []any{}

	if params.SchemaName != "" {
		query += ` AND schema_name = ?`
		args = append(args, params.SchemaName)
	}
	if params.SiteSlug != "" {
		query += ` AND site_slug = ?`
		args = append(args, params.SiteSlug)
	}

	query += ` ORDER BY scraped_at DESC`

	limit := params.Limit
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	query += ` LIMIT ?`
	args = append(args, limit)

	if params.Offset > 0 {
		query += ` OFFSET ?`
		args = append(args, params.Offset)
	}

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query items: %w", err)
	}
	defer rows.Close()

	var items []Item
	for rows.Next() {
		var (
			item         Item
			scrapedAtStr string
			dataStr      string
		)

		if err := rows.Scan(
			&item.ID,
			&item.SchemaName,
			&item.SchemaVersion,
			&item.SiteSlug,
			&item.URL,
			&scrapedAtStr,
			&dataStr,
		); err != nil {
			return nil, fmt.Errorf("failed to scan item: %w", err)
		}

		if scrapedAtStr != "" {
			parsedTime, parseErr := time.Parse(time.RFC3339Nano, scrapedAtStr)
			if parseErr != nil {
				slog.Error("Failed to parse scraped_at", "value", scrapedAtStr, "error", parseErr)
				return nil, fmt.Errorf("failed to parse scraped_at: %w", parseErr)
			}
			item.ScrapedAt = parsedTime
		}

		if dataStr != "" {
			if err := json.Unmarshal([]byte(dataStr), &item.Data); err != nil {
				slog.Error("Failed to unmarshal item data", "error", err)
				return nil, fmt.Errorf("failed to unmarshal item data: %w", err)
			}
		}

		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration error: %w", err)
	}

	return items, nil
}

func (s *SQLiteStorage) GetSiteConfig(ctx context.Context, slug string) (config.SiteConfig, error) {
	query := `
		SELECT slug, name, target_model, base_url, fetcher, version, indexing, detail
		FROM site_configs
		WHERE slug = ?
	`
	row := s.db.QueryRowContext(ctx, query, slug)

	var (
		cfg          config.SiteConfig
		indexingJSON string
		detailJSON   string
	)

	err := row.Scan(
		&cfg.Slug,
		&cfg.Name,
		&cfg.TargetModel,
		&cfg.BaseURL,
		&cfg.Fetcher,
		&cfg.Version,
		&indexingJSON,
		&detailJSON,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return config.SiteConfig{}, ErrNotFound
		}
		return config.SiteConfig{}, fmt.Errorf("failed to get site config: %w", err)
	}

	if err := json.Unmarshal([]byte(indexingJSON), &cfg.Indexing); err != nil {
		return config.SiteConfig{}, fmt.Errorf("failed to unmarshal indexing config: %w", err)
	}
	if err := json.Unmarshal([]byte(detailJSON), &cfg.Detail); err != nil {
		return config.SiteConfig{}, fmt.Errorf("failed to unmarshal detail config: %w", err)
	}

	return cfg, nil
}

func (s *SQLiteStorage) ListSiteConfigs(ctx context.Context) ([]config.SiteConfig, error) {
	query := `
		SELECT slug, name, target_model, base_url, fetcher, version, indexing, detail
		FROM site_configs
		ORDER BY slug
	`
	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to list site configs: %w", err)
	}
	defer rows.Close()

	var configs []config.SiteConfig
	for rows.Next() {
		var (
			cfg          config.SiteConfig
			indexingJSON string
			detailJSON   string
		)

		if err := rows.Scan(
			&cfg.Slug,
			&cfg.Name,
			&cfg.TargetModel,
			&cfg.BaseURL,
			&cfg.Fetcher,
			&cfg.Version,
			&indexingJSON,
			&detailJSON,
		); err != nil {
			return nil, fmt.Errorf("failed to scan site config: %w", err)
		}

		if err := json.Unmarshal([]byte(indexingJSON), &cfg.Indexing); err != nil {
			return nil, fmt.Errorf("failed to unmarshal indexing config: %w", err)
		}
		if err := json.Unmarshal([]byte(detailJSON), &cfg.Detail); err != nil {
			return nil, fmt.Errorf("failed to unmarshal detail config: %w", err)
		}

		configs = append(configs, cfg)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration error: %w", err)
	}

	return configs, nil
}

func (s *SQLiteStorage) SaveSiteConfig(ctx context.Context, cfg config.SiteConfig) error {
	indexingJSON, err := json.Marshal(cfg.Indexing)
	if err != nil {
		return fmt.Errorf("failed to marshal indexing config: %w", err)
	}
	detailJSON, err := json.Marshal(cfg.Detail)
	if err != nil {
		return fmt.Errorf("failed to marshal detail config: %w", err)
	}

	query := `
		INSERT INTO site_configs (slug, name, target_model, base_url, fetcher, version, indexing, detail)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(slug) DO UPDATE SET
		name = excluded.name,
		target_model = excluded.target_model,
		base_url = excluded.base_url,
		fetcher = excluded.fetcher,
		version = excluded.version,
		indexing = excluded.indexing,
		detail = excluded.detail
	`

	_, err = s.db.ExecContext(ctx, query,
		cfg.Slug,
		cfg.Name,
		cfg.TargetModel,
		cfg.BaseURL,
		cfg.Fetcher,
		cfg.Version,
		indexingJSON,
		detailJSON,
	)
	if err != nil {
		return fmt.Errorf("failed to save site config: %w", err)
	}

	return nil
}

func (s *SQLiteStorage) Close() error {
	return s.db.Close()
}
