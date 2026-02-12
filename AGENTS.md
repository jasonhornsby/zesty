# AGENTS.md

Agent instructions for the Zest project.

## Project overview

Zest is a web scraper/indexer with a Go backend. It scrapes event listings from configured sites, parses them into structured data (EventSchema), and exposes them via a REST API.

## Setup commands

**Backend (Go):**

- Install deps: `go mod download`
- Build: `go build ./...`
- Run tests: `go test ./...`
- Run API server: `go run ./cmd/scraper serve`
- CLI commands: `go run ./cmd/scraper scrape <slug> <url>`, `go run ./cmd/scraper index <slug> <url>`, `go run ./cmd/scraper import-configs [config-dir]`

**Frontend:**

- See [docs/frontend-spec.md](docs/frontend-spec.md) for full setup, tech stack, and implementation details.

## Frontend implementation

For frontend implementation details—technology stack, design system, shadcn/ui rules, API integration, and project structure—see **[docs/frontend-spec.md](docs/frontend-spec.md)**.
