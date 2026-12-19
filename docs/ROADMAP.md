# Islamic Guide â€” Roadmap & Working Checklist

The master working document for **Islamic Guide** (à¦‡à¦¸à¦²à¦¾à¦®à¦¿à¦• à¦¸à¦¹à¦¾à¦¯à¦¼à¦¿à¦•à¦¾). Every task we need to build, test, package, and ship is listed here.

**How to use this file**

- `- [x]` = done Â· `- [ ]` = not started. When a milestone is in progress, add `(in progress)` to its heading and tick items as they land.
- Work one milestone at a time, in order, unless a note says it can run in parallel.
- A milestone is finished only when its **Done when** gate is true and the Definition of Done below is met.
- After each milestone: tick the boxes here, add a line to `docs/PROGRESS.md`, and update the parity matrix in `CROSS_PLATFORM.md` Â§9 if any platform behavior changed.
- This file replaces the planned `PLAN.md`: scope, content sources, and milestones all live here.

**Architecture docs:** [README.md](README.md) Â· [CROSS_PLATFORM.md](CROSS_PLATFORM.md) Â· [BACKEND.md](BACKEND.md) Â· [FRONTEND.md](FRONTEND.md) Â· [STRUCTURE.md](STRUCTURE.md)

**Reference implementation (read-only):** `../Persona/Persona` â€” `docs/ANDROID.md`, `docs/ARCHITECTURE.md`, `AGENTS.md`, `main.go`, `build/android/`.

**Fixed values:** module `islamic-guide` Â· app ID `com.islamicguide.app` Â· data dir `IslamicGuide` (`ISLAMIC_GUIDE_DATA_DIR`) Â· dev Vite port `9247` Â· local server `127.0.0.1:11437` Â· DB `islamic-guide.db` Â· version `0.1.0`.

---

## Progress board

| Milestone | Scope | Status |
|---|---|---|
| **M0** | Documentation & architecture | âœ… Done |
| **M1** | Research, content sources & final spec | â¬œ Not started |
| **M2** | Toolchain & repository skeleton | â¬œ Not started |
| **M3** | Backend foundation (runtime, store, secrets, registry, tools) | â¬œ Not started |
| **M4** | Frontend foundation & design system | â¬œ Not started |
| **M5** | Content pipeline & packs | â¬œ Not started |
| **M6** | Quran module (reader + search) | â¬œ Not started |
| **M7** | Prayer times & Qibla module | â¬œ Not started |
| **M8** | Hadith module | â¬œ Not started |
| **M9** | Duas & Adhkar module | â¬œ Not started |
| **M10** | Tasbih module | â¬œ Not started |
| **M11** | Worship tracker module (namaz, sunnah, qaza, habits) | â¬œ Not started |
| **M12** | Daily ayah / hadith module | â¬œ Not started |
| **M13** | Journal module | â¬œ Not started |
| **M14** | Calendar (Hijri) module | â¬œ Not started |
| **M15** | Home dashboard & global search | â¬œ Not started |
| **M16** | AI assistant (grounded chat, tools, approvals, audit) | â¬œ Not started |
| **M17** | MCP & local server | â¬œ Not started |
| **M18** | Backup & restore | â¬œ Not started |
| **M19** | Settings & content management | â¬œ Not started |
| **M20** | Windows build & packaging | â¬œ Not started |
| **M21** | Linux build & packaging | â¬œ Not started |
| **M22** | Android host, mobile parity & APK/AAB | â¬œ Not started |
| **M23** | Release engineering & CI | â¬œ Not started |
| **M24** | QA, performance & security hardening | â¬œ Not started |
| **M25** | Later wave â€” widgets on every device, sync, audio, dual language, more | â¬œ Not started |

**Dependency order:** M0 â†’ M1 â†’ M2 â†’ M3 + M4 â†’ M5 â†’ M6 â†’ M7 â†’ M8 â†’ M9 â†’ M10 â†’ M11 â†’ M12 â†’ M13 â†’ M14 â†’ M15 â†’ M16 â†’ M17 â†’ M18 â†’ M19 â†’ M20 â†’ M21 â†’ M22 â†’ M23 â†’ M24 â†’ M25. M20/M21 can run alongside M16â€“M19 as smoke builds.

---

## Definition of Done (every milestone)

- [ ] Feature implemented in the **shared** layer first; code lives in the right feature/shared folder and follows the import matrix + standard anatomy in [STRUCTURE.md](STRUCTURE.md).
- [ ] **File-size rule (`task check:filelen`) passes** â€” no code file over 500 lines, no split-avoidance tricks (STRUCTURE.md Â§1 R1).
- [ ] `go test -count=1 ./internal/... ./tools/...` passes.
- [ ] `go test -tags sqlite_fts5 -count=1 ./internal/...` passes.
- [ ] `go vet ./...` is clean.
- [ ] `cd frontend && npm run check && npm run build` passes.
- [ ] Bindings regenerated if any Go service method or model changed (`wails3 generate bindings -clean=true -ts -i`).
- [ ] UI verified in light + dark at phone width (390Ã—844) and desktop width (1360Ã—860).
- [ ] No hardcoded Bangla strings outside `frontend/src/lib/i18n/bn/`; no raw hex colors outside `frontend/src/styles/tokens.css`.
- [ ] Parity matrix updated if OS-specific behavior was touched.
- [ ] ROADMAP boxes ticked; `docs/PROGRESS.md` entry added.
- [ ] No secrets, keystores, or build artifacts committed.

---

## M0 â€” Documentation & architecture (DONE)

- [x] Study Persona's cross-platform architecture (shared Go + Svelte, Wails v3, Android c-shared host).
- [x] Confirm product identity: Islamic Guide / à¦‡à¦¸à¦²à¦¾à¦®à¦¿à¦• à¦¸à¦¹à¦¾à¦¯à¦¼à¦¿à¦•à¦¾ / `com.islamicguide.app`.
- [x] Confirm v0.1 module set, Bangla-only UI, Baloo Da 2 UI font, Noto Naskh Arabic font.
- [x] Confirm design direction: emerald + gold + cream, light + dark (system default), modern minimal + subtle Islamic geometry.
- [x] Confirm Home screen content, mobile bottom nav (Home Â· Quran Â· Prayer Â· AI Â· More), AI layout (desktop drawer / mobile full screen), app icon direction.
- [x] Write `docs/README.md` (index + decisions at a glance).
- [x] Write `docs/CROSS_PLATFORM.md` (shells, parity contract, build, security, roadmap).
- [x] Write `docs/BACKEND.md` (modules, data, content packs, AI grounding, MCP, scheduler, backup, events).
- [x] Write `docs/FRONTEND.md` (shell, screens, components, reader, typography, i18n, design tokens, AI UX).
- [x] Write `docs/STRUCTURE.md` (repo tree, platform file list, runtime data layout, code placement rules).
- [x] Write `docs/ROADMAP.md` (this master checklist).

---

## M1 â€” Research, content sources & final spec

**Content sources & licensing** (record every choice in `docs/CONTENT.md` with source URL, license text/permission, version, file sizes, row counts)

- [ ] Quran Arabic text: choose source (e.g. Tanzil Uthmani text under its terms, or another redistributable mushaf text) and record terms.
- [ ] Quran Bangla translation: shortlist candidates with clear redistribution permission; pick bundled default + optional extras.
- [ ] Bangla tafsir: identify a source with permission (e.g. Islamic Foundation Bangladesh publications â€” request written permission if needed); mark bundled/optional/omitted.
- [ ] Hadith Arabic + Bangla: shortlist collections with usable data + translation permission (e.g. Sahih al-Bukhari, Sahih Muslim, Riyad as-Salihin, etc.); choose v0.1 set.
- [ ] Duas & Adhkar: choose core corpus (e.g. Hisnul Muslim / Fortress of the Muslim Bangla edition with permission) + categories.
- [ ] Hijri calendar: choose conversion algorithm (tabular/Umm al-Qura/custom adjustment) + Islamic observance list.
- [ ] Prayer times: collect reference tables for verification (Bangladesh + a few world cities) and finalize method list/defaults (e.g. Islamic Foundation Bangladesh default; MWL, Umm al-Qura, Karachi, ISNA, Egyptian, custom).
- [ ] Cities dataset: Bangladesh districts/upazilas + major world cities (name Bangla + English, lat/lon, timezone).
- [ ] Tasbih presets, worship defaults (5 farz, sunnah muakkadah/rawatib, witr, tilawat, zikr, fasting), daily ayah/hadith curated set size.
- [ ] Write pack list: which packs are **bundled** vs **optional download** in v0.1, with size estimates.

**Spec finalization**

