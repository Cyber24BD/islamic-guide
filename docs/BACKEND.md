# Islamic Guide — Backend Architecture

The shared Go backend for **Islamic Guide** (ইসলামিক সহায়িকা). One backend runs on Windows, Linux, and Android.

> **Status:** architecture only — no code exists yet.
> **Companion docs:** [CROSS_PLATFORM.md](CROSS_PLATFORM.md) (shells, platform contract, build) · [FRONTEND.md](FRONTEND.md) (UI) · [STRUCTURE.md](STRUCTURE.md) (file map).

---

## 1. Stack & boundaries

| Concern | Choice | Notes |
|---|---|---|
| Language | Go 1.26+ | Module `islamic-guide` |
| Database | SQLite via `github.com/mattn/go-sqlite3` (CGO) | WAL, foreign keys, `busy_timeout=5000`, `synchronous=NORMAL`, `SetMaxOpenConns(1)` |
| Full-text search | FTS5 (build tag `sqlite_fts5` on desktop **and** Android) | `LIKE` fallback if tag missing; Bangla/Arabic normalization on index + query |
| Secret storage API | `internal/kernel/secrets` | OS keychain on desktop, Keystore-backed on Android, `0600` fallback file; only `key_ref` in DB |
| AI | OpenAI-compatible HTTP client (`internal/ai`) | Streaming, tool loop, approvals, audit/undo |
| MCP | Internal `internal/mcp` | Streamable HTTP server (desktop only) + stdio/http client (all platforms) |
| Local HTTP server | `net/http`, `internal/server` | `127.0.0.1:11437` on desktop; disabled on Android |
| Scheduler | In-process job runner (`internal/kernel/scheduler`) | No external dependency |
| Task runner | Taskfile | `task dev`, `task build`, `task test` |

**Boundary rules**

- `internal/**` is plain Go (`context`, `database/sql`, standard types). It **never imports Wails** and never touches UI concerns.
- Wails service adapters live in `internal/shell/services/<feature>_service.go`: they map DTOs, call feature services, emit events, and return fresh records. No DB work in adapters.
- Features live in `internal/features/<name>/`; shared plumbing and contracts live in `internal/kernel/*`; engines live in `internal/content`, `internal/ai`, `internal/mcp`, `internal/server`. Features never import other features — they use `internal/kernel/ports` interfaces wired in `internal/app/ports.go`. See [STRUCTURE.md](STRUCTURE.md) for the import matrix and the 500-line file rule.
- Adapter methods take plain DTOs and return `(result, error)` — no Go `context` parameters (Wails limitation; adapters use the runtime context).
- Modules never read or write another module's tables; they call the other module's service through a small interface defined where it is used.

---

## 2. Backend components

```mermaid
flowchart TB
    ADP["Wails adapters (internal/shell/services)"] --> RT["Runtime (internal/app)"]
    RT --> REG["Module registry"]

    subgraph MOD["internal/features"]
        Q[quran] --- H[hadith] --- P[prayer] --- D[duas] --- T[tasbih]
        W[worship] --- J[journal] --- C[calendar] --- DY[daily] --- BK[backup]
    end
    REG --> MOD

    RT --> AI["internal/ai<br/>providers · engine · tools · audit · prompts"]
    RT --> MCP["internal/mcp<br/>server + client"]
    RT --> SRV["internal/server<br/>127.0.0.1:11437"]
    RT --> SCH["internal/kernel/scheduler"]
    RT --> CON["internal/content<br/>packs · importer · normalize"]

    MOD --> ST["internal/kernel/store<br/>SQLite + WAL + FTS5 helpers"]
    AI --> ST
    REG --> ST
    AI --> REG
    MCP --> REG
    CON --> MOD
    RT --> SEC["internal/kernel/secrets"]

    ST --> DB[("islamic-guide.db")]
    RT --> FS[("<data dir>/ content · attachments · backups · exports · logs")]
```

---

## 3. Module system

### 3.1 Module interface

```go
package modules

type Module interface {
    Name() string                       // "quran"
    Migrations() []store.Migration      // module-owned SQL, applied in order
    Tools() []ai.Tool                   // operations exposed to AI and MCP
    Start(ctx context.Context) error    // optional background jobs (e.g. prayer reminders)
    Stop(ctx context.Context) error
}
```

- `Registry` holds modules in fixed order, applies their migrations in that order, and starts/stops them.
- Each module exposes a `Service` struct with typed methods (`Search`, `Get`, `List`, `Create`, `Update`, `Delete`, `...`) returning plain structs.
- Validation errors are typed: `ErrNotFound`, `ErrValidation` (with field messages) — the UI and the AI get clear errors.
- Migrations are append-only; never edit an applied migration.

