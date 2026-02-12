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

func (s *SQLiteStorage) Close() error {
	return s.db.Close()
}
