# Zest Architecture

This document describes the main structs, interfaces, and how the scraper pipeline fits together.

---

## High-Level Flow

**Single-page (detail) scrape:**

```
CLI (scrape <slug> <url>)
    → ConfigManager (load config by slug, resolve fetcher)
    → Fetcher (fetch HTML)
    → GenericEngine (parse HTML with config → model)
    → schema.DataValidator (sanitize + validate)
    → JSON output
```

**Index/list page (discover URLs):** The indexer can be used separately to parse a listing page and get item URLs (and optional next-page URL) for later detail fetches. Not yet wired into the CLI.

```
HTML (index page) + SiteConfig
    → GenericIndexer.Index(html, config)
    → IndexResult (Items() []IndexItem, NextURL() string)
```

---

## Packages and Components

### 1. `cmd/scraper` — Entry Point

| Item | Type | Description |
|------|------|-------------|
| `main` | — | Defines the `zest` CLI with a `scrape` subcommand. Wires: `ConfigManager` → `Fetcher` → `GenericEngine` → JSON. |

**Flow in main:** Load config by slug → get fetcher by name → `fetcher.Fetch(ctx, url)` → `engine.Parse(html, config)` → marshal result to JSON.

---

### 2. `internal/provider` — Fetching HTML

| Item | Type | Description |
|------|------|-------------|
| **Fetcher** | interface | `Fetch(ctx context.Context, url string) (string, error)` and `Close() error`. Implementations return raw HTML. |
| **HTTPFetcher** | struct | Implements `Fetcher`. Uses `net/http`; suitable for static or simple pages. |
| **BrowserFetcher** | struct | Implements `Fetcher`. Uses Playwright (headless Chromium) for JS-rendered pages. |

**Relationship:** Both `*HTTPFetcher` and `*BrowserFetcher` satisfy `Fetcher`. The implementation is chosen per site via config (`fetcher: "http"` or `fetcher: "browser"`).

---

### 3. `internal/scraper` — Config and Parsing

#### Config structs (YAML-driven)

| Struct | Purpose |
|--------|---------|
| **SiteConfig** | Top-level site config: `slug`, `name`, `target_model`, `base_url`, `fetcher`, plus `Indexing` and `Detail`. |
| **IndexingConfig** | How to find list entries on an index page: `entry_selector` (optional scope), `container_selector` (each item), `name_selector`, `url_selector` (e.g. link href), `next_url_selector` (pagination). Used by **GenericIndexer**. |
| **DetailConfig** | How to scrape a single page: `entry_selector`, `fields` (selectors per field). Used by **GenericEngine**. |
| **FieldConfig** | One field: `name`, `selector`, optional `attr`, `regex`, `format`, `default`. |

#### Config loading and fetcher resolution

| Item | Type | Description |
|------|------|-------------|
| **ConfigManager** | struct | Holds `Configs map[string]SiteConfig`. Loads all YAML files from a directory. |
| `NewConfigManager(configDir)` | func | Reads `.yaml`/`.yml` files, unmarshals into `SiteConfig`, keyed by `config.Slug`. |
| `GetConfig(slug)` | method | Returns `(SiteConfig, bool)` for a given slug. |
| `GetFetcher(name)` | method | Returns a `provider.Fetcher` for `"http"` or `"browser"`. |

#### Indexer (list/index pages)

| Item | Type | Description |
|------|------|-------------|
| **GenericIndexer** | struct | Holds a `*schema.DataValidator`. Parses an index/listing HTML page into a list of items (name + URL) and an optional next-page URL. |
| **IndexItem** | struct | A single indexed entry: `Name` (string), `URL` (string). |
| **IndexResult** | struct | Result of indexing: holds `items` and `nextUrl`. Access via `Items() []IndexItem` and `NextURL() string`. |
| `NewGenericIndexer(dv *schema.DataValidator)` | func | Constructs the indexer with the shared validator. |
| `Index(html string, cfg SiteConfig) (IndexResult, error)` | method | Loads HTML with **goquery**, optionally scopes with `cfg.Indexing.EntrySelector`, then finds each item with `ContainerSelector` and extracts name via `NameSelector` (text) and URL via `URLSelector` (e.g. `href`). Also reads `NextURLSelector` for pagination. Returns `IndexResult` or an error. |

**Relationships:**

- `GenericIndexer` uses `SiteConfig.Indexing` only (container/name/url/next selectors). It does not use `Detail` or `TargetModel`. The validator field is currently unused but reserved for future validation of index data.
- Use case: fetch an index page → `indexer.Index(html, config)` → get `result.Items()` and optionally `result.NextURL()` to drive detail fetches and `GenericEngine.Parse` per URL.

#### Parsing engine (detail pages)

| Item | Type | Description |
|------|------|-------------|
| **GenericEngine** | struct | Holds a `*schema.DataValidator`. Parses HTML into a schema-backed model using a `SiteConfig`. |
| `NewGenericEngine(dv *schema.DataValidator)` | func | Constructs the engine with the shared validator. |
| `Parse(html string, cfg SiteConfig) (any, error)` | method | Looks up `cfg.TargetModel` in `schema.ModelRegistry`, builds a model instance, uses **goquery** to extract text/attributes per `Detail.Fields`, hydrates the model via reflection, then runs `validator.Validate(model)`. Returns the populated model or an error. |

**Relationships:**

- `ConfigManager` produces `SiteConfig` and `Fetcher`; it is the link between YAML config and both fetching and parsing.
- `GenericEngine` depends on `schema.ModelRegistry` (to create the right model) and `schema.DataValidator` (to validate after hydration). It does not depend on `ConfigManager`; it only needs a `SiteConfig` and HTML.
- **GenericIndexer** and **GenericEngine** are separate: indexer for list pages (URL discovery), engine for single-page detail parsing into a schema model.

