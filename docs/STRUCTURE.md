# Islamic Guide — File & Folder Structure

How the repository is organised so every feature is **modular, isolated, easy to scale, and easy to find** — plus the strict file-size rule we enforce.

> **Status:** planned structure — no code exists yet. This layout is designed fresh for Islamic Guide (it intentionally does **not** copy older projects' layouts).
> **Companion docs:** [CROSS_PLATFORM.md](CROSS_PLATFORM.md) · [BACKEND.md](BACKEND.md) · [FRONTEND.md](FRONTEND.md) · [ROADMAP.md](ROADMAP.md).

---

## 1. The rules (non-negotiable)

### R1 — Hard file-size limit: 500 lines

- **No code file may exceed 500 physical lines** (blank lines and comments count). This is a hard, automated limit — not a suggestion.
- **Soft budget: 350 lines.** When a file passes ~350 lines, split it by responsibility *before* it reaches 500.
- **No self-approved exceptions.** If a file truly cannot be split (very rare), it requires the project owner's explicit approval, is listed in the **Exception register** (§12) and in `tools/checks/filelen/allowlist.txt` with a reason. Default answer: split the file.
- **What counts as code** (checked by `tools/checks/filelen`): `*.go`, `*.svelte`, `*.ts`, `*.js`, `*.css`, `*.html`, `*.sql`, `*.java`, `*.kt`, `*.gradle`.
- **Not counted:** Markdown docs, JSON/YAML/TOML config, `*_test` fixtures/data files, and **generated** code (`frontend/bindings/**`, `frontend/dist/**`, `node_modules/**`, `gradle/` wrapper, `jniLibs/**`).
- **No gaming the limit:** no minified lines, no cramming statements with semicolons. `gofmt` is mandatory for Go; source stays normally formatted.
- **How to split:** by responsibility, never by chopping a function in half. See §5 for the split playbook per file type.
- **Enforced:** `task check:filelen` (part of `task test` and CI), plus the PR checklist.

### R2 — Feature-first isolation

- Every feature lives in **one backend folder** and **one frontend folder with the same name**.
- A feature owns its tables, migrations, service, tools, state, screens, components, API wrapper and i18n keys. Nothing of one feature is scattered into another.
- Features never reach into each other's internals. Cross-feature needs go through **contracts** (`internal/kernel/ports`, frontend `index.ts` public surface).
- Only genuinely shared code lives in shared folders (`internal/kernel/**`, `frontend/src/lib/**`, `frontend/src/shell/**`) — and it contains **zero feature business logic**.

### R3 — One-way dependencies (layers)

Backend, bottom → top (a lower layer never imports a higher one):

```text
1. internal/platform            OS boundary (build-tagged) — leaf
2. internal/kernel/**           generic plumbing + contracts
3. internal/content, internal/ai, internal/mcp, internal/server   engines
4. internal/features/**         one isolated package per feature
5. internal/app                 composition root (wires everything)
6. internal/shell/**            Wails v3 edge (adapters + app shell)
7. main.go / main_android.go    process entry only
```

Frontend, bottom → top:

```text
1. src/styles, src/assets       tokens, fonts, icons
2. src/lib/**                   shared primitives, i18n, api client, cross-feature stores
3. src/features/<name>/**       one isolated folder per feature
4. src/features/registry.ts     the only list of features
5. src/shell/** + App.svelte    shell, router, navigation, overlay hosts
```

### R4 — Allowed-import matrix (backend)

| From ↓ / may import → | stdlib / third-party | `platform` | `kernel/*` | engines (`content`, `ai`, `mcp`, `server`) | other `features/*` | `app` | `shell` |
|---|---|---|---|---|---|---|---|
| `internal/platform` | yes | — | no | no | no | no | no |
| `internal/kernel/*` | yes | yes (only `secrets` uses secure storage) | other kernel pkgs (acyclic) | no | no | no | no |
| `internal/content`, `ai`, `mcp`, `server` | yes | no | yes | own package only | **no** | no | no |
| `internal/features/<name>` | yes | **no** | yes | **no** | **no** | no | no |
| `internal/app` | yes | yes | yes | yes | yes | — | no |
| `internal/shell/**` | yes | yes | yes | yes | via `app.Runtime` only | yes | — |
| `main.go`, `main_android.go` | yes | no | no | no | no | no | yes |

Notes:

- Wails is imported **only** by `internal/shell/**`, `internal/platform/**` (`_android.go` files that call `application.Mobile.*`), `main_android.go`, and `internal/app` (runtime lifecycle context if needed).
- A feature that needs data from another feature declares a small interface (or uses one from `internal/kernel/ports`, e.g. `ports.AyahReader`). `internal/app/ports.go` binds the real service to it at startup.
- `internal/features/*` may have pure sub-packages (e.g. `prayer/engine`, `calendar/hijri`) that import only stdlib/third-party — no DB, no kernel, no other features.

### R5 — Allowed-import matrix (frontend)

| From ↓ / may import → | `styles`/`assets` | `lib/*` | own feature files | another feature via `index.ts` | `shell/*` |
|---|---|---|---|---|---|
| `src/lib/ui/**` | yes | `lib/utils`, `lib/i18n`, `lib/platform` | — | **no** | **no** |
| `src/lib/api/**` | no | `lib/api` helpers | — | no | no |
| `src/lib/stores/**` | no | `lib/api`, `lib/i18n` | — | no | no |
| `src/features/<name>/**` | yes | yes | yes | **only via `index.ts`** (prefer `lib/ui`) | **no** |
| `src/features/registry.ts` | no | `lib/routing/types` | each feature's `index.ts` | — | no |
| `src/shell/**`, `App.svelte` | yes | yes | no deep imports | `registry.ts` / feature `index.ts` only | — |

- **No deep imports across features** (`features/home/...` importing `features/quran/components/AyahRow.svelte` is forbidden). If two features need the same presentational piece (e.g. `ArabicText`, `CitationChip`), it lives in `src/lib/ui/text/`.
- `lib/ui/**` is presentational only: props in, events out — **no backend calls**, no direct store writes.
- Each feature's `index.ts` is its public surface: `routes`, optional `nav`, and public components only.
- The widget entry (`src/widget-main.ts`) mounts `features/widgets/widget/WidgetRoot.svelte` directly — it is the widget host, not a cross-feature import — and imports no shell code.

### R6 — Data is not code

- Bulk content (Quran text, translations, tafsir, hadith, duas, cities) **never** ships inside Go/TS/SQL source. It lives in **content packs** built from `packs/<pack-id>/` recipes by `tools/packs` and imported through `internal/content`.
- SQL migration files contain **schema only** (tables, indexes, triggers, small seed constants like method names/presets). Large seed rows belong in packs or small constant slices in Go.

### R7 — One responsibility per file

- Each file has one reason to change; its name says what it holds (`search.go`, `bookmarks.go`, `AyahRow.svelte`, `qibla.go`).
- Go: one primary type or one operation group per file. Svelte: one component per file, `PascalCase.svelte`. TS: one concern per file.
- Prefer adding a new file in the feature folder over growing an existing one.

---

## 2. Repository tree (top level)

```text
Islamic-Guide/
├─ .github/workflows/
│  ├─ checks.yml                  # tests, vet, frontend check/build, filelen, version-sync
│  └─ desktop-packages.yml        # Windows + Linux packaging, /health smoke, checksums
├─ .editorconfig                  # UTF-8, LF, final newline, indent rules
├─ .gitignore
├─ AGENTS.md                      # agent rules: R1–R7, check commands, parity rules
├─ LICENSE
├─ README.md                      # product overview, screenshots, downloads, build steps
├─ Taskfile.yml                   # dev, build, run, package, test, check (includes build/Taskfile.yml)
├─ go.mod / go.sum                # module islamic-guide
├─ main.go                        # ~40 lines: //go:embed frontend/dist → shell.Run(assets)
├─ main_android.go                # //go:build android → application.RegisterAndroidMain(main)
├─ build/                         # platform build assets + host projects (see §7)
├─ docs/                          # architecture & working docs (see docs/README.md)
├─ packs/                         # content pack recipes + manifests (data, not code)
├─ tools/                         # developer tooling (Go): filelen check, version sync, pack builder
├─ internal/                      # Go backend (see §3)
└─ frontend/                      # Svelte UI (see §4)
```

Root Go files stay tiny: `main.go` only embeds the frontend and calls `shell.Run(assets)`; `main_android.go` only registers `main` for Android. All Wails wiring lives in `internal/shell/`.

---

## 3. Backend layout (`internal/`)

### 3.1 `internal/platform/` — the only OS-specific Go package

Each capability has one shared interface file and one implementation file per platform. Every file uses a build tag.

| Capability | Shared contract | Desktop (`//go:build !android`) | Android (`//go:build android`) |
|---|---|---|---|
| Default data dir | `platform.go` (`Paths`) | `paths_desktop.go` — `%APPDATA%\IslamicGuide`, XDG data dir | `paths_android.go` — `filesDir/IslamicGuide` |
| Secure storage primitives | `platform.go` (`SecureStore`) | `secure_desktop.go` — `go-keyring` | `secure_android.go` — `application.Mobile.Secure*` |
| Local server availability | `platform.go` (`LocalServerSupported()`) | `server_desktop.go` — `true` | `server_android.go` — `false` |
| Notifications | `platform.go` (`Notifier`) | `notify_desktop.go` | `notify_android.go` — `application.Mobile` notification |
| App lifecycle hooks | `platform.go` (`Lifecycle`) | `lifecycle_desktop.go` — no-op | `lifecycle_android.go` — resume/pause + foreground service |
| Compass sensor (qibla) | `platform.go` (`Compass`) | `sensor_desktop.go` — unsupported | `sensor_android.go` — host sensor bridge (if exposed) |
| Haptics (tasbih, optional) | `platform.go` (`Haptics`) | `haptics_desktop.go` — no-op | `haptics_android.go` |
| Widget refresh hook | `platform.go` (`Widgets`) | `widgets_desktop.go` — no-op (desktop widget windows are shared) | `widgets_android.go` — `RequestRefresh(kind)` asks the host to refresh AppWidgets |

Also: `platform_test.go` (pure helpers), `errors.go`.

### 3.2 `internal/kernel/` — shared plumbing & contracts

| Package | Responsibility | Files (each ≤ 350 lines) |
|---|---|---|
| `kernel/store` | SQLite open, pragmas, single writer, transactions, migrations runner, settings, attachments, audit/activity tables, FTS helpers | `store.go`, `tx.go`, `migrations.go`, `settings.go`, `attachments.go`, `audit.go`, `fts.go`, `types.go` |
| `kernel/secrets` | Secret store API over `platform.SecureStore`, key naming, `0600` fallback file | `secrets.go`, `fallback.go`, `keys.go` |
| `kernel/events` | Event name constants, payload structs, in-process bus / emit hook | `names.go`, `payloads.go`, `bus.go` |
| `kernel/module` | `Module` interface + ordered `Registry` (migrations, start/stop, lookup) | `module.go`, `registry.go` |
| `kernel/tools` | `Tool`, `ToolKind`, `Registry`, strict JSON-schema validation, result envelope | `tool.go`, `registry.go`, `schema.go`, `envelope.go` |
| `kernel/ports` | Cross-feature interfaces only (no implementations) | `quran.go`, `hadith.go`, `prayer.go`, `duas.go`, `daily.go`, `worship.go`, `content.go`, `search.go` |
| `kernel/packs` | Pack contract: `Manifest`, `Importer` interface, `TableSpec`, pack kinds | `manifest.go`, `importer.go`, `kinds.go` |
| `kernel/scheduler` | Ticker job runner, job registration, last-run/error tracking | `scheduler.go`, `job.go`, `clock.go` |
| `kernel/notify` | Reminder hook type + dispatch to `platform.Notifier` | `notify.go` |
| `kernel/textnorm` | Arabic (harakat/tatweel) + Bangla Unicode normalization, transliteration map | `arabic.go`, `bangla.go`, `translit.go` |

### 3.3 Engines

| Package | Responsibility | File groups |
|---|---|---|
| `internal/content` | Pack engine: manifest verify, archive safety, transactional importer orchestration, installed-pack registry, optional downloads, embedded bundled packs, storage stats | `manifest.go`, `archive.go`, `importer.go`, `registry.go`, `download.go`, `bundle.go`, `stats.go`, `bundled/` (generated zips) |
| `internal/ai` | AI facade + three sub-areas: `providers/` (OpenAI-compatible client, SSE stream, models, errors), `chat/` (engine, tool loop, approvals, sessions, citations), `guard/` (audit snapshots, undo), `prompts/` (embedded Bangla system prompt + context builder + grounding tests) | see tree below |
| `internal/mcp` | `protocol/` (JSON-RPC types), `server/` (auth, tools, sessions), `client/` (stdio, http, tool sync) | see tree below |
| `internal/server` | Loopback HTTP server: listen/stop, routes, `/health`, `/mcp` mount, `/api/v1` placeholder | `server.go`, `routes.go`, `mcp_handler.go` |

```text
internal/ai/
├─ service.go                 # facade used by app/shell
├─ providers/ client.go · stream.go · models.go · errors.go
├─ chat/      engine.go · loop.go · approvals.go · sessions.go · citations.go
├─ guard/     audit.go · undo.go
└─ prompts/   prompts.go (embed) · system_bn.md · context.go · grounding_test.go

internal/mcp/
├─ protocol/  types.go · jsonrpc.go
├─ server/    server.go · auth.go · tools.go · session.go
└─ client/    client.go · stdio.go · http.go · sync.go
```

### 3.4 `internal/features/` — one isolated package per feature

**Standard anatomy (every feature starts exactly like this):**

```text
internal/features/<name>/
├─ module.go            # implements kernel/module.Module (Name, Migrations, Tools, Start, Stop) — thin
├─ migrations.go        # //go:embed migrations/*.sql + ordered []store.Migration
├─ migrations/
│  ├─ 0001_init.sql     # schema only; one concern per file
│  └─ 0002_<topic>.sql
├─ service.go           # Service struct + constructor + dependency ports; ≤ 200 lines
├─ types.go             # domain types + DTOs returned to adapters
├─ <domain>.go          # one file per operation group: surahs.go, search.go, bookmarks.go, ...
├─ tools.go             # Tools() []tools.Tool — assembles read/write tools
├─ tools_read.go        # read tool handlers (schema + handler)
├─ tools_write.go       # write/delete tool handlers
└─ *_test.go            # tests next to the behaviour: search_test.go, bookmarks_test.go, ...
```

**Optional files/folders (add only when needed):**

| File/folder | When |
|---|---|
| `import_<kind>.go` | The feature imports content packs (one file per pack kind) |
| `validate.go` | Validation grows beyond a few lines |
| `stats.go`, `summary.go` | Aggregations the feature exposes to Home/ports |
| `<engine>/` sub-package | Pure algorithm code with no DB (e.g. `prayer/engine/`, `calendar/hijri/`) |
| `ports.go` | Interfaces the feature consumes, if not already in `kernel/ports` |

**Feature catalogue:**

| Feature | Package | Owns | Notable extra files / sub-packages |
|---|---|---|---|
| Quran | `features/quran` | surahs, ayahs, translations, tafsir, bookmarks, last read, recitation catalog, offline audio cache, reading/listening khatm tracker | `import_text.go`, `import_translation.go`, `import_tafsir.go`, `progress.go`, `audio_catalog.go`, `audio.go`, `audio_http.go`, `tracker.go`, `tracker_overview.go`, `tracker_types.go` |
| Hadith | `features/hadith` | collections, books, hadiths, translations, bookmarks, previous/next adjacency | `import_collection.go`, `books.go`, `reader.go`, `adjacent.go` |
| Prayer | `features/prayer` | locations, calculation settings, qibla, reminder rules | `engine/` (`solar.go`, `times.go`, `methods.go`, `highlat.go`, `qibla.go`), `reminders.go` |
| Duas | `features/duas` | categories, duas, translations, bookmarks, daily adhkar progress | `import_duas.go`, `adhkar.go` |
| Tasbih | `features/tasbih` | presets, sessions, counts, history | `presets.go`, `sessions.go` |
| Worship | `features/worship` | ibadah checklist, qaza ledger, habits, streaks | `qaza.go`, `habits.go`, `streaks.go`, `summary.go` |
| Journal | `features/journal` | entries, tags, attachments link, FTS5 | `tags.go`, `entries.go` |
| Calendar | `features/calendar` | Hijri conversion, observances, events, reminders | `hijri/` (`convert.go`, `months.go`, `observances.go`), `events.go` |
| Daily | `features/daily` | daily ayah/hadith pick per date, read/save state | `pick.go`, `import_daily.go` |
| Home | `features/home` | no tables — aggregates via ports | `summary.go`, `ports.go` |
| Search | `features/search` | no tables — fans out to feature ports | `search.go`, `ports.go` |
| Backup | `features/backup` | backup runs/settings, zip create/restore, retention | `create.go`, `restore.go`, `validate.go`, `manifest.go`, `retention.go`, `target.go` |
| Widgets | `features/widgets` | `widget_instances` table + regenerated snapshot files under `<dataDir>/widgets/` (cache, not backed up) | `instances.go`, `snapshots.go`, `storage.go`, `builders.go`, `snapshot_<kind>.go` (one per widget kind), `ports.go`, `tools_*.go` |

**Example — a complete feature (`quran`):**

```text
internal/features/quran/
├─ module.go
├─ migrations.go
├─ migrations/
│  ├─ 0001_surahs_ayahs.sql
│  ├─ 0002_translations.sql
│  ├─ 0003_tafsir.sql
│  ├─ 0004_bookmarks.sql
│  └─ 0005_fts.sql
├─ service.go
├─ types.go
├─ surahs.go
├─ ayahs.go
├─ search.go
├─ bookmarks.go
├─ progress.go
├─ import_text.go
├─ import_translation.go
├─ import_tafsir.go
├─ tools.go
├─ tools_read.go
├─ tools_write.go
├─ surahs_test.go
├─ search_test.go
├─ bookmarks_test.go
├─ import_test.go
└─ tools_test.go
```

### 3.5 `internal/app/` — composition root

| File | Responsibility |
|---|---|
| `runtime.go` | `Runtime` struct, `Start`, `Close` (store → secrets → content → registry → engines → scheduler → server) |
| `wire_core.go` | Build store, secrets, events bus, notify hook, scheduler, content engine, local server |
| `wire_features.go` | **One line per feature** in registry order + their constructors |
| `wire_ai.go` | Tool registry assembly, AI engine, audit/undo, MCP hub, reminder hooks |
| `ports.go` | Adapters that bind feature services to `kernel/ports` contracts for other features |
| `version.go` | `Version`, `AppName`, `AppID` constants (version-sync target) |

### 3.6 `internal/shell/` — Wails v3 edge

| Path | Responsibility |
|---|---|
| `shell/app.go` | `application.New(...)`, window options (title ইসলামিক সহায়িকা, 1360×860, min 960×640), `Run()` |
| `shell/register.go` | Service registration list (one line per adapter) |
| `shell/hooks_desktop.go` / `hooks_android.go` | Wails lifecycle events → `platform.Lifecycle` / reminder hooks (build-tagged) |
| `shell/widget_windows.go` | Desktop widget windows (shared by Windows + Linux): opens one frameless, transparent, always-on-top Wails window per desktop widget instance, loads `widget.html?widget=<id>`, persists bounds, closes removed instances |
| `shell/services/app_service.go` | Status, settings get/set, open data folder, app info |
| `shell/services/<feature>_service.go` | Thin adapter per feature: DTO mapping, call feature service, emit `islamic-guide:changed`, return fresh record |

Service files: `quran_service.go`, `hadith_service.go`, `prayer_service.go`, `duas_service.go`, `tasbih_service.go`, `worship_service.go`, `journal_service.go`, `calendar_service.go`, `daily_service.go`, `home_service.go`, `search_service.go`, `content_service.go`, `backup_service.go`, `widgets_service.go`, `ai_service.go`, `mcp_service.go`.

Adapter rules: no DB work, no business rules, no `context.Context` parameters, identical method names/payloads on every platform. If an adapter file passes 350 lines, move DTOs to `<feature>_dto.go`; if it passes 500, split the service (e.g. `ai_service.go` + `ai_admin_service.go`).

---

## 4. Frontend layout (`frontend/src/`)

### 4.1 Shared `lib/`

```text
frontend/
├─ index.html                    # main app entry (CSP, viewport-fit=cover)
├─ widget.html                   # second Vite entry: desktop widget windows (CSP, transparent bg)
├─ bindings/                     # generated, gitignored
└─ src/
   ├─ main.ts                    # mounts App.svelte, imports app.css
   ├─ widget-main.ts             # mounts features/widgets/widget/WidgetRoot.svelte for ?widget=<id>
   ├─ App.svelte                 # shell root; delegates to shell/*
   ├─ app.css                    # imports styles/*.css only (no rules inline)
   ├─ styles/
   │  ├─ tokens.css              # :root + .dark variables (colors, radius, shadows, spacing)
   │  ├─ typography.css          # @font-face + type scale + Arabic base
   │  ├─ base.css                # reset, focus-visible, scrollbar, selection
   │  └─ motion.css              # transitions + prefers-reduced-motion
   ├─ assets/
   │  ├─ fonts/                  # BalooDa2-*.woff2, NotoNaskhArabic-*.woff2, OFL.txt files
   │  └─ icons/                  # custom SVG icons (qibla, tasbih, dome, crescent, mushaf, star)
   ├─ lib/
   │  ├─ routing/                # types.ts (RouteDef, NavEntry, RouteParams), params.ts
   │  ├─ api/                    # client.ts, events.ts, errors.ts + one file per backend service:
   │  │                          #   app.ts, quran.ts, hadith.ts, prayer.ts, duas.ts, tasbih.ts,
   │  │                          #   worship.ts, journal.ts, calendar.ts, daily.ts, home.ts,
   │  │                          #   search.ts, content.ts, backup.ts, widgets.ts, ai.ts, mcp.ts
   │  ├─ ui/
   │  │  ├─ forms/               # Button, IconButton, Input, Select, Textarea, Checkbox, Switch, SearchInput, Stepper
   │  │  ├─ overlay/             # Modal, Drawer, ConfirmDialog, Toast, ToastHost, ModalHost
   │  │  ├─ layout/              # PageHeader, SectionTitle, Tabs, Card, EmptyState, Skeleton, BottomSheet
   │  │  ├─ data/                # Badge, Chip, Table, ProgressBar, ProgressRing, Heatmap
   │  │  └─ text/                # ArabicText, BanglaNumber, CitationChip, AppIconMark, GeometricDivider
   │  ├─ i18n/
   │  │  ├─ index.ts             # t(), locale state (bn only in v1)
   │  │  ├─ format.ts            # Bangla digits, dates, Hijri, relative time, digit normalisation
   │  │  └─ bn/                  # one file per namespace, each ≤ 350 lines:
   │  │                          #   common.ts, nav.ts, home.ts, quran.ts, hadith.ts, prayer.ts,
   │  │                          #   duas.ts, tasbih.ts, worship.ts, journal.ts, calendar.ts,
   │  │                          #   daily.ts, ai.ts, mcp.ts, content.ts, backup.ts, widgets.ts,
   │  │                          #   settings.ts, search.ts, errors.ts
   │  ├─ stores/                 # cross-feature state only:
   │  │                          #   app.svelte.ts (route stack), theme.svelte.ts,
   │  │                          #   notifications.svelte.ts, palette.svelte.ts
   │  ├─ platform/               # viewport.svelte.ts, back.svelte.ts, share.ts, haptics.ts
   │  └─ utils/                  # pure helpers only (debounce.ts, digits.ts, ...)
   ├─ features/                  # one isolated folder per feature (§4.2)
   └─ shell/
      ├─ Sidebar.svelte · TopBar.svelte · MobileDrawer.svelte · BottomNav.svelte
      ├─ router.svelte.ts        # navigate(name, params), goBack(), active route state
      ├─ routes.ts               # builds route table from features/registry.ts
      ├─ navigation.ts           # sidebar groups + bottom-nav slots from route metadata
      └─ AIDrawerHost.svelte     # desktop side-drawer host (renders the AI feature's public drawer)
```

Each component/helper is **one file**; a folder inside `lib/ui/` is just grouping. `reader` font preferences are **feature state** (`features/quran/state/reader.svelte.ts`) because only the reader features use them — shared only if a second feature needs them.

### 4.2 `features/` — one isolated folder per feature

```text
frontend/src/features/<name>/
├─ index.ts              # PUBLIC surface: export routes (+ nav metadata) and public components only
├─ routes.ts             # RouteDef[] with nav metadata (slot, group, order, icon, labelKey)
├─ api.ts                # typed wrappers around lib/api/<service>.ts + shared types
├─ state/                # feature state (runes) split per concern: *.svelte.ts
├─ screens/              # one screen per file: XxxScreen.svelte (≤ 250 lines each)
├─ components/           # feature-private components (≤ 250 lines each)
├─ helpers.ts            # (optional) pure feature helpers
├─ constants.ts          # (optional) static lists/labels keys
└─ *.test.ts             # (optional) unit tests for helpers/state
```

**Catalogue:**

| Feature folder | Screens (route names) | Key private components |
|---|---|---|
| `home` | `home` | `GreetingHeader`, `PrayerCountdownCard`, `AskAIBox`, `DailyCard`, `ContinueReadingCard`, `IbadahSummaryCard`, `QuickActions` |
| `quran` | `quran.home`, `quran.surah`, `quran.surahInfo`, `quran.search`, `quran.bookmarks`, `quran.listen`, `quran.tracker` | `SurahListItem`, `AyahRow`, `ReaderToolbar`, `ReaderSettingsSheet`, `SearchResultRow`, `SurahInfoHero`, `SurahInfoNuzul`, `SurahInfoTheme`, `SurahInfoHighlights`, `SurahInfoExtras`, `SurahInfoPreviewCard` |
| `hadith` | `hadith.home`, `hadith.books`, `hadith.reader`, `hadith.search`, `hadith.bookmarks` | `CollectionCard`, `BookListItem`, `HadithCard`, `HadithToolbar` |
| `prayer` | `prayer.home`, `prayer.month`, `prayer.qibla`, `prayer.settings` | `PrayerTimesCard`, `PrayerTimesTable`, `NextPrayerCard`, `QiblaCompass`, `LocationPicker` |
| `duas` | `duas.home`, `duas.category`, `duas.detail`, `duas.adhkar`, `duas.bookmarks` | `CategoryTile`, `DuaCard`, `AdhkarChecklist`, `AdhkarProgress` |
| `tasbih` | `tasbih.home`, `tasbih.history` | `TasbihCounter`, `PresetPicker`, `SessionSummary` |
| `worship` | `worship.today`, `worship.qaza`, `worship.habits`, `worship.habit` | `WorshipChecklist`, `QazaSummary`, `QazaForm`, `HabitCard`, `HabitForm`, `HabitHeatmap` |
| `journal` | `journal.list`, `journal.editor` | `EntryListItem`, `JournalEditor`, `TagPicker` |
| `calendar` | `calendar.month`, `calendar.day` | `MonthGrid`, `DayCell`, `EventForm`, `UpcomingList` |
| `daily` | `daily.today`, `daily.archive` | `DailyCard`, `DailyArchiveRow` |
| `ai` | `ai.chat`, `ai.settings` | `AIDrawer`, `AIChatPanel`, `MessageBubble`, `AIToolCallCard`, `ApprovalCard`, `CitationList`, `Composer`, `DisclaimerNote`, `ProviderSetupCard`, `SessionList`, `ProviderForm` |
| `mcp` | `mcp.settings` | `ServerPanel`, `TokenCard`, `SnippetCard`, `ExternalServerForm`, `ToolToggleList`, `CallLogTable` |
| `content` | `content.storage` | `ContentPackCard`, `StorageSummary`, `InstallProgress` |
| `backup` | `backup.home` | `BackupList`, `BackupActions`, `RestoreConfirm`, `BackupProgress` |
| `widgets` | `widgets.manage` | `WidgetPreviewCard`, `WidgetOptionsForm`, `WidgetInstanceRow`; **widget-window code** in `features/widgets/widget/`: `WidgetRoot.svelte` + one `<Kind>Widget.svelte` per widget kind |
| `settings` | `settings.home`, `settings.appearance`, `settings.profile`, `settings.about` | `SettingRow`, `ThemePicker`, `SectionLink` |
| `more` | `more` | `MoreGrid`, `MoreTile` |
| `search` | `search` | `SearchBar`, `ResultGroup`, `ResultRow` |

**Feature registry (`frontend/src/features/registry.ts`)** — the only place features are listed:

```ts
import { routes as home } from './home';
import { routes as quran } from './quran';
// ... one line per feature
export const featureRoutes = [...home, ...quran /* ... */];
```

Adding a feature = add its folder + one line here. Routes/nav are derived from route metadata; the shell needs no edits.

**Widget entry (`frontend/widget.html` → `src/widget-main.ts`):** the second Vite entry for desktop widget windows. It reads `?widget=<instanceId>`, mounts `features/widgets/widget/WidgetRoot.svelte` (the widget host — no shell/router code), fetches `WidgetsService.GetSnapshot`, subscribes to `widgets:snapshot`, and renders the component for that kind. Adding a widget kind = one `<Kind>Widget.svelte` file in `features/widgets/widget/` (≤ 250 lines) + one backend snapshot builder + (for Android) one native provider/layout set (§7).

**Example — `quran` frontend folder:**

```text
frontend/src/features/quran/
├─ index.ts
├─ routes.ts
├─ api.ts
├─ types.ts
├─ constants.ts
├─ state/
│  ├─ reader.svelte.ts          # font sizes, translation visibility, current surah/ayah
│  ├─ search.svelte.ts
│  └─ bookmarks.svelte.ts
├─ screens/
│  ├─ QuranHomeScreen.svelte
│  ├─ SurahReaderScreen.svelte
│  ├─ QuranSearchScreen.svelte
│  └─ QuranBookmarksScreen.svelte
└─ components/
   ├─ SurahListItem.svelte
   ├─ AyahRow.svelte
   ├─ ReaderToolbar.svelte
   ├─ ReaderSettingsSheet.svelte
   └─ SearchResultRow.svelte
```

---

## 5. File-size rule — playbook

### 5.1 Budgets by file role

| File role | Target | Hard cap |
|---|---|---|
| Go feature domain file (`search.go`, `bookmarks.go`) | 150–250 | **500** |
| Go `service.go` / `module.go` | 60–180 | **500** |
| Go `tools_*.go` | 150–300 | **500** |
| Go adapter (`shell/services/*_service.go`) | 80–250 | **500** |
| Pure algorithm file (`prayer/engine/times.go`) | 100–300 | **500** |
| SQL migration file | 20–150 | **500** (schema only) |
| Svelte `*Screen.svelte` | 80–220 | **500** |
| Svelte component | 40–180 | **500** |
| TS state/helper file | 40–200 | **500** |
| CSS file | 50–250 | **500** |
| Java host file | 60–250 | **500** |
| Any code file | — | **500** |

### 5.2 Split playbook — when a file hits ~350 lines

| File type | Split by |
|---|---|
| Go service file | Operation group → `<domain>.go` (`surahs.go`, `search.go`, …); types → `types.go`; validation → `validate.go` |
| Go tools file | `tools.go` (registration only) + `tools_read.go` + `tools_write.go`; split by resource if still large (`tools_search.go`) |
| Go importer | One `import_<kind>.go` per pack kind |
| Go algorithm | Extract cohesive logic into a **pure sub-package** (e.g. `engine/highlat.go`) with tests |
| Go test file | One `*_test.go` per behaviour/domain (`search_test.go`, `bookmarks_test.go`) |
| SQL migration | One concern per file, numbered `NNNN_topic.sql`; move bulk data to a content pack |
| Svelte screen | Extract child components into `components/`, state into `state/*.svelte.ts`, constants into `constants.ts` |
| Svelte component | Extract sub-parts; shared presentational pieces → `lib/ui/<group>/` (only if reused) |
| TS `api.ts` | Split per service (`api.ts` re-exports nothing heavy; move types to `types.ts`) |
| TS state file | One concern per `*.svelte.ts` |
| CSS file | Move tokens to `styles/tokens.css`, fonts/type to `styles/typography.css`, resets to `styles/base.css` |
| i18n file | One namespace file per feature in `lib/i18n/bn/` |
| Java host file | One class per file; extract helpers (`ExternalLinks`, `WailsBridge`, `NotificationHelper`) |

### 5.3 Never do this to stay under 500

- Do not compress code onto long lines or use minified style.
- Do not merge unrelated responsibilities into one "misc" file.
- Do not delete tests or comments to save lines.
- Do not exceed 500 "temporarily" — split first, then continue.

---

## 6. Naming conventions

| Kind | Convention | Example |
|---|---|---|
| Go files | `lowercase`; platform suffix `_desktop.go` / `_android.go`; tests `_test.go` | `paths_android.go`, `search_test.go` |
| Go packages | short, lowercase, singular | `quran`, `prayer`, `tools`, `packs` |
| Go types | `PascalCase`; one primary type per file matching the file name | `type Service struct` in `service.go` |
| Tool names | `<feature>_<verb>[_<noun>]`, snake_case | `quran_search`, `worship_mark_prayer` |
| Events | `islamic-guide:changed`, `ai:*`, `reminder:fired`, `backup:progress`, `content:progress`, `widgets:updated`, `widgets:snapshot`, `app:open-route`, `server:status` | see BACKEND.md §10 |
| SQL migrations | `NNNN_snake_topic.sql`, zero-padded, append-only | `0004_bookmarks.sql` |
| Svelte components | `PascalCase.svelte`; screens end in `Screen.svelte` | `AyahRow.svelte`, `QuranHomeScreen.svelte` |
| TS modules | `camelCase.ts`; runes state `name.svelte.ts`; tests `name.test.ts` | `reader.svelte.ts`, `format.test.ts` |
| Routes | `<feature>.<screen>` | `quran.surah`, `settings.appearance` |
| i18n keys | `<namespace>.<section>.<key>` in `bn/<namespace>.ts` | `quran.reader.bookmark` |
| CSS tokens | `--<group>-<name>` | `--color-primary`, `--radius-md`, `--space-4` |
| Content packs | `kebab-case` folder + `pack.json`; `packId` matches folder | `quran-translation-bn-default` |
| Services (Wails) | `XxxService` in `xxx_service.go` | `QuranService` in `quran_service.go` |
| Platform capabilities | interface in `platform.go`, impl files `capability_platform.go` | `Notifier` → `notify_android.go` |

---

## 7. Build assets, tools, packs

```text
build/
├─ config.yml                    # Wails product info (Islamic Guide, com.islamicguide.app, version) + dev mode
├─ appicon.png                   # master icon (8-point star medallion)
├─ Taskfile.yml                  # shared frontend build + bindings tasks
├─ windows/  Taskfile.yml · info.json · installer.nsi · icon.ico
├─ linux/    Taskfile.yml · islamic-guide.desktop · nfpm.yaml · appimage.yml · icons/
└─ android/
   ├─ Taskfile.yml · settings.gradle · build.gradle · gradle.properties · gradlew(.bat)
   ├─ scripts/androidtool/  main.go · deps.go · compile.go · assemble.go · adb.go
   └─ app/
      ├─ build.gradle
      └─ src/main/
         ├─ AndroidManifest.xml
         ├─ java/com/wails/app/  MainActivity.java · WailsBridge.java · ExternalLinks.java ·
         │  │                     NotificationHelper.java · CompassSensor.java · BackgroundService.java
         │  └─ widgets/          WidgetDataStore.java (reads <dataDir>/widgets/*.json) · WidgetRefreshWorker.java ·
         │                        WidgetRefreshScheduler.java · <Kind>WidgetProvider.java (one per widget kind)
         ├─ res/                 values/strings.xml (ইসলামিক সহায়িকা) · values/themes.xml · values/colors.xml (light/dark widget colors) ·
         │                        layout/widget_<kind>_<size>.xml (RemoteViews layouts) · xml/widget_info_<kind>.xml ·
         │                        mipmap-*/ (adaptive + legacy icons) · drawable/
         └─ jniLibs/<abi>/libwails.so     # generated by androidtool, gitignored

packs/                            # content pack recipes (data)
├─ README.md                      # pack format + how to build
├─ quran-text/pack.json           # manifest + source notes (+ build recipe)
├─ quran-translation-bn-default/pack.json
├─ quran-surah-info/               # 114 modular Bangla surah introduction JSON files
├─ duas-core/pack.json
├─ hadith-core-<id>/pack.json
└─ ...                            # one folder per pack; ids listed in docs/CONTENT.md

tools/
├─ checks/filelen/  main.go · scan.go · rules.go · allowlist.txt · scan_test.go
├─ checks/versionsync/  main.go · targets.go · targets_test.go
└─ packs/           main.go · manifest.go · build.go · verify.go   # recipe → archive + checksum
```

- `tools/checks/filelen` enforces R1. It scans every non-generated code file, fails on any file over 500 lines, and reads `allowlist.txt` (documented exceptions only).
- `tools/checks/versionsync` verifies version strings match across `internal/app/version.go`, `build/config.yml`, `build/windows/info.json`, `build/linux/nfpm/nfpm.yaml`, `build/android/app/build.gradle`, `frontend/package.json`.
- `tools/packs` builds pack archives from `packs/<id>/` into `internal/content/bundled/` (embedded by `internal/content`) or into an optional download bundle.

---

## 8. Runtime data folders

```text
<data dir>/
├─ islamic-guide.db (+ -wal / -shm)   # SQLite
├─ attachments/                       # optional user attachments
├─ content/                           # downloaded packs + staging
├─ widgets/                           # regenerated snapshot JSON read by Android AppWidget providers (not backed up)
├─ backups/                           # Android default backup folder
├─ exports/                           # Markdown/text exports
├─ logs/                              # rotating logs, no secrets
├─ secrets.fallback                   # only if OS secure storage unavailable (0600)
├─ islamic-guide-backup-*/            # backup staging (removed after zip)
└─ islamic-guide-restore-*/           # restore staging (removed after restore)
```

| Platform | Default data dir | Override |
|---|---|---|
| Windows | `%APPDATA%\IslamicGuide` | `ISLAMIC_GUIDE_DATA_DIR` |
| Linux | `$XDG_DATA_HOME/islamic-guide` or `~/.local/share/islamic-guide` | `ISLAMIC_GUIDE_DATA_DIR` |
| Android | App sandbox `filesDir/IslamicGuide` | `ISLAMIC_GUIDE_DATA_DIR` |

---

## 9. Feature finder map

Everything for one feature lives in exactly these places — search by feature name and you find all of it:

| Feature | Backend package | Wails adapter (`shell/services/`) | Frontend folder | i18n file | Tools prefix |
|---|---|---|---|---|---|
| Home | `internal/features/home` | `home_service.go` (`HomeService`) | `features/home` | `bn/home.ts` | — |
| Quran | `internal/features/quran` | `quran_service.go` (`QuranService`) | `features/quran` | `bn/quran.ts` | `quran_*` |
| Hadith | `internal/features/hadith` | `hadith_service.go` (`HadithService`) | `features/hadith` | `bn/hadith.ts` | `hadith_*` |
| Prayer / Qibla | `internal/features/prayer` | `prayer_service.go` (`PrayerService`) | `features/prayer` | `bn/prayer.ts` | `prayer_*` |
| Duas / Adhkar | `internal/features/duas` | `duas_service.go` (`DuasService`) | `features/duas` | `bn/duas.ts` | `duas_*` |
| Tasbih | `internal/features/tasbih` | `tasbih_service.go` (`TasbihService`) | `features/tasbih` | `bn/tasbih.ts` | `tasbih_*` |
| Worship tracker | `internal/features/worship` | `worship_service.go` (`WorshipService`) | `features/worship` | `bn/worship.ts` | `worship_*` |
| Journal | `internal/features/journal` | `journal_service.go` (`JournalService`) | `features/journal` | `bn/journal.ts` | `journal_*` |
| Calendar | `internal/features/calendar` | `calendar_service.go` (`CalendarService`) | `features/calendar` | `bn/calendar.ts` | `calendar_*` |
| Daily | `internal/features/daily` | `daily_service.go` (`DailyService`) | `features/daily` | `bn/daily.ts` | `daily_*` |
| Global search | `internal/features/search` | `search_service.go` (`SearchService`) | `features/search` | `bn/search.ts` | — |
| Backup | `internal/features/backup` | `backup_service.go` (`BackupService`) | `features/backup` | `bn/backup.ts` | `backup_*` |
| Widgets | `internal/features/widgets` | `widgets_service.go` (`WidgetsService`) | `features/widgets` + `widget.html` entry | `bn/widgets.ts` | `widgets_*` |
| AI assistant | `internal/ai` | `ai_service.go` (`AIService`) | `features/ai` | `bn/ai.ts` | — (uses all module tools) |
| MCP | `internal/mcp`, `internal/server` | `mcp_service.go` (`MCPService`) | `features/mcp` | `bn/mcp.ts` | — |
| Content packs | `internal/content` | `content_service.go` (`ContentService`) | `features/content` | `bn/content.ts` | — |
| Settings / About | `internal/app`, `kernel/store` | `app_service.go` (`AppService`) | `features/settings` | `bn/settings.ts` | — |
| More hub | — | — | `features/more` | `bn/nav.ts` | — |

---

## 10. Where does new code go?

| You are adding… | Put it in |
|---|---|
| New feature with data | `internal/features/<name>/` + `shell/services/<name>_service.go` + `frontend/src/features/<name>/` + `bn/<name>.ts` + one line in `app/wire_features.go` + one line in `features/registry.ts` |
| Operation in an existing feature | New `<domain>.go` (≤ 350 lines) in that feature + method on `Service`; add adapter method in its service file; add `lib/api/<name>.ts` wrapper + screen state |
| New AI/MCP tool | `tools_read.go` / `tools_write.go` in the owning feature; register in its `tools.go` |
| New table | New `migrations/NNNN_topic.sql` + entry in that feature's `migrations.go` |
| Cross-feature need | Interface in `internal/kernel/ports/` + adapter in `internal/app/ports.go` (backend) or import the other feature's `index.ts` public export (frontend) |
| New DB helper / pragma | `internal/kernel/store/` |
| New content corpus | Recipe in `packs/<id>/` + importer `import_<kind>.go` in the owning feature |
| New OS difference | `internal/platform/` — add shared interface + `*_desktop.go` and `*_android.go`; update `CROSS_PLATFORM.md` §9 |
| New shared UI primitive | `frontend/src/lib/ui/<group>/` (only if reused by 2+ features) |
| New widget kind | Backend builder `internal/features/widgets/snapshot_<kind>.go` + registration in `builders.go`; desktop component `frontend/src/features/widgets/widget/<Kind>Widget.svelte`; Android `<Kind>WidgetProvider.java` + `res/layout/widget_<kind>_<size>.xml` + `res/xml/widget_info_<kind>.xml` |
| Desktop widget window behavior | `internal/shell/widget_windows.go` (shared for Windows + Linux — no per-OS code) |
| New screen | `frontend/src/features/<name>/screens/` + route entry in its `routes.ts` |
| New user-visible string | `frontend/src/lib/i18n/bn/<namespace>.ts` (never hardcoded) |
| Color / spacing / radius | `frontend/src/styles/tokens.css` (documented in `FRONTEND.md` §8) |
| Platform build asset | `build/<platform>/` |
| Dev tooling | `tools/<area>/` (same 500-line rule) |

---

## 11. Adding a new feature — end-to-end checklist

1. **Backend:** create `internal/features/<name>/` with standard anatomy; implement `Module`; add migrations; implement service + domain files; add tools files; add tests.
2. **Adapters:** `internal/shell/services/<name>_service.go`; register in `shell/register.go`; add Wails bindings regenerated (`wails3 generate bindings -clean=true -ts -i`).
3. **Wiring:** one line in `internal/app/wire_features.go`; ports in `app/ports.go` if others consume it; content importer registered if it has packs.
4. **Frontend:** create `frontend/src/features/<name>/` (`index.ts`, `routes.ts`, `api.ts`, `state/`, `screens/`, `components/`); add `lib/api/<name>.ts`; add `lib/i18n/bn/<name>.ts`; add one line in `features/registry.ts`.
5. **Docs:** update `docs/STRUCTURE.md` §9 finder map, `docs/ROADMAP.md` checkboxes, `docs/PROGRESS.md`, `docs/ARCHITECTURE.md` tables, parity matrix if platform behavior changed.
6. **Checks:** `task test` (includes `task check:filelen`), frontend `npm run check && npm run build`, light/dark visual pass at phone + desktop widths.

---

## 12. Enforcement & exception register

**Automated checks (must pass before every commit / milestone):**

```bash
task check:filelen     # R1: fails on any code file > 500 lines
task check:versions    # version strings in sync
go test -count=1 ./internal/... ./tools/...
go test -tags sqlite_fts5 -count=1 ./internal/...
go vet ./...
cd frontend && npm run check && npm run build
```

- `.github/workflows/checks.yml` runs the same on push/PR; `desktop-packages.yml` adds platform packaging.
- `AGENTS.md` repeats R1–R7 so every contributor (human or AI) follows them.
- Code review questions: Is this in the right feature folder? Does anything import across features illegally? Is any file approaching 350 lines? Are strings in `bn/`? Are colors tokens?

**Exception register** — an entry here requires the project owner's prior approval; no exceptions have been granted.

| File | Approved max lines | Reason (why it cannot be split) | Approved by | Date |
|---|---|---|---|---|
| *(none)* | — | — | — | — |
