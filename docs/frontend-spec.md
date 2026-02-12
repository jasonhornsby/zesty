# Zest Frontend Specification

This document defines the technology stack, design system, and best practices for the Zest frontend. It is intended for AI agents and developers implementing the UI.

---

## Technology Stack

| Category | Choice |
|----------|--------|
| **Framework** | React 19 + TypeScript (strict mode) |
| **Build tool** | Vite |
| **Styling** | Tailwind CSS with CSS variables for design tokens |
| **Components** | shadcn/ui for all common UI components; add missing components via `npx shadcn@latest add <component>`—never create shadcn-style components by hand |
| **Data fetching** | TanStack Query (React Query) for server state, URL-based filters/pagination |
| **Routing** | React Router v7 (or TanStack Router if preferred for type-safe routes) |
| **Structure** | Feature-based folders (`components/`, `hooks/`, `pages/`, `services/`, `types/`) |

---

## Design System

### shadcn/ui

- **Mandatory for all common components.** Use the shadcn CLI to add missing components—never create shadcn components manually.
- **Workflow:** Run `npx shadcn@latest add <component>` first, then customize in the source file if needed.
- The agent must never hand-write a shadcn-style component; always import via CLI first.
- **CLI rule:** Missing component? Run `npx shadcn@latest add <component>`. Never create shadcn components from scratch. Adjustments to behavior/styling are allowed in the generated source after import.

### Visual guidelines

- **Color palette:** System colors for text, icons, dividers; accent for primary actions.
- **Typography:** Clear hierarchy, avoid custom gradients.
- **Spacing:** Consistent scale (Tailwind defaults).
- **Component usage:** Build inline cards, carousels, and layouts from shadcn primitives; never implement common components manually.
- **Accessibility:** shadcn/Radix handles ARIA and keyboard nav; extend with semantic HTML where needed.

---

## Agent Development Best Practices

- **Communication:** REST for sync (`/v1/items`, `/admin/status`); consider SSE/WebSockets later for real-time status.
- **Interaction:** Serial/linear for listings; optional ambient status for orchestrator (notify pattern).
- **Human-in-the-loop:** Transparent status (Notify), confirmation before destructive actions (Review).
- **State:** Discriminated unions for async (`loading | success | error`), share filters in URL.

---

## API Integration

### Endpoints

| Method | Path | Description |
|--------|------|-------------|
| GET | `/v1/items` | Paginated items (events) |
| GET | `/admin/status` | Orchestrator status |

### GET /v1/items

**Query parameters:**

| Param | Type | Default | Description |
|-------|------|---------|-------------|
| `schema_name` | string | — | Filter by schema (e.g. `EventSchema`) |
| `site_slug` | string | — | Filter by site slug |
| `limit` | number | 50 | Page size |
| `offset` | number | 0 | Pagination offset |

**Response (200):**

```json
{
  "items": [/* Item[] */],
  "count": 0,
  "limit": 50,
  "offset": 0
}
```

### GET /admin/status

**Response (200):**

```json
{
  "active_workers": 0,
  "total_done": 0,
  "queue_len": 0
}
```

### Type definitions

Reuse types from backend. Define in `types/`:

```typescript
// Item
interface Item {
  id: string;
  schema_name: string;
  schema_version: string;
  site_slug: string;
  url: string;
  scraped_at: string; // ISO 8601
  dirty: boolean;
  data: EventSchema; // or other schema
}

// EventSchema (data shape for event items)
interface EventSchema {
  title: string;
  description: string;
  start_time: string; // ISO 8601
  end_time?: string;  // ISO 8601
  venue_name: string;
  venue_address: string;
  venue_city: string;
  price?: number;
}

// Status
interface Status {
  active_workers: number;
  total_done: number;
  queue_len: number;
}
```

### Error handling

- Display structured error messages using shadcn Alert or similar.
- Support retry patterns for failed requests.
- Use TanStack Query's built-in error and retry states.

---

## Project Structure

```
frontend/
  src/
    components/
      ui/              # shadcn components (Button, Card, etc.)
    hooks/
    pages/
    services/
    types/
```

---

## References

- [shadcn/ui](https://ui.shadcn.com/) — components, theming, installation
- [Integrating AI Agents into Modern UIs](https://forem.com/yahav10/integrating-ai-agents-into-modern-uis-m8)
- [OpenAI UI guidelines](https://developers.openai.com/apps-sdk/concepts/design-guidelines)