### 3.2 Module catalogue (v0.1, confirmed)

| Module | Package | Owns (tables) | Content & notes |
|---|---|---|---|
| **Quran** | `internal/features/quran` | surahs, ayahs, translations, tafsir (optional packs), bookmarks, reading progress / last read | Bundled core: Arabic text + one Bangla translation; optional packs for more translations/tafsir; FTS5 search |
| **Hadith** | `internal/features/hadith` | collections, books/chapters, hadiths, bookmarks | Bundled or optional packs; FTS5 search; Bangla translation alongside Arabic |
| **Prayer** | `internal/features/prayer` | locations, calculation settings, qibla cache (derived), prayer-time source | Pure-Go prayer-time calculation + great-circle qibla bearing; no stored times needed except cache |
| **Duas & Adhkar** | `internal/features/duas` | categories, duas/adhkar, bookmarks, daily adhkar progress | Arabic + Bangla translation (transliteration where available); bundled core pack |
| **Tasbih** | `internal/features/tasbih` | dhikr presets, sessions, counts, history | Counts persisted on every tap (offline-safe) |
| **Worship tracker** | `internal/features/worship` | ibadah definitions, daily checklist (5 farz, sunnah, witr, tilawat, zikr, fasting…), qaza ledger (which prayer, count, reason), habit tracker + logs + streaks | Powers Home ibadah summary; user-defined extra habits; all history editable |
| **Journal** | `internal/features/journal` | entries, tags, attachments (optional), FTS5 | Reflection/journal with Bangla text search |
| **Calendar** | `internal/features/calendar` | Hijri date mapping data, Islamic observances, user events, reminder rules | Hijri↔Gregorian conversion in Go; events emit reminders |
| **Daily** | `internal/features/daily` | daily ayah/hadith selection per date, saved & read state | Deterministic daily pick (date-seeded from the corpus), shared card on Home, background notification hook |
| **Backup** | `internal/features/backup` | backup runs, backup settings | Zip backup/restore engine, retention, `Target` interface (see §9) |
| **Widgets** | `internal/features/widgets` | `widget_instances` (kind, options, size, theme, desktop bounds, enabled); snapshot files under `<dataDir>/widgets/` (regenerated cache) | Builds widget payloads through ports (prayer, daily, quran, hadith, tasbih, worship, calendar); emits `widgets:updated`; Android precomputes upcoming days + `nextRefreshAt` (§3.6) |

Core packages that are **not** features: `internal/ai` (AI assistant, registers itself into the tool registry), `internal/mcp`, `internal/server`, `internal/kernel/{store,secrets,events,module,tools,ports,packs,scheduler,notify,textnorm}`, `internal/content`, `internal/platform`, `internal/app`, `internal/shell`.

Home (`internal/features/home`) and global search (`internal/features/search`) are aggregate features: they own no tables and call other features through interfaces in `internal/kernel/ports`.

### 3.3 Adding a new feature (module)

Exact file roles and templates are in [STRUCTURE.md](STRUCTURE.md) §3.4 and §11. In short:

1. Create `internal/features/<name>/` with `module.go`, `migrations.go` (+ `migrations/NNNN_*.sql`), `service.go`, `types.go`, one `<domain>.go` per operation group, `tools.go`, `tools_read.go`, `tools_write.go`, tests, and `import_<kind>.go` for each content pack kind it owns.
2. Implement `kernel/module.Module`; register it with one line in `internal/app/wire_features.go`.
3. Add `internal/shell/services/<name>_service.go`, register it in `internal/shell/register.go`, and regenerate bindings.
4. Add `frontend/src/features/<name>/` (`index.ts`, `routes.ts`, `api.ts`, `state/`, `screens/`, `components/`), `frontend/src/lib/api/<name>.ts`, `frontend/src/lib/i18n/bn/<name>.ts`, and one line in `frontend/src/features/registry.ts`.
5. Done — AI, MCP server, audit log, global search, and backup pick it up from the registry.

### 3.4 Tool registration

```go
type ToolKind string

const (
    KindRead   ToolKind = "read"
    KindWrite  ToolKind = "write"
    KindDelete ToolKind = "delete"
)

type Tool struct {
    Name        string          // "quran_search" — snake_case, module prefix
    Description string          // one clear line for the LLM
    Module      string          // "quran"
    Kind        ToolKind
    InputSchema json.RawMessage // strict JSON Schema object, additionalProperties: false
    Handler     func(ctx context.Context, args json.RawMessage) (any, error)
}
```

