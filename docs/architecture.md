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

## Core Orchestrator Types (`internal/orchestrator`)

- **`Job`**  
  Lightweight unit of work: `Job{ID, SiteSlug, Type("index"|"scrape"), URL, Depth, Retries, MaxRetries, CreatedAt}`.  
  `ID` is a deterministic hash of `SiteSlug:URL`, used with an in-memory `visited` `sync.Map` to deduplicate work before enqueueing.

- **`Queue` interface**  
  Abstracts job transport: `Push(ctx, *Job)`, `Pop(ctx) (*Job, error)`, `Close(ctx)`.  
  The current implementation is `MemoryQueue`, backed by a buffered `chan Job`, used by the CLI orchestrator.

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

- **Enqueue**: `Enqueue(ctx, slug, jobType, url, depth)` constructs a `Job`, checks `visited` (dedupe), and calls `queue.Push`. This ensures the same `(slug, url)` pair is only processed once, regardless of how many times it is discovered.

- **Result handling**: a listener goroutine consumes `resultQueue`:
  - **On error**: logs and drops the result (retry logic is stubbed for future use).
  - **On index result**: enqueues one `scrape` job per discovered URL, and, if `NextURL` is non-empty, enqueues another `index` job for the next page (with incremented depth for future max-depth policies).
  - **On scrape result**: saves the model to `Storage` (e.g. SQLite `items` table).

Together, these components implement a simple, concurrent crawl: index pages fan out into detail pages and subsequent index pages, while the worker encapsulates all scraping/indexing logic behind clear interfaces.
