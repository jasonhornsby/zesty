# Zest Architecture — Implemented

Short, code-level view of what actually runs today.

---

## CLI Entry Points (`cmd/scraper`)

- **`zest scrape <slug> <url>`**  
  Uses `scraper.ConfigManager` to load a `SiteConfig` by `slug` from the database, resolves a `Fetcher` (`http`/`browser`), fetches HTML, and runs `GenericEngine.Parse(html, config)` to build a schema-backed model. The model is passed through `schema.DataValidator` (sanitize + validate) and printed as pretty JSON to stdout.

- **`zest index <slug> <start-url>`**  
  Builds `ConfigManager` (backed by storage), `GenericEngine`, `GenericIndexer`, a `schema.DataValidator`, an in‑memory `Queue`, and a `Worker`, then creates an `Orchestrator`. It seeds a single `index` `Job` for `start-url`, starts N workers, and blocks until the CLI context is cancelled (e.g. Ctrl+C).

- **`zest serve`**  
  Starts the API server with the orchestrator and storage. Uses the same DB-backed `ConfigManager`.

- **`zest import-configs [config-dir]`**  
  Imports YAML config files from a directory into the SQLite database. Run once to migrate existing YAML configs. Default directory is `configs/`.

Key types used here:

- **`SiteConfig` (DB)**: stored in the `site_configs` table (SQLite). Declares target model, fetcher type, and CSS selectors for index/detail pages. Nested `IndexingConfig` and `DetailConfig` are stored as JSON.
- **`Fetcher` interface**: implemented by HTTP / browser-backed fetchers; returns raw HTML for a URL.
- **`GenericEngine` + `GenericIndexer`**: pure HTML-in, data-out components that do not know about the CLI.

---

## API Server (`internal/api`)

Gin-based HTTP server started by `zest serve`. The `Server` struct holds `router`, `orch`, and `storage`; routes are registered in `setupRoutes()`.

**Routes:**

- **`/v1/items`** — GET list items. Query params: `schema_name`, `site_slug`, `limit` (default 50), `offset` (default 0).
- **`/v1/items/:id`** — GET single item by ID.
- **`/admin/status`** — GET orchestrator status (`active_workers`, `total_done`, `queue_len`).
- **`/admin/sites`** — GET list site configs.
- **`/admin/sites/:slug`** — GET or PUT site config.
- **`/admin/jobs/index`** — POST enqueue index job. Body: `{ "site_slug", "url" }`.
- **`/admin/jobs/scrape`** — POST enqueue scrape job. Body: `{ "site_slug", "url" }`.

The jobs API looks up `SiteConfig` via storage and passes `cfg.Version` to `Enqueue`. The API uses `Storage` for items (`GetItems`, `GetItemByID`) and site config CRUD (`GetSiteConfig`, `ListSiteConfigs`, `SaveSiteConfig`).

See [docs/frontend-spec.md](docs/frontend-spec.md) for API usage from the frontend.

---

## Core Orchestrator Types (`internal/orchestrator`)

- **`Job`**  
  Lightweight unit of work: `Job{ID, SiteSlug, Type("index"|"scrape"), URL, Depth, Retries, MaxRetries, CreatedAt}`.  
  `ID` is a deterministic hash of `SiteSlug:URL:SchemaVersion`, used with an in-memory `visited` `sync.Map` to deduplicate work before enqueueing. Including `SchemaVersion` ensures schema changes invalidate cached items.

- **`Queue` interface**  
  Abstracts job transport: `Push(ctx, *Job)`, `Pop(ctx) (*Job, error)`, `Close(ctx)`, `Len() int`.  
  The current implementation is `MemoryQueue`, backed by a buffered `chan Job`, used by the CLI orchestrator. `Len()` is used by `Status()`.

- **`ScrapeResult`**  
  Worker output: `ScrapeResult{JobID, SiteSlug, Type, Index *IndexData, Scrape *ScrapeData, Error string}`.  
  - `IndexData{Items []string, NextURL string}`: URLs discovered from an index page.  
  - `ScrapeData{Model any}`: validated domain model instance from a detail page.

---

## Worker Responsibilities (`Worker`)

- **Dependencies**: `*scraper.ConfigManager`, `*scraper.GenericEngine`, `*scraper.GenericIndexer`.
- **Processing loop (per job)**:
  1. Look up `SiteConfig` via `ConfigManager.GetConfig(job.SiteSlug)`.
  2. Resolve the configured `Fetcher` and `Fetch(ctx, job.URL)` to get HTML.
  3. Branch by `job.Type`:
     - **Index job**: `GenericIndexer.Index(html, config)` → build `IndexData` from item URLs and `NextUrl`.
     - **Scrape job**: `GenericEngine.Parse(html, config)` → build `ScrapeData` with the parsed model.
  4. Attach any error message to `ScrapeResult.Error` instead of panicking; the orchestrator can later add retries or dead-letter handling.

The worker is intentionally stateless beyond its shared dependencies; it can be scaled by simply adding more worker goroutines in the orchestrator.

---

## Orchestrator Behavior (`Orchestrator`)

- **Construction**: `NewOrchestrator(queue Queue, worker *Worker, storage Storage)` creates an `Orchestrator` with:
  - A `Queue` implementation.
  - A single shared `Worker`.
  - A `Storage` implementation (e.g. SQLite) for persisting scraped items.
  - A buffered `resultQueue chan ScrapeResult`.
  - An in-memory `visited sync.Map` for de‑duping jobs by ID.

- **Start / workers**: `Start(ctx, numWorkers)` spins up `numWorkers` goroutines. Each goroutine:
  - Calls `queue.Pop(ctx)` to pull a `Job`.
  - Runs `worker.ProcessJob(job)`.
  - Sends the resulting `ScrapeResult` on `resultQueue`.

- **Enqueue**: `Enqueue(ctx, slug, schemaVersion, jobType, url, depth)` constructs a `Job`, checks `storage.GetItemByID` (skips if item exists and is not `Dirty`), checks `visited` (dedupe), and calls `queue.Push`. Returns `EnqueueResult{JobID, Enqueued}`; `Enqueued` is false when skipped. This ensures the same `(slug, url, schemaVersion)` pair is only processed once, regardless of how many times it is discovered.

- **Status**: `Status()` returns `Status{ActiveWorkers, TotalDone, QueueLen}` for the `/admin/status` API.

- **Result handling**: a listener goroutine consumes `resultQueue`:
  - **On error**: logs and drops the result (retry logic is stubbed for future use).
  - **On index result**: enqueues one `scrape` job per discovered URL, and, if `NextURL` is non-empty, enqueues another `index` job for the next page (with incremented depth for future max-depth policies).
  - **On scrape result**: saves the model to `Storage` (e.g. SQLite `items` table).

Together, these components implement a simple, concurrent crawl: index pages fan out into detail pages and subsequent index pages, while the worker encapsulates all scraping/indexing logic behind clear interfaces.