---

### 4. `internal/schema` — Output Models and Validation

#### Models and registry

| Item | Type | Description |
|------|------|-------------|
| **EventSchema** | struct | Output model for events: `Title`, `Description`, `StartTime`, `EndTime`, `VenueName`, `VenueAddress`, `VenueCity`, `Price`. Uses `json` and `validate` struct tags. |
| **ModelRegistry** | `map[string]func() any` | Maps model names (e.g. `"EventSchema"`) to constructors that return a new instance (e.g. `&EventSchema{}`). Used by `GenericEngine` to create the target model for `SiteConfig.TargetModel`. |

#### Sanitization and validation

| Item | Type | Description |
|------|------|-------------|
| **SanitizeStruct(v interface{})** | func | Takes a pointer to a struct; cleans string fields (trim, normalize whitespace, strip non-graphic runes). Recurses into nested structs; skips `time.Time`. |
| **Validator** | interface | `Validate(any) error`. Not used directly; `DataValidator` is the concrete implementation. |
| **ValidationError** | struct | Single error: `Field`, `Value`, `Tag`, `Param`, `Message`. |
| **DataValidator** | struct | Wraps `go-playground/validator`. Uses JSON tag names for fields; supports custom rules (e.g. `is-future` for dates). |
| `NewDataValidator()` | func | Builds a `*DataValidator` and registers custom validations. |
| `Validate(s any) []ValidationError` | method | First runs `SanitizeStruct(s)`, then runs the validator. Returns a slice of `ValidationError` (or `nil`). |

**Relationships:**

- `GenericEngine` calls `DataValidator.Validate(model)` after hydrating the model. Validation therefore runs on the same struct that was filled from the scraped HTML.
- `DataValidator.Validate` internally calls `SanitizeStruct`, so every validated model is sanitized first.

---

## Data Flow (End-to-End)

1. **Config:** `ConfigManager` loads YAMLs; each file becomes a `SiteConfig` keyed by `slug`. The config specifies `target_model` (e.g. `EventSchema`), `fetcher` (`http` or `browser`), and `detail.fields` (selectors and options per field).

2. **Fetch:** CLI gets `SiteConfig` by slug and a `Fetcher` via `ConfigManager.GetFetcher(config.Fetcher)`. `fetcher.Fetch(ctx, url)` returns the HTML string.

3. **Parse:** `GenericEngine.Parse(html, config)`:
   - Resolves the model type from `schema.ModelRegistry[config.TargetModel]` and creates an instance.
   - Uses goquery with `config.Detail.Fields` to extract text/attributes (and optional regex) into a `map[string]string`.
   - Hydrates the model via reflection (matching config field names to struct `json` tags), including type handling for string, int, float64, and `time.Time`.
   - Calls `validator.Validate(model)` (which sanitizes then validates).
   - Returns the model or an error.

4. **Output:** CLI marshals the returned model to indented JSON and prints it.

**Index path (not in CLI yet):** For an index/listing page, `GenericIndexer.Index(html, config)` uses `config.Indexing` (container, name, URL, next-page selectors) to produce an `IndexResult`. Call `result.Items()` for `[]IndexItem` (each with `Name` and `URL`) and `result.NextURL()` for pagination. A typical full flow would be: fetch index URL → indexer → for each item URL (and optionally next page), fetch and run `GenericEngine.Parse` to get one model per detail page.

---

## Dependency Diagram

```
                    main (cmd/scraper)
                         |
         +---------------+---------------+
         |               |               |
         v               v               v
   ConfigManager    provider.Fetcher   GenericEngine
         |               ^                    |
         |               |                    |
   SiteConfig      HTTPFetcher /        schema.DataValidator
   (from YAML)     BrowserFetcher             |
         |               |                    |
         |               |              GenericIndexer
         |               |                    |
         +----------------+-------------------+
                          |
                          v
                  schema.ModelRegistry
                  schema.EventSchema (etc.)
```

- **ConfigManager** owns config loading and fetcher creation; **main** uses it to get `SiteConfig` and `Fetcher`.
- **GenericEngine** depends only on **schema** (ModelRegistry, DataValidator) and **SiteConfig**; it does not depend on **ConfigManager** or **provider**.
- **GenericIndexer** uses **SiteConfig.Indexing** and the same **schema.DataValidator**; it produces **IndexResult** (slice of **IndexItem** + optional next URL). Not yet used in **main**.
- **Fetcher** is used only in **main** (and tests); the scraper engine and indexer are agnostic to how the HTML was obtained.

---

## Summary Table

| Layer | Key types | Role |
|-------|-----------|------|
| **CLI** | — | Orchestrates config load, fetch, parse, JSON output. |
| **Provider** | `Fetcher`, `HTTPFetcher`, `BrowserFetcher` | Fetch raw HTML by URL. |
| **Scraper** | `SiteConfig`, `ConfigManager`, `GenericEngine`, `GenericIndexer`, `IndexItem`, `IndexResult` | Load site configs, resolve fetcher; **GenericEngine** parses detail HTML into a schema model; **GenericIndexer** parses index HTML into a list of name/URL items and optional next-page URL. |
| **Schema** | `EventSchema`, `ModelRegistry`, `DataValidator`, `SanitizeStruct` | Define output shapes, create instances by name, sanitize and validate. |

This should be enough to see how config, fetching, indexing, parsing, and validation connect and where to extend (e.g. new fetchers, new models, indexer wired into CLI for full index→detail flows, or new fields in config).
