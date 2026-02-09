package storage

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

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

	query := `
		CREATE TABLE IF NOT EXISTS items (
			id TEXT PRIMARY KEY,
			schema_name TEXT NOT NULL,
			schema_version TEXT NOT NULL,
			site_slug TEXT NOT NULL,
			url TEXT NOT NULL,
			scraped_at TEXT NOT NULL,
			data TEXT NOT NULL
		)
	`

	_, err = db.Exec(query)
	if err != nil {
		return nil, fmt.Errorf("failed to create table: %w", err)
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

func (s *SQLiteStorage) Close() error {
	return s.db.Close()
}