Rules:

- Name pattern `^[a-z][a-z0-9_]{2,60}$` (valid for MCP and OpenAI function calling).
- Each module provides a standard set: `list`, `get`, `search` (read); `create`, `update` (write); `delete` (delete), plus extra tools for special actions.
- Read handlers never change data. Write/delete handlers call the same service methods as the UI, so validation is identical.
- Tool results are compact JSON: `{"ok":true,"data":...}` or `{"ok":false,"error":"..."}`.
- IDs are integers; dates are ISO strings (`YYYY-MM-DD` or RFC 3339 UTC).

### 3.5 Tool surface (v0.1)

| Module | Read tools | Write tools | Delete tools |
|---|---|---|---|
| quran | `quran_search`, `quran_get_ayah`, `quran_get_surah`, `quran_get_surah_info`, `quran_list_translations`, `quran_list_bookmarks`, `quran_get_last_read` | `quran_add_bookmark`, `quran_set_last_read` | `quran_delete_bookmark` |
| hadith | `hadith_search`, `hadith_get`, `hadith_list_collections`, `hadith_list_bookmarks` | `hadith_add_bookmark` | `hadith_delete_bookmark` |
| prayer | `prayer_times_for_date`, `prayer_qibla`, `prayer_get_settings` | `prayer_set_location`, `prayer_set_method` | — |
| duas | `duas_search`, `duas_list_categories`, `duas_get`, `duas_get_daily_adhkar` | `duas_add_bookmark`, `duas_toggle_adhkar_item` | `duas_delete_bookmark` |
| tasbih | `tasbih_list_presets`, `tasbih_get_session`, `tasbih_summary` | `tasbih_create_preset`, `tasbih_count`, `tasbih_reset` | `tasbih_delete_preset` |
| worship | `worship_get_day`, `worship_summary`, `worship_qaza_summary`, `worship_list_habits`, `worship_habit_history` | `worship_mark_prayer`, `worship_set_qaza`, `worship_add_habit`, `worship_log_habit` | `worship_delete_habit`, `worship_delete_qaza` |
| journal | `journal_list`, `journal_get`, `journal_search` | `journal_create`, `journal_update` | `journal_delete` |
| calendar | `calendar_hijri_today`, `calendar_convert_date`, `calendar_list_events`, `calendar_list_observances` | `calendar_create_event`, `calendar_update_event` | `calendar_delete_event` |
| daily | `daily_get_today`, `daily_get_history` | `daily_mark_read` | — |
| backup | `backup_list`, `backup_status` | `backup_now` | — |
| widgets | `widgets_list_kinds`, `widgets_list_instances`, `widgets_get_snapshot` | `widgets_add`, `widgets_configure` | `widgets_remove` |

Exact tool names and schemas are finalized in `docs/ARCHITECTURE.md` as each module is implemented.

### 3.6 Widgets pipeline (every device)

Widgets for Windows, Linux, and Android share **one backend feature** (`internal/features/widgets`) and **one data shape** (`WidgetSnapshot`). Platform hosts only render; no business logic lives in a widget or a Java provider. Platform comparison: [CROSS_PLATFORM.md](CROSS_PLATFORM.md) §6.1. Final widget kinds are chosen by the project owner later.

- **Owns:** `widget_instances` table (`id`, `kind`, `options_json`, `size`, `theme`, `position_json`, `enabled`, `created_at`, `updated_at`, `last_refresh_at`) and regenerated snapshot files under `<dataDir>/widgets/<instanceId>.json` (cache — excluded from backups).
- **Reads only through ports** (`internal/kernel/ports`): prayer times / next prayer, daily ayah/hadith, Quran last read, hadith card, tasbih preset, worship summary + qaza, Hijri date. It never queries another feature's tables.
- **Builders:** one file per widget kind (`snapshot_prayer.go`, `snapshot_daily.go`, …) registered in `builders.go`. Adding a kind = one builder + one registration line + a frontend widget component (`features/widgets/widget/<Kind>Widget.svelte`) and, for Android, one native provider/layout set.
- **Snapshot shape (example):**

