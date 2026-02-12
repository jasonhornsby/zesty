// Package api provides the REST API for Zest.
//
// @title Zest API
// @version 1.0
// @description Event scraper/indexer REST API
// @host localhost:8080
// @BasePath /
package api

import (
	"zest/internal/config"
	"zest/internal/orchestrator"
	"zest/internal/storage"
)

// itemsListResponse is the response for GET /v1/items
type itemsListResponse struct {
	Items  []storage.Item `json:"items"`
	Count  int            `json:"count"`
	Limit  int            `json:"limit"`
	Offset int            `json:"offset"`
}

// sitesListResponse is the response for GET /admin/sites
type sitesListResponse struct {
	Sites []config.SiteConfig `json:"sites"`
}

// saveSiteResponse is the response for PUT /admin/sites/:slug
type saveSiteResponse struct {
	Slug   string `json:"slug"`
	Status string `json:"status"`
}

// jobResponse is the response for POST /admin/jobs/index and POST /admin/jobs/scrape
type jobResponse struct {
	JobID  string `json:"job_id"`
	Status string `json:"status"`
}

// errorResponse is the standard error response
type errorResponse struct {
	Error string `json:"error"`
}

// statusResponse is the response for GET /admin/status (alias for orchestrator.Status)
type statusResponse orchestrator.Status
