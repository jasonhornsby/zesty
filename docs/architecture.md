# Zest Architecture — LLM Entry Point

**Implemented:** YAML-driven scraper CLI that fetches HTML, parses detail pages into schema-backed models, sanitizes/validates, and outputs JSON. Indexer exists for list pages but is not wired into the CLI.

---

## Implemented Flow

**Detail scrape (CLI):**
`scrape <slug> <url>` → ConfigManager (load config by slug, resolve fetcher) → Fetcher (HTTP or Playwright) → GenericEngine (goquery + config → model) → schema.DataValidator (sanitize + validate) → JSON.

**Index (library only):** `GenericIndexer.Index(html, config)` → `IndexResult`: `Items() []IndexItem` (Name, URL), `NextURL() string`. Not in CLI.

---

## Packages & Key Types

| Package | Implemented |
|---------|-------------|
| **cmd/scraper** | CLI: `scrape` subcommand; wires ConfigManager → Fetcher → GenericEngine → JSON. |
| **internal/provider** | `Fetcher` interface; `HTTPFetcher`, `BrowserFetcher`. Chosen by config (`fetcher: "http"` \| `"browser"`). |
| **internal/scraper** | **Config:** `SiteConfig` (slug, target_model, base_url, fetcher, Indexing, Detail), `IndexingConfig`, `DetailConfig`, `FieldConfig`. **Loader:** `ConfigManager` (load YAML dir, `GetConfig(slug)`, `GetFetcher(name)`). **Indexer:** `GenericIndexer` + `IndexItem`, `IndexResult`; uses `Indexing` selectors (entry, container, name, url, next). **Engine:** `GenericEngine.Parse(html, config)` → model via ModelRegistry + Detail.Fields + reflection; then `DataValidator.Validate(model)`. |
| **internal/schema** | **Models:** `EventSchema` (Title, Description, StartTime, EndTime, Venue*, Price); `ModelRegistry` (name → constructor). **Validation:** `SanitizeStruct` (trim, normalize, strip non-graphic); `DataValidator` (go-playground/validator, custom rules e.g. `is-future`); `Validate(s)` runs sanitize then validate, returns `[]ValidationError`. |

---

## Dependencies

- **main** uses ConfigManager (SiteConfig + Fetcher) and GenericEngine (schema-agnostic given HTML + config).
- **GenericEngine** depends on schema: ModelRegistry, DataValidator; no dependency on ConfigManager or provider.
- **GenericIndexer** uses SiteConfig.Indexing and DataValidator; produces IndexResult; not used in main.
- **Fetcher** used only in main (and tests); engine/indexer are HTML-in, result-out.

---

## Not Yet Wired

- Indexer → CLI: no `scrape index` or index→detail loop in CLI.
- Indexer’s validator field is reserved; index data is not validated today.