```json
{
  "instanceId": "w_7f3a9c",
  "kind": "prayer_times",
  "version": 1,
  "generatedAt": "2026-12-20T02:00:00Z",
  "timezone": "Asia/Dhaka",
  "nextRefreshAt": "2026-12-20T11:58:00Z",
  "options": { "showSunrise": false },
  "data": {
    "days": [
      {
        "date": "2026-12-20",
        "hijri": "১০ জমাদিউস সানি ১৪৪৮",
        "times": { "fajr": "০৫:১২", "sunrise": "০৬:৩৬", "dhuhr": "১১:৫৮", "asr": "৩:২৮", "maghrib": "৫:২০", "isha": "৬:৪২" },
        "next": { "name": "যোহর", "at": "11:58" }
      }
    ]
  }
}
```

- **When snapshots rebuild:** app start; any relevant `islamic-guide:changed` mutation (prayer location/method, Quran progress, daily read, tasbih, worship, calendar); date/timezone rollover; manual "রিফ্রেশ". After rebuilding, emit `widgets:updated`. Desktop additionally pushes `widgets:snapshot {instanceId, snapshot}` for live widget windows. Android calls `platform.Widgets.RequestRefresh(kind)` so the native provider re-reads its snapshot.
- **Android precompute:** snapshots include upcoming days (prayer times for the next 7–14 days, daily ayah/hadith per date, Hijri dates, the next `nextRefreshAt`) so the native `AppWidgetProvider` can reschedule itself with `AlarmManager`/`WorkManager` and select the current slot **while the app is closed**. If a snapshot is older than its window, the provider shows the last-known values with a quiet "tap to refresh" hint; tapping opens the app, which regenerates snapshots.
- **Desktop windows:** `internal/shell/widget_windows.go` (Wails edge) opens one small frameless, transparent, always-on-top window per desktop instance, loads `widget.html?widget=<id>`, persists bounds into `widget_instances.position_json`, and closes windows for removed instances. This is shared by Windows and Linux — no per-OS Go code.
- **Events:** `widgets:updated` `{instanceId, kind}`, `widgets:snapshot` `{instanceId, snapshot}`, `app:open-route` `{route, params}` (widget or core → main window navigation).

---

## 4. Data layer

- File: `<data dir>/islamic-guide.db`.
- Pragmas at open: `journal_mode=WAL`, `foreign_keys=ON`, `busy_timeout=5000`, `synchronous=NORMAL`, `page_size=4096`. One writer connection (`SetMaxOpenConns(1)`) to avoid `SQLITE_BUSY`; queries are short.
- IDs: `INTEGER PRIMARY KEY AUTOINCREMENT`. Dates: `YYYY-MM-DD`; timestamps: RFC 3339 UTC; displayed in the user's local timezone (default Asia/Dhaka, configurable).
- Booleans: `INTEGER 0/1`. Coordinates: `REAL` (latitude/longitude).
- FTS5 virtual tables for Quran text/translations, hadith text, duas, journal, and notes; `LIKE` fallback if the build lacks `sqlite_fts5`.

### 4.1 Per-module migrations

```sql
CREATE TABLE IF NOT EXISTS schema_migrations (
    module     TEXT NOT NULL,
    version    INTEGER NOT NULL,
    applied_at TEXT NOT NULL,
    PRIMARY KEY (module, version)
);
```

On startup the store applies, per module in registry order, every migration with `version > max(applied version)` inside a transaction. Append-only.

### 4.2 Core tables (owned by runtime packages)

| Table | Main columns |
|---|---|
| `settings` | key PK, value |
| `attachments` | id, owner_module, owner_id, file_name, mime, size, sha256, storage_path, created_at |
| `tags` / `tag_links` | id, name UNIQUE, color / tag_id, entity_module, entity_id |
| `activity_log` | id, entity_module, entity_id, kind, message, actor (`user`/`ai`/`mcp`), created_at |
| `audit_log` | id, actor, session_id, tool_name, module, kind, entity_id, args_json, before_json, after_json, status, error, created_at, undone_at |
| `content_packs` | pack_id PK, version, kind, language, source, license, checksum, installed_at, size_bytes, enabled, row_count |
| `ai_providers` | id, name, base_url, key_ref, default_model, enabled, is_keyroute_preset, created_at, updated_at |
| `ai_models` | id, provider_id, model_id, display_name, enabled, supports_tools, context_limit, fetched_at, UNIQUE(provider_id, model_id) |
| `ai_chat_sessions` | id, title, provider_id, model, auto_approve, created_at, updated_at |
| `ai_chat_messages` | id, session_id, role (`user`/`assistant`/`tool`), content, tool_call_id, tool_name, tool_args_json, tool_result_json, approval_status (`none`/`pending`/`approved`/`rejected`), status, citations_json, created_at |
| `mcp_servers` | id, name, transport (`stdio`/`http`), command, args_json, env_json, cwd, url, headers_json, enabled, created_at, updated_at |
| `mcp_server_tools` | server_id, tool_name, enabled, schema_json, PK(server_id, tool_name) |
| `local_tokens` | id, name, token_ref, prefix, enabled, created_at, last_used_at |
| `mcp_call_log` | id, direction (`in`/`out`), server_name, tool_name, status, duration_ms, error, created_at |
| `backup_runs` | id, path, size_bytes, trigger (`manual`/`schedule`/`pre_restore`), status, error, created_at |