- [ ] `docs/CONTENT.md`: pack catalogue (id, kind, source, license, language, size, bundled/optional).
- [ ] `docs/ARCHITECTURE.md`: final table list per module (columns, indexes, FTS tables) + tool names/schemas.
- [ ] `docs/DESIGN.md`: finalize tokens from `FRONTEND.md` Â§8 (colors, type, spacing, icon set, component states).
- [ ] `docs/ANDROID.md`: initialize parity log (starts empty; filled in M22).
- [ ] `docs/PROGRESS.md`: initialize milestone log.
- [ ] `docs/RELEASE.md`: release checklist draft.
- [ ] `AGENTS.md`: golden rules, platform behavior map, check commands (from Persona's `AGENTS.md`).
- [ ] AI system prompt draft in Bangla + 15+ grounding test cases (citation required, unknown answer, fiqh refusal, fabricated reference rejection).
- [ ] Final app icon design spec (8-point star medallion, emerald/cream/gold) as SVG + exported PNG sizes.
- [ ] Optional: research Persona's Android host details that will be reused in M22.

**Done when:** every content source has a recorded license status; bundle/optional pack list is fixed; module tables and tool names are documented; design tokens and icon spec are final.

---

## M2 â€” Toolchain & repository skeleton

**Toolchain (dev machine)**

- [ ] Go 1.26+ installed, CGO enabled.
- [ ] Wails v3 CLI installed (`wails3` on PATH).
- [ ] Node.js 22+ and npm.
- [ ] Windows: MinGW-w64 gcc on PATH (`CC` set).
- [ ] Linux (when available): GTK 3 + WebKit2GTK 4.1 dev packages.
- [ ] Android: JDK 21, Android SDK platform 35 + build-tools 35.0.0 + platform-tools, NDK 26.3+.
- [ ] Task runner available (`task` or `wails3 task`).

**Repository skeleton (per [STRUCTURE.md](STRUCTURE.md))**

- [ ] `git init` + first commit (already initialised locally as `main`; remote `Toamun` added when pushing).
- [ ] `go mod init islamic-guide` (`go 1.26.0`).
- [ ] `.gitignore`, `.editorconfig` (UTF-8, LF, final newline).
- [ ] Empty folder skeleton created exactly as `STRUCTURE.md` Â§2â€“Â§4: `internal/{platform,kernel,content,ai,mcp,server,shell,features,app}`, `frontend/src/{styles,assets,lib,shell,features}`, `build/{windows,linux,android}`, `packs/`, `tools/`.
- [ ] `tools/checks/filelen/` â€” `main.go`, `scan.go`, `rules.go`, `allowlist.txt`, `scan_test.go`: enforces the **500-line rule** (R1) from day one.
- [ ] `tools/checks/versionsync/` â€” `main.go`, `targets.go`, `targets_test.go` (version check skeleton).
- [ ] Root `Taskfile.yml` (dev, build, run, package, test, check:filelen, check:versions, check:frontend, includes for windows/linux/android) + `build/Taskfile.yml`.
- [ ] `internal/app/version.go` â€” `Version`, `AppName`, `AppID` constants.
- [ ] `main.go` â€” ~40 lines: embed `frontend/dist`, call `shell.Run(assets)`.
- [ ] `main_android.go` â€” `//go:build android` entrypoint registration.
- [ ] `internal/shell/app.go` â€” Wails v3 app creation, placeholder window (title à¦‡à¦¸à¦²à¦¾à¦®à¦¿à¦• à¦¸à¦¹à¦¾à¦¯à¦¼à¦¿à¦•à¦¾, 1360Ã—860, min 960Ã—640, background cream), `Run()`.
- [ ] `internal/shell/register.go` â€” service registration list; `internal/shell/services/app_service.go` â€” `AppService.GetStatus` stub.
- [ ] `frontend/` scaffold: `package.json`, `vite.config.ts`, `tsconfig.json`, `svelte.config.js`, `index.html` (CSP, `viewport-fit=cover`), `src/main.ts`, `src/App.svelte` placeholder, `src/app.css` importing `styles/*.css`.
- [ ] Wails bindings generation works (`frontend/bindings/` produced).
- [ ] `wails3 dev -config ./build/config.yml` opens the desktop window on Windows.
- [ ] `npm run check` and `npm run build` pass; `task check:filelen` passes.
- [ ] `AGENTS.md` committed (rules R1â€“R7, check commands, parity rules from Persona's agent guide).
- [ ] `.github/workflows/checks.yml` skeleton running tests + filelen + frontend checks.

**Done when:** dev window opens showing live backend status from `AppService.GetStatus`; `task check:filelen` and frontend build/checks pass; skeleton matches `STRUCTURE.md`; committed.

---

## M3 â€” Backend foundation

All packages below follow the layer/import matrix in [STRUCTURE.md](STRUCTURE.md) Â§1 R3â€“R4; every file stays inside its role budget (R1).

**Platform boundary (`internal/platform/`)** â€” the only OS-specific Go package

- [ ] `platform.go`: capability interfaces (`Paths`, `SecureStore`, `Notifier`, `Lifecycle`, `Compass`, `Haptics`) + `LocalServerSupported()`.
- [ ] `paths_desktop.go` (`!android`): `%APPDATA%\IslamicGuide`, XDG data dir, macOS fallback; `paths_android.go` (`android`): `filesDir/IslamicGuide` via Wails mobile storage path.
- [ ] `secure_desktop.go` (`!android`): `go-keyring`; `secure_android.go` (`android`): `application.Mobile.Secure*`.
- [ ] `server_desktop.go` (`!android`, true) / `server_android.go` (`android`, false).
- [ ] `notify_desktop.go` / `notify_android.go`, `lifecycle_desktop.go` / `lifecycle_android.go`, `sensor_desktop.go` / `sensor_android.go`, `haptics_desktop.go` / `haptics_android.go` â€” compilable stubs first, full behavior in M22.
- [ ] Tests for path helpers and `ISLAMIC_GUIDE_DATA_DIR` override.

**Store (`internal/kernel/store/`)**

- [ ] `store.go`: open SQLite with pragmas (WAL, foreign_keys, busy_timeout, synchronous, page_size), `SetMaxOpenConns(1)`; `tx.go`: transaction helper.
- [ ] `migrations.go`: `schema_migrations(module, version, applied_at)`, per-module ordered application in transaction, append-only guard; embeds the core schema from `kernel/store/migrations/`.
- [ ] `settings.go`: typed get/set + validation (`mcp_port`, `timezone`, `theme`, etc.).
- [ ] `attachments.go`: metadata table + file storage under `<dataDir>/attachments/<feature>/`.
- [ ] `audit.go`: `activity_log`, `audit_log` tables + insert/query helpers.
- [ ] `fts.go`: FTS5 availability detection, external-content helpers, rebuild helper, `LIKE` fallback.
- [ ] Core table migrations (schema only): settings, attachments, tags, activity_log, audit_log, content_packs, ai_*, mcp_*, local_tokens, backup_runs.
- [ ] Tests: migrations apply once, rollback on error, FTS fallback, settings validation.

**Secrets (`internal/kernel/secrets/` over `internal/platform` secure store)**

- [ ] `secrets.go`: `Store` interface (`Set/Get/Delete/Has`), key naming convention (`keys.go`); `fallback.go`: `0600` fallback file.
- [ ] Integration with `platform.SecureStore` (desktop keyring / Android secure storage) with fallback when unavailable.
- [ ] Tests: fallback file permissions, round-trip, missing key behaviour.

**Kernel contracts (`internal/kernel/`)**

- [ ] `events/` (`names.go`, `payloads.go`, `bus.go`): all event names + payload structs + emit hook.
- [ ] `module/` (`module.go`, `registry.go`): `Module` interface, `Registry` (fixed order, names, migrations collection, start/stop, lookup by name).
- [ ] `tools/` (`tool.go`, `registry.go`, `schema.go`, `envelope.go`): `Tool`, `ToolKind`, `Registry` (register, list, lookup, strict JSON-schema validation), result envelope `{ok,data|error}`, name regex.
- [ ] `ports/`: cross-feature interfaces only (`quran.go`, `hadith.go`, `prayer.go`, `duas.go`, `daily.go`, `worship.go`, `content.go`, `search.go`).
- [ ] `packs/` (`manifest.go`, `importer.go`, `kinds.go`): pack manifest struct, `Importer` interface, `TableSpec`, kind constants.
- [ ] Approval/audit wrapper skeleton: write/delete hooks with `before_json` snapshot via the feature's get-tool, `audit_log` statuses, undo dispatch (full logic in M16).
- [ ] Tests: registry order, duplicate tool rejection, schema validation, delete-never-auto-approved rule.

**Content core (`internal/content/`)**

- [ ] `manifest.go` (checksum verify, `minAppVersion`), `archive.go` (zip read/write + safety limits), `registry.go` (installed packs, available list, storage stats), `importer.go` (orchestration skeleton, full logic in M5), `bundle.go` (`//go:embed bundled/*.zip`), `download.go` (skeleton), `stats.go`.
- [ ] `internal/kernel/textnorm/` (`arabic.go`, `bangla.go`, `translit.go`): Arabic harakat/tatweel stripper for search keys, Bangla Unicode normalization, Arabicâ†”Bangla transliteration helper; unit tests with real examples.

**Scheduler, notify, server**

- [ ] `internal/kernel/scheduler/` (`scheduler.go`, `job.go`, `clock.go`): ticker job runner, job registration, last-run/error tracking, panic-safe; tests with fake clock.
- [ ] `internal/kernel/notify/notify.go`: reminder hook type + dispatch to `platform.Notifier`.
- [ ] `internal/server/` (`server.go`, `routes.go`, `mcp_handler.go` skeleton): `Options{Port, Disabled}`, `Start/Stop/Running/BaseURL`, `GET /health` â†’ `{status, version, name}`, 127.0.0.1 binding only, port-conflict error surfaced; tests (health, disabled mode, port conflict).

**Composition root (`internal/app/`)**

- [ ] `runtime.go`: `Runtime` struct, `Start(Config)`, `Close()` (store â†’ secrets â†’ content â†’ module registry â†’ engines â†’ scheduler â†’ server).
- [ ] `wire_core.go`, `wire_features.go` (one line per feature), `wire_ai.go` (skeleton), `ports.go` (port adapters).
- [ ] `internal/shell/register.go` + `services/app_service.go` return runtime status: data dir, DB schema version, features list, local server state.
- [ ] Tests: start/close with temp data dir, double-close safe.

**Done when:** `wails3 dev` shows runtime status (data dir, DB schema version, features list, local server state); `go test` passes for plain + `sqlite_fts5` tags; filelen check passes.

---

## M4 â€” Frontend foundation & design system

All files follow the frontend layer/import matrix in [STRUCTURE.md](STRUCTURE.md) Â§1 R5 and the 500-line rule (R1).

**Design tokens, styles & fonts**

- [ ] `frontend/src/styles/tokens.css`: `:root` + `.dark` tokens from `FRONTEND.md` Â§8.1 (bg, surface, surface-muted, border, text, text-muted, primary*, accent*, success, warning, danger, info, overlay), radius, spacing, shadows, transitions.
- [ ] `frontend/src/styles/base.css` (reset, focus-visible, scrollbars, selection), `styles/typography.css` (type scale, Arabic base), `styles/motion.css` (transitions + `prefers-reduced-motion`); `app.css` imports Tailwind v4 + these files only.
- [ ] `color-scheme` + `html.dark` handling; base typography (Baloo Da 2 for UI, Noto Naskh Arabic class for Arabic).
- [ ] Download and bundle **Baloo Da 2** woff2 (weights 400â€“800, Bangla + Latin subsets) in `frontend/src/assets/fonts/` + `OFL.txt`.
- [ ] Download and bundle **Noto Naskh Arabic** woff2 (weights 400â€“700) + `OFL.txt`.
- [ ] `@font-face` declarations in `typography.css`, preload critical weights, `font-display: swap`, verify zero network font requests.
- [ ] Custom SVG icon set in `frontend/src/assets/icons/`: qibla compass, tasbih beads, mosque dome, crescent, mushaf, 8-point star medallion.
- [ ] App icon master `build/appicon.png` (emerald field, cream star, gold crescent-star) + size exports (256/512/1024).

**i18n, routing types, theme, platform glue**

- [ ] `lib/routing/types.ts`: `RouteDef`, `NavEntry`, `RouteParams`; `lib/routing/params.ts` helpers.
- [ ] `lib/i18n/bn/` namespaces (one file each, â‰¤ 350 lines): `common.ts`, `nav.ts`, `errors.ts` + placeholder namespace per feature; `bn/index.ts` merges them.
- [ ] `lib/i18n/format.ts`: Bangla numerals, Bangla/Hijri/Gregorian date formatting, relative time, time formatting, input digit normalization; tests.
- [ ] `lib/i18n/index.ts`: `t(key, params)` + locale state (bn only for now, structure ready for en).
- [ ] `lib/stores/theme.svelte.ts`: `system | light | dark`, OS change listener, persist via settings, `.dark` toggle.
- [ ] `lib/platform/viewport.svelte.ts`: `isMobileViewport()` (max-width 899px); `lib/platform/back.svelte.ts`: handler stack + `islamic-guide:back` listener; `share.ts`, `haptics.ts` (fallbacks).
- [ ] Feature-owned state rule: reader prefs live in `features/quran/state/` (M6), AI chat state in `features/ai/state/` (M16) â€” nothing feature-specific goes into `lib/stores/`.

**API layer & shared stores**

- [ ] `lib/api/client.ts`: wrapper around generated bindings with unified error handling (Bangla messages); `lib/api/errors.ts`.
- [ ] `lib/api/events.ts`: typed `on('islamic-guide:changed' | 'ai:*' | 'reminder:fired' | 'backup:progress' | 'content:progress' | 'widgets:*' | 'server:status')`.
- [ ] `lib/api/app.ts`: status, settings get/set.
- [ ] `lib/stores/app.svelte.ts`: active route + params, back stack, profile, status.
- [ ] `lib/stores/notifications.svelte.ts`: reminder feed + unread count.
- [ ] `lib/stores/palette.svelte.ts`: command palette / search open state.
- [ ] `lib/stores/toast.svelte.ts`: toast queue (Bangla, calm styling).

**Shell & navigation (`frontend/src/shell/`)**

- [ ] `Sidebar.svelte` (brand mark + à¦‡à¦¸à¦²à¦¾à¦®à¦¿à¦• à¦¸à¦¹à¦¾à¦¯à¦¼à¦¿à¦•à¦¾, grouped nav, footer), `TopBar.svelte` (search trigger, date slot, AI toggle slot, notifications), `MobileDrawer.svelte`, `BottomNav.svelte` (à¦¹à§‹à¦® Â· à¦•à§à¦°à¦†à¦¨ Â· à¦¨à¦¾à¦®à¦¾à¦œ Â· AI Â· à¦†à¦°à¦“, safe-area padding).
- [ ] `router.svelte.ts` (`navigate(name, params)`, `goBack()`, active route), `routes.ts` (builds from `features/registry.ts`), `navigation.ts` (sidebar groups + bottom-nav slots from route metadata), `AIDrawerHost.svelte` (stub until M16).
- [ ] `frontend/src/features/registry.ts` + placeholder feature folders for every feature (each with `index.ts` exporting routes; placeholder screens allowed).
- [ ] `App.svelte` thin root: desktop shell â‰¥ 900px / mobile shell < 900px, overlay hosts (toast/modal/drawer), screen outlet.
- [ ] More hub placeholder route listing features not in the bottom nav.

**Shared UI primitives (`frontend/src/lib/ui/`)** â€” one component per file, â‰¤ 250 lines

- [ ] `forms/`: Button (primary/secondary/ghost/danger, sizes, loading), IconButton, Input, Select, Textarea, Checkbox, Switch, SearchInput, Stepper.
- [ ] `overlay/`: Modal, Drawer, ConfirmDialog (focus trap, Escape, mobile full-width), Toast, ToastHost, ModalHost.
- [ ] `layout/`: PageHeader, SectionTitle, Tabs, Card, EmptyState, Skeleton, BottomSheet.
- [ ] `data/`: Badge, Chip, Table, ProgressBar, ProgressRing, Heatmap.
- [ ] `text/`: ArabicText, BanglaNumber, CitationChip, AppIconMark (geometric star SVG), GeometricDivider.
- [ ] Component verification pass in light + dark, mobile + desktop.

**Done when:** app shell navigates between placeholder feature routes on desktop and mobile layouts; all tokens/fonts render correctly offline; `npm run check && npm run build` pass; visual check at 390px and 1360px in both themes; `task check:filelen` passes.

---

## M5 â€” Content pipeline & packs

**Importer engine (`internal/content/` + `internal/kernel/packs/`)**

- [ ] Finalize pack manifest schema in `internal/kernel/packs/manifest.go` (per `BACKEND.md` Â§5.1) + validation; pack kinds in `kinds.go`.
- [ ] Pack archive format (`internal/content/archive.go`): zip with `manifest.json` + data files (JSONL/CSV) + optional license file; safety limits.
- [ ] Importer (`internal/content/importer.go`): table allowlist per pack kind, checksum verification, `minAppVersion` gate, batched transactions, idempotent re-import, upgrade path; orchestration only â€” each feature supplies its own `import_<kind>.go`.
- [ ] Pack removal: delete pack rows, run incremental `VACUUM`, protect built-in packs.
- [ ] FTS index rebuild once per pack import; external-content FTS tables with triggers.
- [ ] Bundled packs (`internal/content/bundle.go`): `go:embed bundled/*.zip`, first-run import on startup with progress, fast path when already installed.
- [ ] Optional downloads (`internal/content/download.go`): HTTPS-only fetch, size cap, checksum verify, staging in `<dataDir>/content`, resume/retry, `content:progress` events.
- [ ] `content_packs` rows updated with size/row counts/checksum/installed_at; `stats.go` storage stats.
- [ ] `ContentService` + `internal/shell/services/content_service.go`: list installed, list available, install, remove, storage stats, compact DB, update check.
- [ ] Pack builder `tools/packs/` (`main.go`, `manifest.go`, `build.go`, `verify.go`): converts raw sources per `packs/<pack-id>/pack.json` recipe into checksummed archives in `internal/content/bundled/` (or optional bundle output).
- [ ] Tests: import idempotency, checksum failure, version gate, remove + vacuum, FTS search after import, normalization cases, archive safety limits.

**First packs (recipes in `packs/<pack-id>/`; catalogue in `docs/CONTENT.md`)**

- [ ] `quran-text` (Arabic, Uthmani) pack recipe + built archive imported.
- [ ] `quran-translation-bn-default` (default Bangla) pack built and imported.
- [ ] `duas-core` pack built and imported.
- [ ] `hadith-core-*` pack(s) built (at least the first collection set chosen in M1).
- [ ] Hijri calendar data seeded (small constant data in `features/calendar/hijri/` or pack â€” decided in M1).
- [ ] Cities dataset seeded via pack/importer (Bangladesh + world cities).
- [ ] Optional packs list wired in content registry (even if content is added later).

**Done when:** fresh data dir auto-imports bundled packs on first start; Settings â†’ Content (via `ContentService`) reports accurate sizes/counts; removing an optional pack frees space; corpus-size latency test passes.

---

## M6 â€” Quran module (reader + search)

**Backend (`internal/features/quran`)**

- [ ] Migrations: `surahs`, `ayahs`, `quran_translations`, `quran_tafsir`, `quran_bookmarks`, `quran_last_read` (+ FTS5 tables).
- [ ] Pack importers: `quran_text`, `quran_translation`, `quran_tafsir`.
- [ ] Service: `ListSurahs`, `GetSurah(number, translationId)`, `GetAyah(surah, ayah, translationId)`, `Search(query, translationId, limit, offset)`, `ListTranslations`, `AddBookmark`, `DeleteBookmark`, `ListBookmarks`, `GetLastRead`, `SetLastRead`.
- [ ] Search: FTS5 ranked, Arabic + Bangla translation search, snippet with reference, pagination; normalized query.
- [ ] Tools: `quran_search`, `quran_get_ayah`, `quran_get_surah`, `quran_list_translations`, `quran_list_bookmarks`, `quran_get_last_read`, `quran_add_bookmark`, `quran_set_last_read`, `quran_delete_bookmark`.
- [ ] Tests: import, surah/ayah fetch, search ranking + fallback, bookmarks, last read, tool schemas/handlers.
- [ ] `internal/shell/services/quran_service.go` + `islamic-guide:changed` events.

**Frontend (`frontend/src/features/quran`)**

- [ ] Quran home: last-read card (continue), tabs/list for Surah / Bookmarks / Search.
- [ ] `SurahListItem`: number medallion, Arabic name, Bangla name/meaning, ayah count, Makki/Madani badge.
- [ ] Reader: continuous surah scroll, `AyahRow` (Arabic + Bangla translation + reference + actions), verse-number 8-point star medallion.
- [ ] Reader controls: translation picker (installed translations), translation show/hide, Arabic size slider, translation size slider, jump-to-ayah, previous/next surah.
- [ ] Verse actions: bookmark toggle, copy (Arabic + translation + reference), share (Wails/platform share or copy fallback).
- [ ] Search screen: input, results with reference + snippet, tap opens reader at ayah, empty/loading states.
- [ ] Bookmarks list with remove + open.
- [ ] Auto-save last read as user scrolls/opens; "continue reading" updates Home.
- [ ] Mobile single-pane navigation with back handling; desktop two-pane (list + reader).
- [ ] Light/dark + 390px/1360px verification.

**Done when:** user can browse all surahs, read Arabic + Bangla translation, search, bookmark, and resume last read; all tests pass.

---

## M7 â€” Prayer times & Qibla module

**Backend (`internal/features/prayer`)**

- [ ] Prayer-time engine (pure Go): solar position (NOAA algorithm), imsak, fajr, sunrise, dhuhr, asr, maghrib, isha, midnight, last third; methods: Islamic Foundation Bangladesh, Muslim World League, Umm al-Qura, Karachi, ISNA, Egyptian, Custom (fajr/isha angles, maghrib delay, imsak offset); Asr: Hanafi / Shafi; high-latitude rules (Middle of Night, Seventh of Night, Angle-Based, None); timezone/DST handling.
- [ ] Qibla: great-circle bearing to Kaaba + distance; tests against known city bearings.
- [ ] Migrations: `prayer_settings`, `prayer_locations` (saved cities with lat/lon/timezone), seeded cities.
- [ ] Service: `GetTimes(date, location, settings)`, `GetMonth`, `GetNextPrayer(now)`, `GetQibla(location)`, `ListCities(query)`, `SetLocation`, `SetMethod`, `GetSettings`.
- [ ] Scheduler jobs: next-prayer computation + per-minute adhan reminder scan â†’ `reminder:fired` with prayer name; per-prayer enable/offset settings.
- [ ] Tools: `prayer_times_for_date`, `prayer_qibla`, `prayer_get_settings`, `prayer_set_location`, `prayer_set_method`.
- [ ] Tests: reference tables for Dhaka + world cities (Â±1â€“2 min tolerance), high-latitude cases, Asr madhab difference, qibla bearings, reminder firing.
- [ ] `internal/shell/services/prayer_service.go` + events.

**Frontend (`frontend/src/features/prayer`)**

- [ ] Prayer home: next prayer card with live countdown, today's five times + sunrise, active prayer highlight.
- [ ] Monthly table view (date, five times) for chosen month.
- [ ] Settings panel: location (search cities, manual lat/lon, timezone), method, Asr madhab, high-latitude rule, per-prayer reminder toggles + offsets.
- [ ] Qibla tab: `QiblaCompass` dial with bearing + distance, instructions; device compass hook interface (Android implementation in M22) with manual fallback.
- [ ] Notification permission prompt hook (mobile) + in-app reminder toast.
- [ ] `PrayerTimesCard` reusable component wired for Home.
- [ ] Light/dark + mobile/desktop verification.

**Done when:** times match reference data for Dhaka and test cities; countdown and reminders fire; qibla bearing renders; settings persist.

---

## M8 â€” Hadith module

**Backend (`internal/features/hadith`)**

- [ ] Migrations: `hadith_collections`, `hadith_books`, `hadiths`, `hadith_translations`, `hadith_bookmarks` (+ FTS5).
- [ ] Pack importer: `hadith_collection`.
- [ ] Service: `ListCollections`, `ListBooks(collectionId)`, `ListHadiths(bookId, page)`, `GetHadith(id, translationLang)`, `Search(query, collectionId, limit, offset)`, bookmark add/delete/list.
- [ ] Tools: `hadith_search`, `hadith_get`, `hadith_list_collections`, `hadith_list_bookmarks`, `hadith_add_bookmark`, `hadith_delete_bookmark`.
- [ ] Tests: import, search, pagination, bookmarks, tools.
- [ ] `internal/shell/services/hadith_service.go` + events.

**Frontend (`frontend/src/features/hadith`)**

- [ ] Collections list with installed state + download/install prompt for optional packs.
- [ ] Collection â†’ books/chapters list.
- [ ] Reader: hadith cards (`HadithCard`) with Arabic, Bangla translation, grade/reference, bookmark; prev/next hadith navigation.
- [ ] Search with collection filter, results with snippet â†’ open hadith.
- [ ] Bookmarks list.
- [ ] Mobile single-pane + back handling; desktop list + reader.
- [ ] Light/dark + viewport verification.

**Done when:** at least the M1-chosen collections are readable with Bangla translation, searchable, and bookmarkable.

---

## M9 â€” Duas & Adhkar module

**Backend (`internal/features/duas`)**

- [ ] Migrations: `dua_categories`, `duas`, `dua_translations` (Bangla meaning + transliteration), `dua_bookmarks`, `adhkar_daily_progress` (+ FTS5 on Bangla meaning).
- [ ] Pack importer: `duas`.
- [ ] Service: `ListCategories`, `ListDuas(categoryId)`, `GetDua(id)`, `Search(query)`, bookmarks, `GetDailyAdhkar(date)`, `ToggleAdhkarItem(date, duaId)`, `GetAdhkarProgress(date)`.
- [ ] Tools: `duas_search`, `duas_list_categories`, `duas_get`, `duas_get_daily_adhkar`, `duas_add_bookmark`, `duas_toggle_adhkar_item`, `duas_delete_bookmark`.
- [ ] Tests: import, search, daily progress reset per date, tools.
- [ ] `internal/shell/services/duas_service.go` + events.

**Frontend (`frontend/src/features/duas`)**

- [ ] Categories screen (Morning/Evening adhkar, after prayer, sleep, travel, etc.).
- [ ] Dua list + `DuaCard` (Arabic, transliteration, Bangla meaning, reference, bookmark).
- [ ] Daily adhkar view with checkable items, repeat counts (e.g. à§© à¦¬à¦¾à¦°) and progress (`à§©/à§­`), completion state.
- [ ] Search across duas.
- [ ] Bookmarks list.
- [ ] Mobile/desktop + light/dark verification.

**Done when:** user can browse, search, bookmark duas and complete daily adhkar with persisted progress.

---

## M10 â€” Tasbih module

**Backend (`internal/features/tasbih`)**

- [ ] Migrations: `tasbih_presets` (seeded: à¦¸à§à¦¬à¦¹à¦¾à¦¨à¦¾à¦²à§à¦²à¦¾à¦¹, à¦†à¦²à¦¹à¦¾à¦®à¦¦à§à¦²à¦¿à¦²à§à¦²à¦¾à¦¹, à¦†à¦²à§à¦²à¦¾à¦¹à§ à¦†à¦•à¦¬à¦¾à¦°, à¦²à¦¾ à¦‡à¦²à¦¾à¦¹à¦¾ à¦‡à¦²à§à¦²à¦¾à¦²à§à¦²à¦¾à¦¹, à¦†à¦¸à§à¦¤à¦¾à¦—à¦«à¦¿à¦°à§à¦²à§à¦²à¦¾à¦¹, à¦¦à¦°à§à¦¦, custom), `tasbih_sessions` (preset, count, target, started_at, ended_at).
- [ ] Service: `ListPresets`, `CreatePreset`, `DeletePreset`, `StartSession`, `Count(sessionId)`, `ResetSession`, `EndSession`, `History(limit)`, `Summary`.
- [ ] Persist count on each tap; resume active session after app restart.
- [ ] Tools: `tasbih_list_presets`, `tasbih_get_session`, `tasbih_summary`, `tasbih_create_preset`, `tasbih_count`, `tasbih_reset`, `tasbih_delete_preset`.
- [ ] Tests: counting, reset, resume, history, tools.
- [ ] `internal/shell/services/tasbih_service.go` + events.

**Frontend (`frontend/src/features/tasbih`)**

- [ ] `TasbihCounter`: large circular tap target, count in Bangla digits, target ring (à§©à§© / à§§à§¦à§¦ / custom), haptic hook on mobile (if available), reset with confirm.
- [ ] Preset picker (horizontal chips) + custom dhikr creation.
- [ ] Session summary on completion (count, dhikr, time) + history list.
- [ ] Light/dark + mobile/desktop verification.

**Done when:** tapping increments and persists reliably across restarts; presets and history work.

---

## M11 â€” Worship tracker module (namaz, sunnah, qaza, habits)

**Backend (`internal/features/worship`)**

- [ ] Migrations: `worship_items` (seeded defaults: 5 farz, sunnah muakkadah/rawatib, witr, tilawat, zikr, fasting), `worship_day_status`, `qaza_entries` (prayer, kind [farz/sunnah/witr], count, note, updated_at), `qaza_makeups` (date, prayer, kind, count), `habits`, `habit_logs` (unique habit_id+date).
- [ ] Service: `GetDay(date)` (checklist with status), `MarkItem(date, itemId, status)`, `GetQazaSummary()` (remaining per prayer/kind), `AddQaza`, `UpdateQaza`, `DeleteQaza`, `MarkQazaMadeUp(prayer, kind, count)`, `ListHabits`, `AddHabit`, `UpdateHabit`, `ArchiveHabit`, `LogHabit(habitId, date, value)`, `HabitHistory(habitId, from, to)`, `Summary(date)`.
- [ ] Streak & completion computations in Go/SQL (no stale stored values); monthly heatmap data.
- [ ] Tools: `worship_get_day`, `worship_summary`, `worship_qaza_summary`, `worship_list_habits`, `worship_habit_history`, `worship_mark_prayer`, `worship_set_qaza`, `worship_add_habit`, `worship_log_habit`, `worship_delete_habit`, `worship_delete_qaza`.
- [ ] Tests: day marking, qaza add/make-up math, streak calc, habit logs, tools.
- [ ] `internal/shell/services/worship_service.go` + events.

**Frontend (`frontend/src/features/worship`)**

- [ ] Tabs: à¦†à¦œ (Today) Â· à¦•à¦¾à¦¯à¦¾ (Qaza) Â· à¦…à¦­à§à¦¯à¦¾à¦¸ (Habits).
- [ ] `WorshipChecklist`: farz/sunnah/witr rows with status toggle, progress summary, date switcher for past days.
- [ ] Qaza ledger: summary cards per prayer (remaining counts), add/edit/delete qaza, "made up" action reducing count, history.
- [ ] Habits: habit cards with progress, add/edit/archive habit, `HabitHeatmap` monthly grid, streak stats.
- [ ] Home ibadah summary wiring (`Summary`): namaz done count, qaza remaining, habit rings.
- [ ] Light/dark + mobile/desktop verification.

**Done when:** daily namaz/sunnah tracking, qaza accounting, and habits work end-to-end with correct streaks/totals and Home summary.

---

## M12 â€” Daily ayah / hadith module

**Backend (`internal/features/daily`)**

- [ ] Migrations: `daily_items` (date, kind [ayah/hadith], ref module + id), `daily_reads` (date, kind, read_at, saved).
- [ ] Deterministic selection: date-seeded from curated pool (no repeats until pool cycles); fallback if pool small.
- [ ] Service: `GetToday()`, `GetByDate(date)`, `MarkRead(date, kind)`, `ToggleSaved`, `History(from, to)`.
- [ ] Scheduler job: daily reminder (configurable time) â†’ `reminder:fired` with daily card summary.
- [ ] Tools: `daily_get_today`, `daily_get_history`, `daily_mark_read`.
- [ ] Tests: deterministic pick, cycle coverage, read state, tools.
- [ ] `internal/shell/services/daily_service.go` + events.

**Frontend (`frontend/src/features/daily` + Home card)**

- [ ] `DailyCard` on Home: today's ayah + daily hadith, Arabic + Bangla translation + reference, tap opens source reader.
- [ ] Daily screen: today's card expanded, archive by date, save/share.
- [ ] Reminder settings entry.
- [ ] Light/dark + viewport verification.

**Done when:** Home shows today's ayah/hadith deterministically, opens the source, and the archive/reminder work.

---

## M13 â€” Journal module

**Backend (`internal/features/journal`)**

- [ ] Migrations: `journal_entries`, `journal_tags`, `journal_entry_tags` (+ FTS5 on title/body).
- [ ] Service: `List(filter, page)`, `Get(id)`, `Create`, `Update`, `Delete`, `Search(query)`, tags management.
- [ ] Tools: `journal_list`, `journal_get`, `journal_search`, `journal_create`, `journal_update`, `journal_delete`.
- [ ] Tests: CRUD, FTS search, tags, tools.
- [ ] `internal/shell/services/journal_service.go` + events.

**Frontend (`frontend/src/features/journal`)**

- [ ] Entries list (date, title, excerpt, tags) + search + tag filter.
- [ ] Editor: title, Markdown body with preview, tags, autosave, delete confirm.
- [ ] Mobile single-pane list/editor with back handling; desktop two-pane.
- [ ] Light/dark + viewport verification.

**Done when:** entries can be written, searched, tagged, edited, and deleted with autosave.

---

## M14 â€” Calendar (Hijri) module

**Backend (`internal/features/calendar`)**

- [ ] Hijriâ†”Gregorian conversion (per chosen method; adjustable Â±1 day setting), Hijri month names in Bangla, Islamic observance table (Ramadan, Eid, Ashura, etc.).
- [ ] Migrations: `calendar_events` (title, description, start/end, all_day, hijri or gregorian basis, reminder_minutes, color/tag), `calendar_observances`.
- [ ] Service: `HijriToday()`, `ConvertDate`, `MonthView(hijriYear, hijriMonth)` or Gregorian month with Hijri overlay, `ListObservances`, event CRUD, `Upcoming(limit)`.
- [ ] Scheduler job: event reminders â†’ `reminder:fired`.
- [ ] Tools: `calendar_hijri_today`, `calendar_convert_date`, `calendar_list_events`, `calendar_list_observances`, `calendar_create_event`, `calendar_update_event`, `calendar_delete_event`.
- [ ] Tests: conversion round-trips, month lengths, observance dates, reminders, tools.
- [ ] `internal/shell/services/calendar_service.go` + events.

**Frontend (`frontend/src/features/calendar`)**

- [ ] Month view: Hijri month grid with Hijri day, Gregorian date, Bangla date; today highlight; observance markers.
- [ ] Day detail sheet: observances + events, add/edit event.
- [ ] Upcoming events list; reminder settings.
- [ ] Hijri + Bangla date widget for Home header.
- [ ] Light/dark + viewport verification.

**Done when:** month navigation, Hijri/Gregorian/Bangla dates, observances, and user events with reminders work.

---

## M15 â€” Home dashboard & global search

**Backend**

- [ ] `internal/features/home` (`HomeService`): aggregates other features only through `internal/kernel/ports` â€” next prayer + today's times, daily ayah/hadith, last Quran read, worship summary (namaz/qaza/habits), Hijri + Bangla date, greeting data.
- [ ] `internal/features/search` (`SearchService`): parallel search across Quran, hadith, duas, journal, bookmarks (via ports) with grouped results and limits.
- [ ] `internal/shell/services/home_service.go`, `internal/shell/services/search_service.go`; tests.

**Frontend (`frontend/src/features/home`, `frontend/src/features/search`)**

- [ ] Home layout per `FRONTEND.md` Â§2.5: header (greeting + Hijri/Bangla date), `PrayerTimesCard` with countdown, Ask AI box, `DailyCard`, continue reading card, ibadah summary card, quick actions (Tasbih, Duas, Qibla, Hadith).
- [ ] Desktop two-column grid; mobile single column with comfortable rhythm.
- [ ] Skeleton loading; empty states when location/daily data not ready (e.g. "à¦¨à¦¾à¦®à¦¾à¦œà§‡à¦° à¦¸à¦®à¦¯à¦¼ à¦¸à§‡à¦Ÿ à¦•à¦°à§à¦¨" CTA).
- [ ] Global search / command palette: input, grouped results, keyboard navigation, opens target screen/record.
- [ ] Light/dark + 320/390/1360px verification.

**Done when:** Home is fully functional from real data and global search jumps to any record.

---

## M16 â€” AI assistant

**Backend (`internal/ai`)**

- [ ] `internal/ai/providers/` (`client.go`, `stream.go`, `models.go`, `errors.go`): OpenAI-compatible client (`GET /models`, `POST /chat/completions` streaming + non-streaming, tools, tool_choice auto), timeouts, cancellation, error normalization (Bangla-friendly codes).
- [ ] Provider management: CRUD with `key_ref` in `internal/kernel/secrets`, test connection, model fetch â†’ `ai_models`, KeyRoute preset (`127.0.0.1:11435/v1`, `auto`).
- [ ] `internal/ai/chat/` (`engine.go`, `loop.go`, `approvals.go`, `sessions.go`, `citations.go`): sessions + messages persistence, streaming (`ai:delta`), tool loop (max 8 steps), read tools auto-run, write tools approval-gated (auto-approve off by default), delete tools always approval, pending approval map + cancel on stop/close, `ai:tool`, `ai:approval-request`, `ai:approval-resolved`, `ai:done`.
- [ ] System prompt (Bangla) in `internal/ai/prompts/` (`system_bn.md`, `prompts.go`, `context.go`) implementing `BACKEND.md` Â§6.3 grounding rules + screen context note + date/time/timezone.
- [ ] Citation capture: tool results with Quran/hadith/dua references stored as `citations_json` and emitted in final message.
- [ ] Audit + undo (`internal/ai/guard/audit.go`, `undo.go`): snapshots, statuses, undo handlers per tool kind, `audit_log` queries, undo API.
- [ ] `internal/ai/service.go` facade + all feature tools registered and wrapped (approval + audit + schema validation via `internal/kernel/tools`).
- [ ] Tests: provider client with mock server (stream + tool calls), tool loop max steps, approval/reject flow, delete always asks, audit/undo round-trips, prompt grounding test cases from M1.
- [ ] `internal/shell/services/ai_service.go` + events.

**Frontend (`frontend/src/features/ai` â€” screens/, components/, state/)**

- [ ] Desktop AI side drawer (resizable, persists open state) + top bar toggle; mobile full-screen AI screen + bottom-nav tab.
- [ ] Sessions list, new chat, rename/delete, message history, streaming text, Stop button, copy, retry on error.
- [ ] `AIToolCallCard` (running/done/failed, Bangla tool labels), `ApprovalCard` (summary + à¦…à¦¨à§à¦®à§‹à¦¦à¦¨/à¦ªà§à¦°à¦¤à§à¦¯à¦¾à¦–à§à¦¯à¦¾à¦¨), `CitationChip` â†’ opens reader at reference, `ArabicText` blocks from structured tool data.
- [ ] Disclaimer under composer + empty state: "AI-à¦à¦° à¦‰à¦¤à§à¦¤à¦° à¦­à§à¦² à¦¹à¦¤à§‡ à¦ªà¦¾à¦°à§‡à¥¤ à¦¦à§à¦¬à§€à¦¨à¦¿ à¦®à¦¾à¦¸à¦†à¦²à¦¾à¦¯à¦¼ à¦¨à¦¿à¦°à§à¦­à¦°à¦¯à§‹à¦—à§à¦¯ à¦†à¦²à§‡à¦®à§‡à¦° à¦ªà¦°à¦¾à¦®à¦°à§à¦¶ à¦¨à¦¿à¦¨à¥¤"
- [ ] No-provider setup card â†’ Settings â†’ AI; 3 example Bangla prompts; screen context passed from active screen.
- [ ] Settings â†’ AI: providers list/add/edit/delete/test, model picker, default model, auto-approve toggle, audit list with undo.
- [ ] Light/dark + mobile/desktop verification.

**Done when:** with a configured provider, a user can chat in Bangla, get grounded answers with tappable citations, approve/reject write actions, and undo from the audit list; no-provider state guides setup cleanly.

---

## M17 â€” MCP & local server

**Backend**

- [ ] Local server routes on desktop: `GET /health`, `/mcp` (Streamable HTTP, JSON-RPC 2.0), `GET /api/v1/...` reserved; port setting + conflict error; disabled on Android.
- [ ] MCP server: `initialize`, `tools/list` (read-only filter), `tools/call` (same handlers, `actor=mcp`, audit snapshots, `mcp_call_log`, no approval prompt), capabilities.
- [ ] Auth: bearer token (32 random bytes, base64url) in `internal/kernel/secrets` + `local_tokens`; 401 on missing/wrong; rotate; light per-token rate limit.
- [ ] MCP client: `stdio` (spawn on demand, keep alive, restart once, stop on close, stderr ring buffer) and `http` (url + headers); test connection â†’ `tools/list` â†’ `mcp_server_tools` sync; tools exposed to AI as `mcp_<server>_<tool>` with `readOnlyHint` mapping + 50k truncation.
- [ ] `MCPService` + `internal/shell/services/mcp_service.go` + `server:status` events.
- [ ] Tests: auth, read-only mode, tools/list/call, token rotation, client sync logic with fake server.

**Frontend (`frontend/src/features/mcp` â€” Settings â†’ MCP)**

- [ ] Server panel (desktop): status, URL, token reveal/copy/rotate, read-only toggle, copy-paste client snippets (Claude/Cursor/OpenCode style JSON).
- [ ] Android: "à¦²à§‹à¦•à¦¾à¦² MCP à¦¸à¦¾à¦°à§à¦­à¦¾à¦° à¦à¦‡ à¦¡à¦¿à¦­à¦¾à¦‡à¦¸à§‡ à¦‰à¦ªà¦²à¦¬à§à¦§ à¦¨à¦¯à¦¼" state, URL/token hidden.
- [ ] External servers: list, add/edit/delete (stdio/http), test connection, per-tool enable toggles, last call log view.
- [ ] Light/dark + viewport verification.

**Done when:** an external MCP client can list and call tools on desktop with bearer auth; read-only mode blocks writes; Android shows the server as unavailable; external MCP tools appear in AI chat.

---

## M18 â€” Backup & restore

**Backend (`internal/features/backup`)**

- [ ] Backup builder: `VACUUM INTO` snapshot in data-dir staging, copy attachments, `manifest.json` (app/schema version, installed packs, row counts, db sha256), non-secret `settings.json`, zip, retention (default 10), `backup_runs` row, `backup:progress` events.
- [ ] `Target` interface + `FolderTarget`; staging under `<dataDir>/islamic-guide-backup-*` (never `os.TempDir()`).
- [ ] Restore: manifest read, checksum + schema version checks, archive safety limits (entries, sizes, ratio, no symlinks), extraction bounds, pre-restore safety backup, stop jobs/streams/DB, replace DB (+ remove `-wal`/`-shm`) + attachments + settings, reopen, migrate, verify packs, emit change events.
- [ ] Scheduled auto backup job + startup stale check.
- [ ] Tools: `backup_list`, `backup_status`, `backup_now`.
- [ ] Tests: create â†’ restore round-trip, corrupt zip rejection, zip-bomb/limit rejection, schema-newer refusal, retention pruning, pack manifest check.
- [ ] `internal/shell/services/backup_service.go` + events.

**Frontend (`frontend/src/features/backup` â€” Settings â†’ Backup)**

- [ ] Backup panel: "à¦à¦–à¦¨à¦‡ à¦¬à§à¦¯à¦¾à¦•à¦†à¦ª à¦¨à¦¿à¦¨", target folder display + choose folder, backup list (date, size, trigger), retention setting, auto-backup toggle/time.
- [ ] Restore flow: pick file (or list), validation summary, destructive confirm + automatic safety backup, progress, reload state.
- [ ] Android: sandbox `backups/` folder for backups; "à¦«à¦¾à¦‡à¦² à¦¥à§‡à¦•à§‡ à¦°à¦¿à¦¸à§à¦Ÿà§‹à¦°" via SAF picker.
- [ ] Light/dark + viewport verification.

**Done when:** backup zip restores cleanly on desktop and Android (emulator), unsafe archives are refused, and scheduled backups run.

---

## M19 â€” Settings & content management

- [ ] Settings home with grouped sections: Profile & timezone, Appearance (system/light/dark), Language (à¦¬à¦¾à¦‚à¦²à¦¾), Location & prayer, Content & storage, AI, MCP, Backup & restore, About.
- [ ] Content & Storage panel: installed packs (size, version, source/license link, remove if optional), available packs (install), database size, row counts, "à¦¡à¦¾à¦Ÿà¦¾à¦¬à§‡à¦¸ à¦•à¦®à§à¦ªà§à¦¯à¦¾à¦•à§à¦Ÿ à¦•à¦°à§à¦¨" action, storage breakdown.
- [ ] Appearance: theme selector, preview; persisted instantly.
- [ ] Profile: name, timezone (default Asia/Dhaka), Hijri adjustment Â±1.
- [ ] About: version, data dir path, platform, license/OFL notices for bundled fonts and content.
- [ ] `AppService` methods for status/settings/open data folder; `ContentService` wiring.
- [ ] Mobile layout for Settings with back handling.
- [ ] Light/dark + viewport verification.

**Done when:** every setting persists and takes effect immediately; content packs can be installed/removed with live size updates.

---

## M20 â€” Windows build & packaging

- [ ] `build/windows/Taskfile.yml`: `windows:build` (production tags, `-H windowsgui`, `-ldflags "-w -s"`), `windows:package`.
- [ ] Icon `.ico` + version resource (`info.json`, `wails3 generate syso`).
- [ ] NSIS installer script (per-user install, start menu shortcut, uninstaller) â†’ `bin/islamic-guide-amd64-installer.exe`.
- [ ] Portable `bin/islamic-guide.exe` runs on a clean Windows profile (fresh `%APPDATA%\IslamicGuide`).
- [ ] First-run flow works: packs import, DB created, window shows Home.
- [ ] Smoke checks: launch, navigate main screens, backup, restart persistence.
- [ ] SHA-256 checksums generated.

**Done when:** both portable `.exe` and NSIS installer are produced from `wails3 task windows:*` and pass smoke checks.

---

## M21 â€” Linux build & packaging

- [ ] `build/linux/Taskfile.yml`: `linux:build` (`-tags gtk3,production,sqlite_fts5`), `linux:package`.
- [ ] `.desktop` entry, app icon sizes, nfpm `nfpm.yaml` metadata/version.
- [ ] AppImage recipe/asset.
- [ ] Run `linux:package` on a Linux host/CI runner â†’ `bin/islamic-guide`, `bin/islamic-guide.deb`, `bin/islamic-guide-x86_64.AppImage`.
- [ ] Smoke test: `/health` responds, app launches, data dir at XDG path, fresh-install import works.
- [ ] SHA-256 checksums generated.

**Done when:** all three Linux artifacts build in CI and the binary passes the launch + `/health` smoke test.

---

## M22 â€” Android host, mobile parity & APK/AAB

**Host project (`build/android`)**

- [ ] Gradle host project in `build/android/` (own layout per `STRUCTURE.md` Â§7; Persona's host is a reference only): `applicationId com.islamicguide.app`, `versionName 0.1.0`, `versionCode 1`, namespace/Java package `com.wails.app` (JNI symbols). Java host split into small classes: `MainActivity`, `WailsBridge`, `ExternalLinks`, `NotificationHelper`, `CompassSensor`, `BackgroundService`.
- [ ] `MainActivity` (WebViewAssetLoader at `https://wails.localhost`, origin-scoped `WebMessageListener` bridge + document-start shim, no `addJavascriptInterface`), `ExternalLinks`, back callback â†’ `islamic-guide:back`.
- [ ] Manifest: minimal permissions (INTERNET, ACCESS_NETWORK_STATE, POST_NOTIFICATIONS, foreground service only if used), `allowBackup="false"`.
- [ ] App name `à¦‡à¦¸à¦²à¦¾à¦®à¦¿à¦• à¦¸à¦¹à¦¾à¦¯à¦¼à¦¿à¦•à¦¾` in `strings.xml`; launcher + adaptive icons from `build/appicon.png`.
- [ ] `build/android/scripts/androidtool/` (`main.go`, `deps.go`, `compile.go`, `assemble.go`, `adb.go`): `check-deps`, `compile` (NDK, `GOOS=android`, `c-shared`, `-tags production|debug,android,sqlite_fts5`), `assemble`, `run-apk`, `ensure-emulator`, `logs`.
- [ ] `build/android/Taskfile.yml`: `install:deps`, `build`, `package`, `package:fat`, `bundle`, `bundle:fat`, `run`, `run:device`, `deploy-device`, `deploy-emulator`.

**Platform Go files**

- [ ] `main_android.go` active; `internal/platform/lifecycle_android.go` + `notify_android.go`: lifecycle tracking, background reminder notifications, optional foreground service for long jobs; `internal/shell/hooks_android.go` wires Wails lifecycle events; the `*_desktop.go` files stay parity no-ops.
- [ ] `internal/platform/paths_android.go`, `server_android.go`, `secure_android.go` active and tested on emulator.
- [ ] Compass hook: Android sensor â†’ `QiblaCompass` (if available in Wails v3 host; otherwise document manual fallback only).
- [ ] Haptic feedback hook for Tasbih (optional, if host supports it).

**Mobile UI & parity checks**

- [ ] Mobile shell: drawer, compact top bar, bottom nav (à¦¹à§‹à¦® Â· à¦•à§à¦°à¦†à¦¨ Â· à¦¨à¦¾à¦®à¦¾à¦œ Â· AI Â· à¦†à¦°à¦“), safe areas, IME resizing.
- [ ] Phone-width sweep of every screen + overlays at 360/390/412 px in light + dark; pixel pass (touch targets, wrapping, scrollable modals).
- [ ] Hardware/gesture back closes modals, drawers, reader panes, AI screen, then exits at root.
- [ ] Secrets stored via Android Keystore-backed storage; MCP shows unavailable with no `11437` listener.
- [ ] SAF restore verified end-to-end; sandbox backups folder works.
- [ ] Reminder notifications appear when backgrounded; permission flow handled.
- [ ] Debug APK installed and launched on emulator; logcat clean of secrets/payloads.
- [ ] Release APK (arm64 + fat) â†’ `bin/islamic-guide.apk`; AAB â†’ `bin/islamic-guide.aab`; verified with `aapt2` + `apksigner`; SHA-256 recorded.
- [ ] `docs/ANDROID.md` parity log completed for every row in `CROSS_PLATFORM.md` Â§9.

**Done when:** release APK runs the full app on emulator/device with all modules, back navigation, notifications, backup/restore, and secrets parity verified.

---

## M23 â€” Release engineering & CI

- [ ] `.github/workflows/desktop-packages.yml`: build Windows portable + NSIS and Linux binary/.deb/AppImage on hosted runners; `/health` smoke; upload artifacts + SHA-256.
- [ ] Optional Android workflow (build APK/AAB with SDK/NDK, upload artifacts).
- [ ] Version sync check (`tools/checks/versionsync`, `task check:versions`): `internal/app/version.go`, `build/config.yml`, `build/windows/info.json`, `build/linux/nfpm/nfpm.yaml`, `build/android/app/build.gradle`, `frontend/package.json`.
- [ ] `docs/RELEASE.md` final checklist; `CHANGELOG.md`; `README.md` (product overview, screenshots, build instructions, download table); `LICENSE` (code) + third-party license notices (fonts OFL, content pack licenses).
- [ ] `SECURITY.md`, `CONTRIBUTING.md`, `CODE_OF_CONDUCT.md` (Persona pattern).
- [ ] Tag `v0.1.0`; publish release artifacts + checksums.

**Done when:** CI produces all desktop packages from a tag and the release checklist passes end-to-end.

---

## M24 â€” QA, performance & security hardening

- [ ] Corpus-size benchmarks: cold start, Quran search latency, hadith search latency, DB size per pack, memory ceiling; fix regressions.
- [ ] Data integrity: DB integrity check on open/close, `PRAGMA optimize`, WAL checkpoint behavior, compact action verified.
- [ ] Accessibility pass: contrast AA in both themes, focus rings, keyboard navigation (desktop), touch target audit, screen-reader labels on icon buttons.
- [ ] Edge cases: empty DB, no location set, no AI provider, offline mode, corrupt pack, interrupted download, low disk space, timezone/DST changes, Hijri Â±1.
- [ ] Security review: secrets never in logs/backups/DB, CSP verified, Android bridge/navigation allowlist, restore archive limits, MCP auth, tool input validation.
- [ ] Full parity matrix re-verified; `docs/PROGRESS.md` complete; known-issues list written.

**Done when:** all checks pass on Windows, Linux, and Android builds with no open blocker bugs.

---

## M25 â€” Later wave (after v0.1)

**Widgets on every device** *(architecture already documented â€” [CROSS_PLATFORM.md](CROSS_PLATFORM.md) Â§6.1, [BACKEND.md](BACKEND.md) Â§3.6, [FRONTEND.md](FRONTEND.md) Â§11, [STRUCTURE.md](STRUCTURE.md). Final widget kinds will be chosen by the project owner; candidates only: prayer times + next-prayer countdown, daily ayah/hadith, continue reading, tasbih quick counter, ibadah/qaza summary, Hijri & Bangla date.)*

- [ ] Backend feature `internal/features/widgets/`: migrations (`widget_instances`), `instances.go`, `storage.go` (atomic snapshot writes to `<dataDir>/widgets/`), `snapshots.go`, `builders.go` + `snapshot_<kind>.go` per chosen kind, `ports.go`, `tools_read.go`, `tools_write.go`, tests (slot selection by time, `nextRefreshAt`, stale snapshot handling).
- [ ] `WidgetsService` + `internal/shell/services/widgets_service.go`; regenerate bindings; tools `widgets_list_kinds`, `widgets_list_instances`, `widgets_get_snapshot`, `widgets_add`, `widgets_configure`, `widgets_remove`.
- [ ] Snapshot rebuild hooks on relevant `islamic-guide:changed` events, date/timezone rollover, app start, manual refresh; `widgets:updated` + `widgets:snapshot` events; `app:open-route` handled by `shell/router.svelte.ts`.
- [ ] **Desktop (Windows + Linux, shared):** `internal/shell/widget_windows.go` â€” frameless, transparent, always-on-top windows, bounds persisted in `widget_instances.position_json`, close/remove behavior; `frontend/widget.html` (second Vite entry) + `src/widget-main.ts` + `features/widgets/widget/WidgetRoot.svelte`; one `<Kind>Widget.svelte` per chosen kind at S/M/L footprints; drag region, click-through to app route, live updates.
- [ ] **Android home-screen widgets:** `WidgetDataStore.java`, `WidgetRefreshWorker.java`, `WidgetRefreshScheduler.java`, `<Kind>WidgetProvider.java` per chosen kind; `res/layout/widget_<kind>_<size>.xml` (small/medium/large), `res/xml/widget_info_<kind>.xml`, light/dark colors mirroring tokens; refresh via `AlarmManager`/`WorkManager` at `nextRefreshAt` while the app is closed; `platform.Widgets.RequestRefresh` when the app is alive; tap â†’ `app:open-route`.
- [ ] **Widgets manager:** `frontend/src/features/widgets/` (`screens/WidgetsScreen.svelte`, `components/WidgetPreviewCard.svelte`, `WidgetOptionsForm.svelte`, `WidgetInstanceRow.svelte`), route `widgets.manage` linked from More + Settings; desktop "à¦¡à§‡à¦¸à§à¦•à¦Ÿà¦ªà§‡ à¦¯à§‹à¦— à¦•à¦°à§à¦¨", Android `requestPinAppWidget` + launcher-picker fallback; calm empty state.
- [ ] **Verification:** snapshot/file unit tests; desktop widget QC (S/M/L, light/dark, multi-monitor, restart restores bounds); Android emulator QC (pin, refresh at `nextRefreshAt`, tap-through, behavior with app closed); parity matrix + finder map updated.
- [ ] **Optional native integrations (only if needed later):** Windows 11 Widgets Board provider (packaged identity), KDE Plasma widget / GNOME extension reading snapshots.

**Other later-wave items**

- [ ] **More worship insights:** monthly/yearly namaz & qaza reports, habit trend charts, Ramadan mode (fasting tracker, tarawih, quran khatm plan), "sunnah missed" stats.
- [ ] **More modules:** e.g. Zakat calculator, inheritance calculator, 99 Names of Allah (asmaul husna), Prophet stories / seerah timeline, Islamic Q&A library, kids mode â€” each via the module system.
- [ ] **Offline audio:** Quran recitation + adhan audio packs (download-on-demand, background playback on Android, desktop player).
- [ ] **Cloud sync (optional):** E2E-encrypted multi-device sync reusing Persona's `internal/backupsync` pattern (Supabase/Firebase adapters), with local backup still first.
- [ ] **Dual language:** English UI + translations (locale switch, `en.ts`), more languages after.
- [ ] **More translations/tafsir/hadith packs:** expanded optional catalogue in Settings â†’ Content.
- [ ] **AI enhancements:** optional on-device/offline model support if feasible, voice input, streaming TTS, richer citation previews, evaluation suite expansion.
- [ ] **Sharing & export:** journal export to Markdown, daily card image share, backup export to user-chosen folder on Android via SAF.

---

## Decisions log (append as we go)

| Date | Milestone | Decision |
|---|---|---|
| â€” | M0 | Stack: Go 1.26 + Wails v3 + SQLite (CGO, FTS5) + Svelte 5 / TS / Vite 8 / Tailwind v4 |
| â€” | M0 | Identity: Islamic Guide / à¦‡à¦¸à¦²à¦¾à¦®à¦¿à¦• à¦¸à¦¹à¦¾à¦¯à¦¼à¦¿à¦•à¦¾ / `com.islamicguide.app` |
| â€” | M0 | Bangla-only UI v1; fonts Baloo Da 2 (UI) + Noto Naskh Arabic (Arabic) |
| â€” | M0 | Emerald + gold + cream; light + dark system default; modern minimal + subtle Islamic geometry |
| â€” | M0 | Mobile nav: à¦¹à§‹à¦® Â· à¦•à§à¦°à¦†à¦¨ Â· à¦¨à¦¾à¦®à¦¾à¦œ Â· AI Â· à¦†à¦°à¦“; AI = desktop side drawer / mobile full screen |
| â€” | M0 | App icon: flat 8-point star medallion, emerald field, cream lines, gold crescent-star, no text |
| â€” | M0 | Widgets on every device: desktop (Windows + Linux) = shared frameless always-on-top Wails widget windows with live data; Android = native AppWidgets rendering Go-precomputed snapshot JSONs (`<dataDir>/widgets/`); optional native board/plasma integrations later; widget kinds chosen by owner later |
| â€” | M0 | Modular structure rule: feature-first folders (`internal/features/<name>`, `frontend/src/features/<name>`), strict import matrix, hard **500-line cap** per code file enforced by `tools/checks/filelen` |