Module-owned tables (Quran, Hadith, Prayer, Duas, Tasbih, Worship, Journal, Calendar, Daily) are defined in each module's `migrations.go` and documented in `docs/ARCHITECTURE.md`. Example directions: `quran_bookmarks(surah, ayah, note, created_at)`, `quran_last_read(surah, ayah, updated_at)`, `prayer_settings(lat, lon, method, madhab, ...)`, `worship_prayer_logs(date, prayer, kind, status)`, `worship_qaza(id, prayer, kind, count, note)`, `habits(id, name, icon, target_type, target_value, schedule, archived_at)`, `habit_logs(habit_id, date, value, note)`.

Derived data (prayer times for a date, streaks, habit progress, search counts, qaza totals) is computed in Go/SQL and never stored stale.

---

## 5. Content packs & large-corpus handling

Everything is local, and the corpus is big (Quran text, translations, tafsir, several hadith collections, Bangla translations, duas). Content is treated as **versioned data packs**, not code.

### 5.1 Pack format

A pack is a versioned archive (zip) or embedded folder with a manifest:

```json
{
  "packId": "quran-bn-taisirul",
  "kind": "quran_translation",
  "version": "1.0.0",
  "language": "bn",
  "title": "তাইসিরুল কুরআন (বাংলা অনুবাদ)",
  "source": "…",
  "license": "…",
  "checksum": "sha256:…",
  "minAppVersion": "0.1.0",
  "tables": ["quran_translations"],
  "estimatedRows": 6236,
  "sizeBytes": 0
}
```

- Packs keep stable references (`surah:ayah`, `collection/book/hadith number`, dua category ids) so UI and AI always cite real records.
- One pack = one `kind` (e.g. `quran_text`, `quran_translation`, `quran_tafsir`, `hadith_collection`, `duas`, `hijri_calendar`).
- Metadata is stored in `content_packs`; a pack is installed only if `checksum` verifies and `minAppVersion` is satisfied.

### 5.2 Import rules

- Importer lives in `internal/content`; each module provides its own table mapping and validation.
- Import is **idempotent**: re-importing the same pack version is a no-op; upgrading replaces rows of that pack inside one transaction.
- Batched transactions on the single writer connection; FTS index rebuild happens once per pack.
- Removing a pack deletes only its rows and runs incremental `VACUUM`; built-in packs cannot be removed.
- Bundled core packs are embedded with `go:embed` and imported on first start (schema exists → quick). Optional packs are downloaded by the user from Settings → Content, checksum-verified, then imported.
- Backup includes the DB plus the installed-pack manifest; restore re-verifies pack integrity and flags missing packs for re-import.

### 5.3 "Big DB, handled smartly" rules

1. **Install only what is needed.** Heavy packs (extra tafsir, additional hadith collections, more translations, audio) are optional installs/removals from Settings → Content. Core packs (Quran Arabic text, one Bangla translation, core duas) are bundled.
2. **No duplicated text.** FTS5 uses external-content tables (`content='…'`) with triggers so the search index does not store a second copy of the corpus.
3. **Index every lookup path.** Stable reference columns (`surah`, `ayah`, `collection_id`, `hadith_number`, `category_id`) and foreign keys are indexed. Every list/search query is `LIMIT`/`OFFSET` paged in Go.
4. **Stream, don't load.** Readers fetch one surah/chapter/page at a time; search returns compact hit rows (reference + snippet) and the full text is loaded on open. No whole collection is ever loaded into memory.
5. **SQLite tuning for a growing file.** WAL with periodic `wal_checkpoint(TRUNCATE)`, `PRAGMA optimize` on open/close, `cache_size` set in MB, `mmap_size` tuned. Settings → Storage shows DB size per pack, row counts, and a "Compact database" action.
6. **Search stays instant.** FTS5 ranked queries with normalization applied at index and query time: Arabic harakat/tatweel stripping for search keys (display text untouched), Bangla Unicode normalization (NFC, nukta/yaphala variants), Arabic↔Bangla transliteration variants for common duas.
7. **Schema discipline.** Normalized tables, no BLOBs of full text in multiple columns, pack-owned rows tagged with `pack_id` for clean removal.
8. **Budgets are measured.** Tests seed a full-size corpus and assert search latency and cold-start time before content is finalized.

### 5.4 Source & licensing policy

- Only sources with clear redistribution permission: open licenses (e.g. OFL/MIT/CC) or explicit written
  permission; each pack records `source` and `license`.
- Exact Quran text, Bangla translation, tafsir, hadith, and dua sources are researched and recorded in `docs/CONTENT.md` during M1 (`docs/ROADMAP.md`) before any pack is built.
- Bangla UI fonts: Baloo Da 2 (OFL). Arabic font: Noto Naskh Arabic (OFL). Both bundled — no remote font fetch.

Core packs installed on first start: `quran-text`, `quran-translation-bn-default`, `quran-surah-info`,
`hadith-bukhari`, `duas-core`. All other packs are optional installs from Settings → Content
(`internal/content/optional/*.zip`, embedded and installed on demand; no network needed) and can be removed
again with automatic database compaction.

---

## 6. AI engine (`internal/ai`)

### 6.1 Provider client

- OpenAI-compatible: `GET {base_url}/models`, `POST {base_url}/chat/completions` (stream + non-stream, `tools`, `tool_choice: auto`).
- API key read from `internal/kernel/secrets` by `key_ref`; sent only in the `Authorization` header.
- One shared HTTP client with timeout; context cancellation stops streaming when the user presses Stop.
- Model fetch stores models in `ai_models`; tool-capable flag from metadata, name heuristic, or manual override.
- KeyRoute preset row: `base_url = http://127.0.0.1:11435/v1`, default model `auto`, `is_keyroute_preset = 1`. No key is bundled; AI stays off until the user configures a provider.

### 6.2 Chat and tool loop

```
User message
  → save (role=user)
  → build request: system prompt + history + enabled tool schemas (+ MCP client tools)
  → stream response; emit "ai:delta" events
  → model returns tool calls?
       read tool   → run now, append result
       write tool  → auto_approve ? run now : emit "ai:approval-request", wait for Approve/Reject
       delete tool → ALWAYS emit "ai:approval-request" and wait
  → append tool results; continue loop (max N steps, default 8)
  → final answer → save (role=assistant) + citations, emit "ai:done"
```

- Approval requests carry an id; the engine keeps `id → chan Decision`. A rejected call returns `{"ok":false,"error":"User rejected this action"}` to the model so it can respond politely.
- Pending approvals are cancelled when the user stops or closes.
- Auto-approve is off by default and never bypasses delete approval.
- Screen context (optional extra system note) is sent by the UI, e.g. `Current screen: Quran 2:255`.

### 6.3 Grounding rules for Islamic answers

These rules are part of the shared system prompt (Bangla) and are enforced by tool design, not left to the model's goodwill:

1. **Sources first.** The assistant retrieves Quran verses, translations, tafsir, hadith, and duas through read tools backed by the local verified corpus. When it quotes or paraphrases scripture it cites the stable reference returned by the tool (e.g. `২:২৫৫`, `সহিহ বুখারি ১`) and never fabricates a reference.
2. **No invented religious rulings.** For fiqh questions the assistant presents sourced positions from the stored corpus when available, attributes differences of opinion, and tells the user to consult a qualified scholar for personal rulings. It does not issue fatwas on its own authority.
3. **Honest uncertainty.** If the corpus has nothing relevant, it says so plainly instead of guessing.
4. **Scripture text is never generated from memory as the primary display.** Arabic Quran/hadith/dua text shown as a quote comes from a tool result with its reference; the UI renders it from structured tool data where possible.
5. **Bangla replies by default**, mirroring the user's language if they write in another language; Arabic terms are kept with a brief Bangla explanation where helpful.
6. **Tone:** respectful, concise, non-judgmental, no sectarian agitation.
7. **UI disclosure:** the frontend displays a short Bangla note that AI answers can be wrong and are not a substitute for a qualified scholar.

Prompts live in `internal/ai/prompts/` and are covered by tests (grounding, citation format, refusal to invent references).

### 6.4 Audit and undo

- Every AI- and MCP-invoked write/delete inserts an `audit_log` row: `before_json` (module `get` result before the change), `after_json`, `status` (`pending`/`applied`/`rejected`/`failed`/`undone`), actor (`ai`/`mcp`).
- Undo: create → delete the created record (if unchanged — compare `updated_at`); update → re-apply `before_json`; delete → recreate from `before_json`.
- Undo itself is logged (`actor=user`, `kind=undo`). The audit list lives in Settings → AI and every entry can be undone.

---

## 7. MCP & local server

### 7.1 Islamic Guide as MCP server (desktop only)

- `internal/server` listens on `127.0.0.1:11437` (`mcp_port` setting, 1024–65535). Routes: `GET /health` (no auth, `{status, version, name}`), `/mcp` (MCP Streamable HTTP, bearer auth), `GET /api/v1/...` reserved for future clients.
- Auth: `Authorization: Bearer <token>`. Token: 32 random bytes, base64url, stored in `internal/kernel/secrets` via `local_tokens`; shown/copied/rotated in Settings → MCP. Missing/wrong token → 401; light per-token rate limit.
- `tools/list` returns registry tools (read-only mode → only read tools). `tools/call` runs the same handlers as AI with `actor=mcp`, snapshots for undo, no approval prompt (the outside client owns confirmation), and an `mcp_call_log` row.
- Android: `server.Options.Disabled` makes `Start()` refuse to bind, `/mcp` is not mounted, `ServerStatus.Available=false`, and URL/token stay hidden in the UI.

### 7.2 Islamic Guide as MCP client (all platforms)

- Rows in `mcp_servers`: `stdio` (command, args, env, cwd; started on demand, kept alive, restarted once on crash, stopped on close) and `http` (url, headers).
- "Test connection" runs initialize + `tools/list`, stores tools in `mcp_server_tools` (new tools enabled by default; removed dropped; existing keep their flag).
- Enabled tools are added to the AI tool list as `mcp_<server>_<tool>` (sanitized, ≤ 60 chars). Kind from `readOnlyHint` annotation, otherwise `write` (needs approval). Large results are truncated (e.g. 50k chars) with a note.

---

## 8. Scheduler & reminders (`internal/kernel/scheduler`)

In-process job runner (ticker + job list), no external dependency. Jobs register themselves from module `Start(ctx)`.

| Job | Default cadence | Owner |
|---|---|---|
| Prayer-time cache refresh / next-prayer computation | on date, location, or method change + periodic check | prayer |
| Adhan / prayer reminders | per-minute scan at prayer times | prayer |
| User reminders (duas, adhkar, events, daily card) | every 30 s scan | daily, calendar, duas |
| Auto backup | daily at set time (default 02:00) + on start if stale | backup |
| Content pack update check (if user enabled it) | daily | content |
| Widget snapshot rebuild | on app start, relevant data change, date/timezone rollover + manual refresh | widgets |
| Cloud sync (if enabled later) | every 60 s while open | backupsync |

- Reminders emit `reminder:fired` for the in-app toast. `internal/kernel/notify` exposes a small hook; `internal/platform/notify_android.go` posts a local notification while the app is backgrounded (Android 13+ notification permission). Desktop hook is a no-op unless native notifications are enabled in settings.
- Missed reminders while the app was closed are not replayed in v1; they appear as overdue/missed in the relevant screen (e.g. qaza prompt).
- Job failures are logged and surfaced in Settings; they never crash the app.
- Prayer times and qibla are pure Go: astronomical calculation + great-circle bearing. Device compass is an optional platform hook; manual city/coordinates and a bearing graphic always work.

---

## 9. Backup & restore (`internal/features/backup`)

```
1. Open a read transaction. VACUUM INTO '<staging>/islamic-guide.db' (consistent snapshot).
2. Copy attachments/ from data dir.
3. Write manifest.json: app_version, schema_version, created_at, installed content packs
   (pack_id, version, checksum), row counts, db_sha256.
4. Write settings.json: settings minus secret-like keys.
5. Zip staging into <target folder>/islamic-guide-backup-YYYYMMDD-HHmmss.zip.
6. Retention: keep newest N (default 10) backups, delete older.
7. Insert backup_runs row.
```

- Staging lives under `<data dir>/islamic-guide-backup-*` / `islamic-guide-restore-*` — never `os.TempDir()` (unwritable on Android).
- `Target` interface (`FolderTarget` is v1): `Save`, `List`, `Delete` — future providers reuse the same zip builder.
- **Restore:** read manifest → verify `db_sha256` and schema version (refuse newer schema) → confirm dialog + optional automatic `pre_restore` safety backup → stop scheduler jobs, cancel AI streams, close DB → extract to staging with limits (≤ 10,000 entries, ≤ 2 GB per entry, ≤ 8 GB total, compression ratio ≤ 200 above 8 MB, no symlinks/non-regular files) → re-check checksum → replace DB (+ remove `-wal`/`-shm`) and attachments, restore non-secret settings → re-open, migrate if older, compare installed packs.

---

## 10. Events (backend → frontend contract)

| Event | Payload | When |
|---|---|---|
| `islamic-guide:changed` | `{module, action, ids}` | Any mutation (UI, AI, MCP, scheduler) |
| `ai:delta` | `{sessionId, messageId, text}` | Streaming token chunk |
| `ai:tool` | `{sessionId, call}` | Tool call started/finished |
| `ai:approval-request` | `{requestId, sessionId, tool, kind, summary, diff}` | Write/delete needs a decision |
| `ai:approval-resolved` | `{requestId, approved}` | Decision made |
| `ai:done` | `{sessionId, messageId, status}` | Answer finished/stopped/failed |
| `reminder:fired` | `{module, entityId, title, body}` | Prayer / adhan / daily / event reminder due |
| `backup:progress` | `{runId, stage, percent}` | Backup/restore progress |
| `content:progress` | `{packId, stage, percent}` | Pack download/import progress |
| `quran:audio-progress` | `{reciterId, surahId, current, total, percent, done, error}` | Surah recitation download progress |
| `quran:tracker-updated` | `{mode, action, cycleId, completedSurahs, khatmCompleted}` | Surah finished / khatm completed / tracker settings updated |
| `widgets:updated` | `{instanceId, kind}` | A widget snapshot was rebuilt (also refreshes Android AppWidgets) |
| `widgets:snapshot` | `{instanceId, snapshot}` | Desktop live push of the new snapshot payload to widget windows |
| `app:open-route` | `{route, params}` | A widget (or core action) asks the main window to open a route |
| `server:status` | `{running, port, error}` | Local server state changed |

---

## 11. Backend security rules

- Secrets (AI keys, MCP tokens, future sync credentials) only through `internal/kernel/secrets`; DB stores only `key_ref`. Never in logs, backups, exports, or settings files.
- Local server binds `127.0.0.1` only; disabled on Android; bearer token on `/mcp`; token rotation invalidates the old token immediately.
- No AI tool can run shell commands or read arbitrary files. MCP stdio servers are user-chosen local processes (stated in UI).
- Validate all tool inputs against the strict JSON schema before hitting services; write/delete always pass through approval (AI) or audit (MCP).
- SQLite access is parameterized; no string-built SQL from user or AI input.
- Content pack importer validates manifest, checksum, and table allowlist before touching the DB; downloads are HTTPS-only and size-capped.

---

## 12. Backend testing

- Go unit tests next to packages, using temp SQLite DBs: migrations per module, service validation, tool schemas/handlers, approval rules (auto-approve never bypasses delete), audit/undo round-trips, backup create → restore, archive-limit rejection, content pack import/remove/idempotency, Quran/hadith search normalization, prayer-time accuracy against reference tables, qibla bearing, Hijri conversion, scheduler firing, MCP server auth + `tools/list`/`tools/call`, widget snapshot builders (slot selection by time, `nextRefreshAt`, stale-snapshot handling, snapshot file atomic writes).
- Corpus-size tests: seed a full-size DB and assert search latency and cold-start budget (§5.3).
- Required checks: `go test -count=1 ./internal/...`, `go test -tags sqlite_fts5 -count=1 ./internal/...`, `go vet ./internal/... .`.

---

## 13. To settle in M1 (`docs/ROADMAP.md` → `docs/CONTENT.md` / `docs/ARCHITECTURE.md`)

| # | Question | Proposed default |
|---|---|---|
| A | Exact source + license of Quran text, Bangla translation, tafsir, hadith collections, duas | Research; record per pack |
| B | Bundled vs optional packs for v1 | Bundle Quran Arabic + one Bangla translation + core duas; optional tafsir, extra translations, more hadith collections, audio |
| C | Prayer calculation defaults (method, Asr madhab, high-latitude rule), default location list | User-selectable; Bangladesh-friendly defaults (e.g. Islamic Foundation method) + city list + manual coordinates |
| D | Deterministic daily ayah/hadith pick | Date-seeded selection from a curated set, no repeats until cycle completes |
| E | Offline audio recitation (Quran/adhan) in v1 | Defer; if included, download-on-demand pack |
| F | Optional cloud sync | Later milestone (Persona `internal/backupsync` pattern); local backup first |
