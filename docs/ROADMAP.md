# Islamic Guide — Roadmap & Working Checklist

The master working document for **Islamic Guide** (ইসলামিক সহায়িকা). Every task we need to build, test, package, and ship is listed here.

**How to use this file**

- `- [x]` = done · `- [ ]` = not started. When a milestone is in progress, add `(in progress)` to its heading and tick items as they land.
- Work one milestone at a time, in order, unless a note says it can run in parallel.
- A milestone is finished only when its **Done when** gate is true and the Definition of Done below is met.
- After each milestone: tick the boxes here, add a line to `docs/PROGRESS.md`, and update the parity matrix in `CROSS_PLATFORM.md` §9 if any platform behavior changed.
- This file replaces the planned `PLAN.md`: scope, content sources, and milestones all live here.

**Architecture docs:** [README.md](README.md) · [CROSS_PLATFORM.md](CROSS_PLATFORM.md) · [BACKEND.md](BACKEND.md) · [FRONTEND.md](FRONTEND.md) · [STRUCTURE.md](STRUCTURE.md)

**Reference implementation (read-only):** `../Persona/Persona` — `docs/ANDROID.md`, `docs/ARCHITECTURE.md`, `AGENTS.md`, `main.go`, `build/android/`.

**Fixed values:** module `islamic-guide` · app ID `com.islamicguide.app` · data dir `IslamicGuide` (`ISLAMIC_GUIDE_DATA_DIR`) · dev Vite port `9247` · local server `127.0.0.1:11437` · DB `islamic-guide.db` · version `0.1.0`.

---

## Progress board

| Milestone | Scope | Status |
|---|---|---|
| **M0** | Documentation & architecture | ✅ Done |
| **M1** | Research, content sources & final spec | ✅ Done |
| **M2** | Toolchain & repository skeleton | ✅ Done |
| **M3** | Backend foundation (runtime, store, secrets, registry, tools) | ✅ Done |
| **M4** | Frontend foundation & design system | ✅ Done |
| **M5** | Content pipeline & packs | ✅ Done |
| **M6** | Quran module (reader + search) | ✅ Done |
| **M7** | Prayer times & Qibla module | ✅ Done |
| **M8** | Hadith module | ✅ Done |
| **M9** | Duas & Adhkar module | ✅ Done |
| **M10** | Tasbih module | ✅ Done |
| **M11** | Worship tracker module (namaz, sunnah, qaza, habits) | ✅ Done |
| **M12** | Daily ayah / hadith module | ✅ Done |
| **M13** | Journal module | ✅ Done |
| **M14** | Calendar (Hijri) module | ✅ Done |
| **M15** | Home dashboard & global search | ✅ Done |
| **M16** | AI assistant (grounded chat, tools, approvals, audit) | ✅ Done |
| **M17** | MCP & local server | ✅ Done |
| **M18** | Backup & restore | ✅ Done |
| **M19** | Settings & content management | ✅ Done |
| **M20** | Windows build & packaging | ✅ Done |
| **M21** | Linux build & packaging | 🚧 Host assets + CI workflow ready; Linux package build runs in CI only (no Linux host here) |
| **M22** | Android host, mobile parity & APK/AAB | 🟡 Host + debug APK verified on emulator; fat release APK + AAB built locally (debug-keystore fallback); real-key signing, on-device checks and phone-width sweep pending |
| **M23** | Release engineering & CI | 🟡 Release docs, notices and CI workflows ready; tag/publish pending |
| **M24** | QA, performance & security hardening | 🚧 Benchmarks, data integrity, accessibility fixes, security review and parity re-verification done (`docs/QA_REVIEW.md`); edge-case gaps (low disk, interrupted download, DST, IME) and CI/device verification pending |
| **M25** | Later wave — widgets on every device, sync, audio, dual language, more | ⬜ Not started |

**Dependency order:** M0 → M1 → M2 → M3 + M4 → M5 → M6 → M7 → M8 → M9 → M10 → M11 → M12 → M13 → M14 → M15 → M16 → M17 → M18 → M19 → M20 → M21 → M22 → M23 → M24 → M25. M20/M21 can run alongside M16–M19 as smoke builds.

---

## Definition of Done (every milestone)

- [ ] Feature implemented in the **shared** layer first; code lives in the right feature/shared folder and follows the import matrix + standard anatomy in [STRUCTURE.md](STRUCTURE.md).
- [ ] **File-size rule (`task check:filelen`) passes** — no code file over 500 lines, no split-avoidance tricks (STRUCTURE.md §1 R1).
- [ ] `go test -count=1 ./internal/... ./tools/...` passes.
- [ ] `go test -tags sqlite_fts5 -count=1 ./internal/...` passes.
- [ ] `go vet ./...` is clean.
- [ ] `cd frontend && npm run check && npm run build` passes.
- [ ] Bindings regenerated if any Go service method or model changed (`wails3 generate bindings -clean=true -ts -i`).
- [ ] UI verified in light + dark at phone width (390×844) and desktop width (1360×860).
- [ ] No hardcoded Bangla strings outside `frontend/src/lib/i18n/bn/`; no raw hex colors outside `frontend/src/styles/tokens.css`.
- [ ] Parity matrix updated if OS-specific behavior was touched.
- [ ] ROADMAP boxes ticked; `docs/PROGRESS.md` entry added.
- [ ] No secrets, keystores, or build artifacts committed.

---

## M0 — Documentation & architecture (DONE)

- [x] Study Persona's cross-platform architecture (shared Go + Svelte, Wails v3, Android c-shared host).
- [x] Confirm product identity: Islamic Guide / ইসলামিক সহায়িকা / `com.islamicguide.app`.
- [x] Confirm v0.1 module set, Bangla-only UI, Baloo Da 2 UI font, Noto Naskh Arabic font.
- [x] Confirm design direction: emerald + gold + cream, light + dark (system default), modern minimal + subtle Islamic geometry.
- [x] Confirm Home screen content, mobile bottom nav (Home · Quran · Prayer · AI · More), AI layout (desktop drawer / mobile full screen), app icon direction.
- [x] Write `docs/README.md` (index + decisions at a glance).
- [x] Write `docs/CROSS_PLATFORM.md` (shells, parity contract, build, security, roadmap).
- [x] Write `docs/BACKEND.md` (modules, data, content packs, AI grounding, MCP, scheduler, backup, events).
- [x] Write `docs/FRONTEND.md` (shell, screens, components, reader, typography, i18n, design tokens, AI UX).
- [x] Write `docs/STRUCTURE.md` (repo tree, platform file list, runtime data layout, code placement rules).
- [x] Write `docs/ROADMAP.md` (this master checklist).

---

## M1 — Research, content sources & final spec

**Content sources & licensing** (record every choice in `docs/CONTENT.md` with source URL, license text/permission, version, file sizes, row counts)

- [ ] Quran Arabic text: choose source (e.g. Tanzil Uthmani text under its terms, or another redistributable mushaf text) and record terms.
- [ ] Quran Bangla translation: shortlist candidates with clear redistribution permission; pick bundled default + optional extras.
- [ ] Bangla tafsir: identify a source with permission (e.g. Islamic Foundation Bangladesh publications — request written permission if needed); mark bundled/optional/omitted.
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
- [ ] `docs/DESIGN.md`: finalize tokens from `FRONTEND.md` §8 (colors, type, spacing, icon set, component states).
- [ ] `docs/ANDROID.md`: initialize parity log (starts empty; filled in M22).
- [ ] `docs/PROGRESS.md`: initialize milestone log.
- [ ] `docs/RELEASE.md`: release checklist draft.
- [ ] `AGENTS.md`: golden rules, platform behavior map, check commands (from Persona's `AGENTS.md`).
- [ ] AI system prompt draft in Bangla + 15+ grounding test cases (citation required, unknown answer, fiqh refusal, fabricated reference rejection).
- [ ] Final app icon design spec (8-point star medallion, emerald/cream/gold) as SVG + exported PNG sizes.
- [ ] Optional: research Persona's Android host details that will be reused in M22.

**Done when:** every content source has a recorded license status; bundle/optional pack list is fixed; module tables and tool names are documented; design tokens and icon spec are final.

---

## M2 — Toolchain & repository skeleton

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
- [ ] Empty folder skeleton created exactly as `STRUCTURE.md` §2–§4: `internal/{platform,kernel,content,ai,mcp,server,shell,features,app}`, `frontend/src/{styles,assets,lib,shell,features}`, `build/{windows,linux,android}`, `packs/`, `tools/`.
- [ ] `tools/checks/filelen/` — `main.go`, `scan.go`, `rules.go`, `allowlist.txt`, `scan_test.go`: enforces the **500-line rule** (R1) from day one.
- [ ] `tools/checks/versionsync/` — `main.go`, `targets.go`, `targets_test.go` (version check skeleton).
- [ ] Root `Taskfile.yml` (dev, build, run, package, test, check:filelen, check:versions, check:frontend, includes for windows/linux/android) + `build/Taskfile.yml`.
- [ ] `internal/app/version.go` — `Version`, `AppName`, `AppID` constants.
- [ ] `main.go` — ~40 lines: embed `frontend/dist`, call `shell.Run(assets)`.
- [ ] `main_android.go` — `//go:build android` entrypoint registration.
- [ ] `internal/shell/app.go` — Wails v3 app creation, placeholder window (title ইসলামিক সহায়িকা, 1360×860, min 960×640, background cream), `Run()`.
- [ ] `internal/shell/register.go` — service registration list; `internal/shell/services/app_service.go` — `AppService.GetStatus` stub.
- [ ] `frontend/` scaffold: `package.json`, `vite.config.ts`, `tsconfig.json`, `svelte.config.js`, `index.html` (CSP, `viewport-fit=cover`), `src/main.ts`, `src/App.svelte` placeholder, `src/app.css` importing `styles/*.css`.
- [ ] Wails bindings generation works (`frontend/bindings/` produced).
- [ ] `wails3 dev -config ./build/config.yml` opens the desktop window on Windows.
- [ ] `npm run check` and `npm run build` pass; `task check:filelen` passes.
- [ ] `AGENTS.md` committed (rules R1–R7, check commands, parity rules from Persona's agent guide).
- [ ] `.github/workflows/checks.yml` skeleton running tests + filelen + frontend checks.

**Done when:** dev window opens showing live backend status from `AppService.GetStatus`; `task check:filelen` and frontend build/checks pass; skeleton matches `STRUCTURE.md`; committed.

---

## M3 — Backend foundation

All packages below follow the layer/import matrix in [STRUCTURE.md](STRUCTURE.md) §1 R3–R4; every file stays inside its role budget (R1).

**Platform boundary (`internal/platform/`)** — the only OS-specific Go package

- [ ] `platform.go`: capability interfaces (`Paths`, `SecureStore`, `Notifier`, `Lifecycle`, `Compass`, `Haptics`) + `LocalServerSupported()`.
- [ ] `paths_desktop.go` (`!android`): `%APPDATA%\IslamicGuide`, XDG data dir, macOS fallback; `paths_android.go` (`android`): `filesDir/IslamicGuide` via Wails mobile storage path.
- [ ] `secure_desktop.go` (`!android`): `go-keyring`; `secure_android.go` (`android`): `application.Mobile.Secure*`.
- [ ] `server_desktop.go` (`!android`, true) / `server_android.go` (`android`, false).
- [ ] `notify_desktop.go` / `notify_android.go`, `lifecycle_desktop.go` / `lifecycle_android.go`, `sensor_desktop.go` / `sensor_android.go`, `haptics_desktop.go` / `haptics_android.go` — compilable stubs first, full behavior in M22.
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
- [ ] `internal/kernel/textnorm/` (`arabic.go`, `bangla.go`, `translit.go`): Arabic harakat/tatweel stripper for search keys, Bangla Unicode normalization, Arabic↔Bangla transliteration helper; unit tests with real examples.

**Scheduler, notify, server**

- [ ] `internal/kernel/scheduler/` (`scheduler.go`, `job.go`, `clock.go`): ticker job runner, job registration, last-run/error tracking, panic-safe; tests with fake clock.
- [ ] `internal/kernel/notify/notify.go`: reminder hook type + dispatch to `platform.Notifier`.
- [ ] `internal/server/` (`server.go`, `routes.go`, `mcp_handler.go` skeleton): `Options{Port, Disabled}`, `Start/Stop/Running/BaseURL`, `GET /health` → `{status, version, name}`, 127.0.0.1 binding only, port-conflict error surfaced; tests (health, disabled mode, port conflict).

**Composition root (`internal/app/`)**

- [ ] `runtime.go`: `Runtime` struct, `Start(Config)`, `Close()` (store → secrets → content → module registry → engines → scheduler → server).
- [ ] `wire_core.go`, `wire_features.go` (one line per feature), `wire_ai.go` (skeleton), `ports.go` (port adapters).
- [ ] `internal/shell/register.go` + `services/app_service.go` return runtime status: data dir, DB schema version, features list, local server state.
- [ ] Tests: start/close with temp data dir, double-close safe.

**Done when:** `wails3 dev` shows runtime status (data dir, DB schema version, features list, local server state); `go test` passes for plain + `sqlite_fts5` tags; filelen check passes.

---

## M4 — Frontend foundation & design system

All files follow the frontend layer/import matrix in [STRUCTURE.md](STRUCTURE.md) §1 R5 and the 500-line rule (R1).

**Design tokens, styles & fonts**

- [x] `frontend/src/styles/tokens.css`: `:root` + `.dark` tokens from `FRONTEND.md` §8.1 (bg, surface, surface-muted, border, text, text-muted, primary*, accent*, success, warning, danger, info, overlay), radius, spacing, shadows, transitions.
- [x] `frontend/src/styles/base.css` (reset, focus-visible, scrollbars, selection), `styles/typography.css` (type scale, Arabic base), `styles/motion.css` (transitions + `prefers-reduced-motion`); `app.css` imports Tailwind v4 + these files only.
- [x] `color-scheme` + `html.dark` handling; base typography (Baloo Da 2 for UI, Noto Naskh Arabic class for Arabic).
- [x] Download and bundle **Baloo Da 2** woff2 (weights 400–800, Bangla + Latin subsets) in `frontend/src/assets/fonts/` + `OFL.txt`.
- [x] Download and bundle **Noto Naskh Arabic** woff2 (weights 400–700) + `OFL.txt`.
- [x] `@font-face` declarations in `typography.css`, preload critical weights, `font-display: swap`, verify zero network font requests.
- [x] Custom SVG icon set in `frontend/src/assets/icons/`: qibla compass, tasbih beads, mosque dome, crescent, mushaf, 8-point star medallion.
- [x] App icon master `build/appicon.png` (emerald field, cream star, gold crescent-star) + size exports (256/512/1024).

**i18n, routing types, theme, platform glue**

- [x] `lib/routing/types.ts`: `RouteDef`, `NavEntry`, `RouteParams`; `lib/routing/params.ts` helpers.
- [x] `lib/i18n/bn/` namespaces (one file each, ≤ 350 lines): `common.ts`, `nav.ts`, `errors.ts` + placeholder namespace per feature; `bn/index.ts` merges them.
- [x] `lib/i18n/format.ts`: Bangla numerals, Bangla/Hijri/Gregorian date formatting, relative time, time formatting, input digit normalization; tests.
- [x] `lib/i18n/index.ts`: `t(key, params)` + locale state (bn only for now, structure ready for en).
- [x] `lib/stores/theme.svelte.ts`: `system | light | dark`, OS change listener, persist via settings, `.dark` toggle.
- [x] `lib/platform/viewport.svelte.ts`: `isMobileViewport()` (max-width 899px); `lib/platform/back.svelte.ts`: handler stack + `islamic-guide:back` listener; `share.ts`, `haptics.ts` (fallbacks).
- [x] Feature-owned state rule: reader prefs live in `features/quran/state/` (M6), AI chat state in `features/ai/state/` (M16) — nothing feature-specific goes into `lib/stores/`.

**API layer & shared stores**

- [x] `lib/api/client.ts`: wrapper around generated bindings with unified error handling (Bangla messages); `lib/api/errors.ts`.
- [x] `lib/api/events.ts`: typed `on('islamic-guide:changed' | 'ai:*' | 'reminder:fired' | 'backup:progress' | 'content:progress' | 'widgets:*' | 'server:status')`.
- [x] `lib/api/app.ts`: status, settings get/set.
- [x] `lib/stores/app.svelte.ts`: active route + params, back stack, profile, status.
- [x] `lib/stores/notifications.svelte.ts`: reminder feed + unread count.
- [x] `lib/stores/palette.svelte.ts`: command palette / search open state.
- [x] `lib/stores/toast.svelte.ts`: toast queue (Bangla, calm styling).

**Shell & navigation (`frontend/src/shell/`)**

- [x] `Sidebar.svelte` (brand mark + ইসলামিক সহায়িকা, grouped nav, footer), `TopBar.svelte` (search trigger, date slot, AI toggle slot, notifications), `MobileDrawer.svelte`, `BottomNav.svelte` (হোম · কুরআন · নামাজ · AI · আরও, safe-area padding).
- [x] `router.svelte.ts` (`navigate(name, params)`, `goBack()`, active route), `routes.ts` (builds from `features/registry.ts`), `navigation.ts` (sidebar groups + bottom-nav slots from route metadata), `AIDrawerHost.svelte` (stub until M16).
- [x] `frontend/src/features/registry.ts` + placeholder feature folders for every feature (each with `index.ts` exporting routes; placeholder screens allowed).
- [x] `App.svelte` thin root: desktop shell ≥ 900px / mobile shell < 900px, overlay hosts (toast/modal/drawer), screen outlet.
- [x] More hub placeholder route listing features not in the bottom nav.

**Shared UI primitives (`frontend/src/lib/ui/`)** — one component per file, ≤ 250 lines

- [x] `forms/`: Button (primary/secondary/ghost/danger, sizes, loading), IconButton, Input, Select, Textarea, Checkbox, Switch, SearchInput, Stepper.
- [x] `overlay/`: Modal, Drawer, ConfirmDialog (focus trap, Escape, mobile full-width), Toast, ToastHost, ModalHost.
- [x] `layout/`: PageHeader, SectionTitle, Tabs, Card, EmptyState, Skeleton, BottomSheet.
- [x] `data/`: Badge, Chip, Table, ProgressBar, ProgressRing, Heatmap.
- [x] `text/`: ArabicText, BanglaNumber, CitationChip, AppIconMark (geometric star SVG), GeometricDivider.
- [x] Component verification pass in light + dark, mobile + desktop.

**Done when:** app shell navigates between placeholder feature routes on desktop and mobile layouts; all tokens/fonts render correctly offline; `npm run check && npm run build` pass; visual check at 390px and 1360px in both themes; `task check:filelen` passes.

---

## M5 — Content pipeline & packs

**Importer engine (`internal/content/` + `internal/kernel/packs/`)**

- [x] Finalize pack manifest schema in `internal/kernel/packs/manifest.go` (per `BACKEND.md` §5.1) + validation; pack kinds in `kinds.go`.
- [x] Pack archive format (`internal/content/archive.go`): zip with `manifest.json` + data files (JSONL/CSV) + optional license file; safety limits.
- [x] Importer (`internal/content/importer.go`): table allowlist per pack kind, checksum verification, `minAppVersion` gate, batched transactions, idempotent re-import, upgrade path; orchestration only — each feature supplies its own `import_<kind>.go`.
- [x] Pack removal: delete pack rows, run incremental `VACUUM`, protect built-in packs.
- [x] FTS index rebuild once per pack import; external-content FTS tables with triggers.
- [x] Bundled packs (`internal/content/bundle.go`): `go:embed bundled/*.zip`, first-run import on startup with progress, fast path when already installed.
- [x] Optional downloads (`internal/content/download.go`): HTTPS-only fetch, size cap, checksum verify, staging in `<dataDir>/content`, resume/retry, `content:progress` events.
- [x] `content_packs` rows updated with size/row counts/checksum/installed_at; `stats.go` storage stats.
- [x] `ContentService` + `internal/shell/services/content_service.go`: list installed, list available, install, remove, storage stats, compact DB, update check.
- [x] Pack builder `tools/packs/` (`main.go`, `manifest.go`, `build.go`, `verify.go`): converts raw sources per `packs/<pack-id>/pack.json` recipe into checksummed archives in `internal/content/bundled/` (or optional bundle output).
- [x] Tests: import idempotency, checksum failure, version gate, remove + vacuum, FTS search after import, normalization cases, archive safety limits.

**First packs (recipes in `packs/<pack-id>/`; catalogue in `docs/CONTENT.md`)**

- [x] `quran-text` (Arabic, Uthmani) pack recipe + built archive imported.
- [x] `quran-translation-bn-default` (default Bangla) pack built and imported.
- [x] `duas-core` pack built and imported.
- [x] `hadith-core-*` pack(s) built (at least the first collection set chosen in M1).
- [x] Hijri calendar data seeded (small constant data in `features/calendar/hijri/` or pack — decided in M1).
- [x] Cities dataset seeded via pack/importer (Bangladesh + world cities).
- [x] Optional packs list wired in content registry (even if content is added later).

**Done when:** fresh data dir auto-imports bundled packs on first start; Settings → Content (via `ContentService`) reports accurate sizes/counts; removing an optional pack frees space; corpus-size latency test passes.

---

## M6 — Quran module (reader + search)

**Backend (`internal/features/quran`)**

- [x] Migrations: `surahs`, `ayahs`, `quran_translations`, `quran_tafsir`, `quran_bookmarks`, `quran_last_read` (+ FTS5 tables).
- [x] Pack importers: `quran_text`, `quran_translation`, `quran_tafsir`.
- [x] Service: `ListSurahs`, `GetSurah(number, translationId)`, `GetAyah(surah, ayah, translationId)`, `Search(query, translationId, limit, offset)`, `ListTranslations`, `AddBookmark`, `DeleteBookmark`, `ListBookmarks`, `GetLastRead`, `SetLastRead`.
- [x] Search: FTS5 ranked, Arabic + Bangla translation search, snippet with reference, pagination; normalized query.
- [x] Tools: `quran_search`, `quran_get_ayah`, `quran_get_surah`, `quran_list_translations`, `quran_list_bookmarks`, `quran_get_last_read`, `quran_add_bookmark`, `quran_set_last_read`, `quran_delete_bookmark`.
- [x] Tests: import, surah/ayah fetch, search ranking + fallback, bookmarks, last read, tool schemas/handlers.
- [x] `internal/shell/services/quran_service.go` + `islamic-guide:changed` events.

**Frontend (`frontend/src/features/quran`)**

- [x] Quran home: last-read card (continue), tabs/list for Surah / Bookmarks / Search.
- [x] `SurahListItem`: number medallion, Arabic name, Bangla name/meaning, ayah count, Makki/Madani badge.
- [x] Reader: continuous surah scroll, `AyahRow` (Arabic + Bangla translation + reference + actions), verse-number 8-point star medallion.
- [x] Reader controls: translation picker (installed translations), translation show/hide, Arabic size slider, translation size slider, jump-to-ayah, previous/next surah.
- [x] Verse actions: bookmark toggle, copy (Arabic + translation + reference), share (Wails/platform share or copy fallback).
- [x] Search screen: input, results with reference + snippet, tap opens reader at ayah, empty/loading states.
- [x] Bookmarks list with remove + open.
- [x] Auto-save last read as user scrolls/opens; "continue reading" updates Home.
- [x] Mobile single-pane navigation with back handling; desktop two-pane (list + reader).
- [x] Light/dark + 390px/1360px verification.

**Done when:** user can browse all surahs, read Arabic + Bangla translation, search, bookmark, and resume last read; all tests pass.

---

## M7 — Prayer times & Qibla module

**Backend (`internal/features/prayer`)**

- [x] Prayer-time engine (pure Go): solar position (NOAA algorithm), imsak, fajr, sunrise, dhuhr, asr, maghrib, isha, midnight, last third; methods: Islamic Foundation Bangladesh, Muslim World League, Umm al-Qura, Karachi, ISNA, Egyptian, Custom (fajr/isha angles, maghrib delay, imsak offset); Asr: Hanafi / Shafi; high-latitude rules (Middle of Night, Seventh of Night, Angle-Based, None); timezone/DST handling.
- [x] Qibla: great-circle bearing to Kaaba + distance; tests against known city bearings.
- [x] Migrations: `prayer_settings`, `prayer_locations` (saved cities with lat/lon/timezone), seeded cities.
- [x] Service: `GetTimes(date, location, settings)`, `GetMonth`, `GetNextPrayer(now)`, `GetQibla(location)`, `ListCities(query)`, `SetLocation`, `SetMethod`, `GetSettings`.
- [x] Scheduler jobs: next-prayer computation + per-minute adhan reminder scan → `reminder:fired` with prayer name; per-prayer enable/offset settings.
- [x] Tools: `prayer_times_for_date`, `prayer_qibla`, `prayer_get_settings`, `prayer_set_location`, `prayer_set_method`.
- [x] Tests: reference tables for Dhaka + world cities (±1–2 min tolerance), high-latitude cases, Asr madhab difference, qibla bearings, reminder firing.
- [x] `internal/shell/services/prayer_service.go` + events.

**Frontend (`frontend/src/features/prayer`)**

- [x] Prayer home: next prayer card with live countdown, today's five times + sunrise, active prayer highlight.
- [x] Monthly table view (date, five times) for chosen month.
- [x] Settings panel: location (search cities, manual lat/lon, timezone), method, Asr madhab, high-latitude rule, per-prayer reminder toggles + offsets.
- [x] Qibla tab: `QiblaCompass` dial with bearing + distance, instructions; device compass hook interface (Android implementation in M22) with manual fallback.
- [x] Notification permission prompt hook (mobile) + in-app reminder toast.
- [x] `PrayerTimesCard` reusable component wired for Home.
- [x] Light/dark + mobile/desktop verification.

**Done when:** times match reference data for Dhaka and test cities; countdown and reminders fire; qibla bearing renders; settings persist.

---

## M8 — Hadith module

**Backend (`internal/features/hadith`)**

- [x] Migrations: `hadith_collections`, `hadith_books`, `hadiths`, `hadith_translations`, `hadith_bookmarks` (+ FTS5).
- [x] Pack importer: `hadith_collection`.
- [x] Service: `ListCollections`, `ListBooks(collectionId)`, `ListHadiths(bookId, page)`, `GetHadith(id, translationLang)`, `Search(query, collectionId, limit, offset)`, bookmark add/delete/list.
- [x] Tools: `hadith_search`, `hadith_get`, `hadith_list_collections`, `hadith_list_bookmarks`, `hadith_add_bookmark`, `hadith_delete_bookmark`.
- [x] Tests: import, search, pagination, bookmarks, tools.
- [x] `internal/shell/services/hadith_service.go` + events.

**Frontend (`frontend/src/features/hadith`)**

- [x] Collections list with installed state + download/install prompt for optional packs.
- [x] Collection → books/chapters list.
- [x] Reader: hadith cards (`HadithCard`) with Arabic, Bangla translation, grade/reference, bookmark; prev/next hadith navigation.
- [x] Search with collection filter, results with snippet → open hadith.
- [x] Bookmarks list.
- [x] Mobile single-pane + back handling; desktop list + reader.
- [x] Light/dark + viewport verification.

**Done when:** at least the M1-chosen collections are readable with Bangla translation, searchable, and bookmarkable.

---

## M9 — Duas & Adhkar module

**Backend (`internal/features/duas`)**

- [x] Migrations: `dua_categories`, `duas`, `dua_translations` (Bangla meaning + transliteration), `dua_bookmarks`, `adhkar_daily_progress` (+ FTS5 on Bangla meaning).
- [x] Pack importer: `duas`.
- [x] Service: `ListCategories`, `ListDuas(categoryId)`, `GetDua(id)`, `Search(query)`, bookmarks, `GetDailyAdhkar(date)`, `ToggleAdhkarItem(date, duaId)`, `GetAdhkarProgress(date)`.
- [x] Tools: `duas_search`, `duas_list_categories`, `duas_get`, `duas_get_daily_adhkar`, `duas_add_bookmark`, `duas_toggle_adhkar_item`, `duas_delete_bookmark`.
- [x] Tests: import, search, daily progress reset per date, tools.
- [x] `internal/shell/services/duas_service.go` + events.

**Frontend (`frontend/src/features/duas`)**

- [x] Categories screen (Morning/Evening adhkar, after prayer, sleep, travel, etc.).
- [x] Dua list + `DuaCard` (Arabic, transliteration, Bangla meaning, reference, bookmark).
- [x] Daily adhkar view with checkable items, repeat counts (e.g. ৩ বার) and progress (`৩/৭`), completion state.
- [x] Search across duas.
- [x] Bookmarks list.
- [x] Mobile/desktop + light/dark verification.

**Done when:** user can browse, search, bookmark duas and complete daily adhkar with persisted progress.

---

## M10 — Tasbih module

**Backend (`internal/features/tasbih`)**

- [x] Migrations: `tasbih_presets` (seeded: সুবহানাল্লাহ, আলহামদুলিল্লাহ, আল্লাহু আকবার, লা ইলাহা ইল্লাল্লাহ, আস্তাগফিরুল্লাহ, দরুদ, custom), `tasbih_sessions` (preset, count, target, started_at, ended_at).
- [x] Service: `ListPresets`, `CreatePreset`, `DeletePreset`, `StartSession`, `Count(sessionId)`, `ResetSession`, `EndSession`, `History(limit)`, `Summary`.
- [x] Persist count on each tap; resume active session after app restart.
- [x] Tools: `tasbih_list_presets`, `tasbih_get_session`, `tasbih_summary`, `tasbih_create_preset`, `tasbih_count`, `tasbih_reset`, `tasbih_delete_preset`.
- [x] Tests: counting, reset, resume, history, tools.
- [x] `internal/shell/services/tasbih_service.go` + events.

**Frontend (`frontend/src/features/tasbih`)**

- [x] `TasbihCounter`: large circular tap target, count in Bangla digits, target ring (৩৩ / ১০০ / custom), haptic hook on mobile (if available), reset with confirm.
- [x] Preset picker (horizontal chips) + custom dhikr creation.
- [x] Session summary on completion (count, dhikr, time) + history list.
- [x] Light/dark + mobile/desktop verification.

**Done when:** tapping increments and persists reliably across restarts; presets and history work.

---

## M11 — Worship tracker module (namaz, sunnah, qaza, habits)

**Backend (`internal/features/worship`)**

- [x] Migrations: `worship_items` (seeded defaults: 5 farz, sunnah muakkadah/rawatib, witr, tilawat, zikr, fasting), `worship_day_status`, `qaza_entries` (prayer, kind [farz/sunnah/witr], count, note, updated_at), `qaza_makeups` (date, prayer, kind, count), `habits`, `habit_logs` (unique habit_id+date).
- [x] Service: `GetDay(date)` (checklist with status), `MarkItem(date, itemId, status)`, `GetQazaSummary()` (remaining per prayer/kind), `AddQaza`, `UpdateQaza`, `DeleteQaza`, `MarkQazaMadeUp(prayer, kind, count)`, `ListHabits`, `AddHabit`, `UpdateHabit`, `ArchiveHabit`, `LogHabit(habitId, date, value)`, `HabitHistory(habitId, from, to)`, `Summary(date)`.
- [x] Streak & completion computations in Go/SQL (no stale stored values); monthly heatmap data.
- [x] Tools: `worship_get_day`, `worship_summary`, `worship_qaza_summary`, `worship_list_habits`, `worship_habit_history`, `worship_mark_prayer`, `worship_set_qaza`, `worship_add_habit`, `worship_log_habit`, `worship_delete_habit`, `worship_delete_qaza`.
- [x] Tests: day marking, qaza add/make-up math, streak calc, habit logs, tools.
- [x] `internal/shell/services/worship_service.go` + events.

**Frontend (`frontend/src/features/worship`)**

- [x] Tabs: আজ (Today) · কাযা (Qaza) · অভ্যাস (Habits).
- [x] `WorshipChecklist`: farz/sunnah/witr rows with status toggle, progress summary, date switcher for past days.
- [x] Qaza ledger: summary cards per prayer (remaining counts), add/edit/delete qaza, "made up" action reducing count, history.
- [x] Habits: habit cards with progress, add/edit/archive habit, `HabitHeatmap` monthly grid, streak stats.
- [x] Home ibadah summary wiring (`Summary`): namaz done count, qaza remaining, habit rings.
- [x] Light/dark + mobile/desktop verification.

**Done when:** daily namaz/sunnah tracking, qaza accounting, and habits work end-to-end with correct streaks/totals and Home summary.

---

## M12 — Daily ayah / hadith module

**Backend (`internal/features/daily`)**

- [x] Migrations: `daily_items` (date, kind [ayah/hadith], ref module + id), `daily_reads` (date, kind, read_at, saved).
- [x] Deterministic selection: date-seeded from curated pool (no repeats until pool cycles); fallback if pool small.
- [x] Service: `GetToday()`, `GetByDate(date)`, `MarkRead(date, kind)`, `ToggleSaved`, `History(from, to)`.
- [x] Scheduler job: daily reminder (configurable time) → `reminder:fired` with daily card summary.
- [x] Tools: `daily_get_today`, `daily_get_history`, `daily_mark_read`.
- [x] Tests: deterministic pick, cycle coverage, read state, tools.
- [x] `internal/shell/services/daily_service.go` + events.

**Frontend (`frontend/src/features/daily` + Home card)**

- [x] `DailyCard` on Home: today's ayah + daily hadith, Arabic + Bangla translation + reference, tap opens source reader.
- [x] Daily screen: today's card expanded, archive by date, save/share.
- [x] Reminder settings entry.
- [x] Light/dark + viewport verification.

**Done when:** Home shows today's ayah/hadith deterministically, opens the source, and the archive/reminder work.

---

## M13 — Journal module

**Backend (`internal/features/journal`)**

- [x] Migrations: `journal_entries`, `journal_tags`, `journal_entry_tags` (+ FTS5 on title/body).
- [x] Service: `List(filter, page)`, `Get(id)`, `Create`, `Update`, `Delete`, `Search(query)`, tags management.
- [x] Tools: `journal_list`, `journal_get`, `journal_search`, `journal_create`, `journal_update`, `journal_delete`.
- [x] Tests: CRUD, FTS search, tags, tools.
- [x] `internal/shell/services/journal_service.go` + events.

**Frontend (`frontend/src/features/journal`)**

- [x] Entries list (date, title, excerpt, tags) + search + tag filter.
- [x] Editor: title, Markdown body with preview, tags, autosave, delete confirm.
- [x] Mobile single-pane list/editor with back handling; desktop two-pane.
- [x] Light/dark + viewport verification.

**Done when:** entries can be written, searched, tagged, edited, and deleted with autosave.

---

## M14 — Calendar (Hijri) module

**Backend (`internal/features/calendar`)**

- [x] Hijri↔Gregorian conversion (per chosen method; adjustable ±1 day setting), Hijri month names in Bangla, Islamic observance table (Ramadan, Eid, Ashura, etc.).
- [x] Migrations: `calendar_events` (title, description, start/end, all_day, hijri or gregorian basis, reminder_minutes, color/tag), `calendar_observances`.
- [x] Service: `HijriToday()`, `ConvertDate`, `MonthView(hijriYear, hijriMonth)` or Gregorian month with Hijri overlay, `ListObservances`, event CRUD, `Upcoming(limit)`.
- [x] Scheduler job: event reminders → `reminder:fired`.
- [x] Tools: `calendar_hijri_today`, `calendar_convert_date`, `calendar_list_events`, `calendar_list_observances`, `calendar_create_event`, `calendar_update_event`, `calendar_delete_event`.
- [x] Tests: conversion round-trips, month lengths, observance dates, reminders, tools.
- [x] `internal/shell/services/calendar_service.go` + events.

**Frontend (`frontend/src/features/calendar`)**

- [x] Month view: Hijri month grid with Hijri day, Gregorian date, Bangla date; today highlight; observance markers.
- [x] Day detail sheet: observances + events, add/edit event.
- [x] Upcoming events list; reminder settings.
- [x] Hijri + Bangla date widget for Home header.
- [x] Light/dark + viewport verification.

**Done when:** month navigation, Hijri/Gregorian/Bangla dates, observances, and user events with reminders work.

---

## M15 — Home dashboard & global search

**Backend**

- [x] `internal/features/home` (`HomeService`): aggregates other features only through `internal/kernel/ports` — next prayer + today's times, daily ayah/hadith, last Quran read, worship summary (namaz/qaza/habits), Hijri + Bangla date, greeting data.
- [x] `internal/features/search` (`SearchService`): parallel search across Quran, hadith, duas, journal, bookmarks (via ports) with grouped results and limits.
- [x] `internal/shell/services/home_service.go`, `internal/shell/services/search_service.go`; tests.

**Frontend (`frontend/src/features/home`, `frontend/src/features/search`)**

- [x] Home layout per `FRONTEND.md` §2.5: header (greeting + Hijri/Bangla date), `PrayerTimesCard` with countdown, Ask AI box, `DailyCard`, continue reading card, ibadah summary card, quick actions (Tasbih, Duas, Qibla, Hadith).
- [x] Desktop two-column grid; mobile single column with comfortable rhythm.
- [x] Skeleton loading; empty states when location/daily data not ready (e.g. "নামাজের সময় সেট করুন" CTA).
- [x] Global search / command palette: input, grouped results, keyboard navigation, opens target screen/record.
- [x] Light/dark + 320/390/1360px verification.

**Done when:** Home is fully functional from real data and global search jumps to any record.

---

## M16 — AI assistant

**Backend (`internal/ai`)**

- [x] `internal/ai/providers/` (`client.go`, `stream.go`, `models.go`, `errors.go`): OpenAI-compatible client (`GET /models`, `POST /chat/completions` streaming + non-streaming, tools, tool_choice auto), timeouts, cancellation, error normalization (Bangla-friendly codes).
- [x] Provider management: CRUD with `key_ref` in `internal/kernel/secrets`, test connection, model fetch → `ai_models`, KeyRoute preset (`127.0.0.1:11435/v1`, `auto`).
- [x] `internal/ai/chat/` (`engine.go`, `loop.go`, `approvals.go`, `sessions.go`, `citations.go`): sessions + messages persistence, streaming (`ai:delta`), tool loop (max 8 steps), read tools auto-run, write tools approval-gated (auto-approve off by default), delete tools always approval, pending approval map + cancel on stop/close, `ai:tool`, `ai:approval-request`, `ai:approval-resolved`, `ai:done`.
- [x] System prompt (Bangla) in `internal/ai/prompts/` (`system_bn.md`, `prompts.go`, `context.go`) implementing `BACKEND.md` §6.3 grounding rules + screen context note + date/time/timezone.
- [x] Citation capture: tool results with Quran/hadith/dua references stored as `citations_json` and emitted in final message.
- [x] Audit + undo (`internal/ai/guard/audit.go`, `undo.go`): snapshots, statuses, undo handlers per tool kind, `audit_log` queries, undo API.
- [x] `internal/ai/service.go` facade + all feature tools registered and wrapped (approval + audit + schema validation via `internal/kernel/tools`).
- [x] Tests: provider client with mock server (stream + tool calls), tool loop max steps, approval/reject flow, delete always asks, audit/undo round-trips, prompt grounding test cases from M1.
- [x] `internal/shell/services/ai_service.go` + events.

**Frontend (`frontend/src/features/ai` — screens/, components/, state/)**

- [x] Desktop AI side drawer (resizable, persists open state) + top bar toggle; mobile full-screen AI screen + bottom-nav tab.
- [x] Sessions list, new chat, rename/delete, message history, streaming text, Stop button, copy, retry on error.
- [x] `AIToolCallCard` (running/done/failed, Bangla tool labels), `ApprovalCard` (summary + অনুমোদন/প্রত্যাখ্যান), `CitationChip` → opens reader at reference, `ArabicText` blocks from structured tool data.
- [x] Disclaimer under composer + empty state: "AI-এর উত্তর ভুল হতে পারে। দ্বীনি মাসআলায় নির্ভরযোগ্য আলেমের পরামর্শ নিন।"
- [x] No-provider setup card → Settings → AI; 3 example Bangla prompts; screen context passed from active screen.
- [x] Settings → AI: providers list/add/edit/delete/test, model picker, default model, auto-approve toggle, audit list with undo.
- [x] Light/dark + mobile/desktop verification.

**Done when:** with a configured provider, a user can chat in Bangla, get grounded answers with tappable citations, approve/reject write actions, and undo from the audit list; no-provider state guides setup cleanly.

---

## M17 — MCP & local server

**Backend**

- [x] Local server routes on desktop: `GET /health`, `/mcp` (Streamable HTTP, JSON-RPC 2.0), `GET /api/v1/...` reserved; port setting + conflict error; disabled on Android.
- [x] MCP server: `initialize`, `tools/list` (read-only filter), `tools/call` (same handlers, `actor=mcp`, audit snapshots, `mcp_call_log`, no approval prompt), capabilities.
- [x] Auth: bearer token (32 random bytes, base64url) in `internal/kernel/secrets` + `local_tokens`; 401 on missing/wrong; rotate; light per-token rate limit.
- [x] MCP client: `stdio` (spawn on demand, keep alive, restart once, stop on close, stderr ring buffer) and `http` (url + headers); test connection → `tools/list` → `mcp_server_tools` sync; tools exposed to AI as `mcp_<server>_<tool>` with `readOnlyHint` mapping + 50k truncation.
- [x] `MCPService` + `internal/shell/services/mcp_service.go` + `server:status` events.
- [x] Tests: auth, read-only mode, tools/list/call, token rotation, client sync logic with fake server.

**Frontend (`frontend/src/features/mcp` — Settings → MCP)**

- [x] Server panel (desktop): status, URL, token reveal/copy/rotate, read-only toggle, copy-paste client snippets (Claude/Cursor/OpenCode style JSON).
- [x] Android: "লোকাল MCP সার্ভার এই ডিভাইসে উপলব্ধ নয়" state, URL/token hidden.
- [x] External servers: list, add/edit/delete (stdio/http), test connection, per-tool enable toggles, last call log view.
- [x] Light/dark + viewport verification.

**Done when:** an external MCP client can list and call tools on desktop with bearer auth; read-only mode blocks writes; Android shows the server as unavailable; external MCP tools appear in AI chat.

---

## M18 — Backup & restore

**Backend (`internal/features/backup`)**

- [x] Backup builder: `VACUUM INTO` snapshot in data-dir staging, copy attachments, `manifest.json` (app/schema version, installed packs, row counts, db sha256), non-secret `settings.json`, zip, retention (default 10), `backup_runs` row, `backup:progress` events.
- [x] `Target` interface + `FolderTarget`; staging under `<dataDir>/islamic-guide-backup-*` (never `os.TempDir()`).
- [x] Restore: manifest read, checksum + schema version checks, archive safety limits (entries, sizes, ratio, no symlinks), extraction bounds, pre-restore safety backup, stop jobs/streams/DB, replace DB (+ remove `-wal`/`-shm`) + attachments + settings, reopen, migrate, verify packs, emit change events.
- [x] Scheduled auto backup job + startup stale check.
- [x] Tools: `backup_list`, `backup_status`, `backup_now`.
- [x] Tests: create → restore round-trip, corrupt zip rejection, zip-bomb/limit rejection, schema-newer refusal, retention pruning, pack manifest check.
- [x] `internal/shell/services/backup_service.go` + events.

**Frontend (`frontend/src/features/backup` — Settings → Backup)**

- [x] Backup panel: "এখনই ব্যাকআপ নিন", target folder display + choose folder, backup list (date, size, trigger), retention setting, auto-backup toggle/time.
- [x] Restore flow: pick file (or list), validation summary, destructive confirm + automatic safety backup, progress, reload state.
- [x] Android: sandbox `backups/` folder for backups; "ফাইল থেকে রিস্টোর" via SAF picker.
- [x] Light/dark + viewport verification.

**Done when:** backup zip restores cleanly on desktop and Android (emulator), unsafe archives are refused, and scheduled backups run.

---

## M19 — Settings & content management

- [x] Settings home with grouped sections: Profile & timezone, Appearance (system/light/dark), Language (বাংলা), Location & prayer, Content & storage, AI, MCP, Backup & restore, About.
- [x] Content & Storage panel: installed packs (size, version, source/license link, remove if optional), available packs (install), database size, row counts, "ডাটাবেস কম্প্যাক্ট করুন" action, storage breakdown.
- [x] Appearance: theme selector, preview; persisted instantly.
- [x] Profile: name, timezone (default Asia/Dhaka), Hijri adjustment ±1.
- [x] About: version, data dir path, platform, license/OFL notices for bundled fonts and content.
- [x] `AppService` methods for status/settings/open data folder; `ContentService` wiring.
- [x] Mobile layout for Settings with back handling.
- [x] Light/dark + viewport verification.

**Done when:** every setting persists and takes effect immediately; content packs can be installed/removed with live size updates.

---

## M20 — Windows build & packaging

- [x] `build/windows/Taskfile.yml`: `windows:build` (production tags, `-H windowsgui`, `-ldflags "-w -s"`), `windows:package`.
- [x] Icon `.ico` + version resource (`info.json`, `wails3 generate syso`).
- [x] NSIS installer script (per-user install, start menu shortcut, uninstaller) → `bin/islamic-guide-amd64-installer.exe`.
- [x] Portable `bin/islamic-guide.exe` runs on a clean Windows profile (fresh `%APPDATA%\IslamicGuide`).
- [x] First-run flow works: packs import, DB created, window shows Home.
- [x] Smoke checks: launch, navigate main screens, backup, restart persistence.
- [x] SHA-256 checksums generated.

**Done when:** both portable `.exe` and NSIS installer are produced from `wails3 task windows:*` and pass smoke checks.

---

## M21 — Linux build & packaging

- [x] `build/linux/Taskfile.yml`: `linux:build` (`-tags gtk3,production,sqlite_fts5`), `linux:package`.
- [x] `.desktop` entry, app icon sizes, nfpm `nfpm.yaml` metadata/version.
- [x] AppImage recipe/asset.
- [ ] Run `linux:package` on a Linux host/CI runner → `bin/islamic-guide`, `bin/islamic-guide.deb`, `bin/islamic-guide-x86_64.AppImage`.
- [ ] Smoke test: `/health` responds, app launches, data dir at XDG path, fresh-install import works.
- [x] SHA-256 checksums generated.

**Done when:** all three Linux artifacts build in CI and the binary passes the launch + `/health` smoke test.

---

## M22 — Android host, mobile parity & APK/AAB

**Host project (`build/android`)**

- [x] Gradle host project in `build/android/` (own layout per `STRUCTURE.md` §7; Persona's host is a reference only): `applicationId com.islamicguide.app`, `versionName 0.1.0`, `versionCode 1`, namespace/Java package `com.wails.app` (JNI symbols). Java host split into small classes: `MainActivity`, `WailsBridge`, `ExternalLinks`, `NotificationHelper`, `CompassSensor`, `BackgroundService` (plus `SecureBridge`, `OriginPolicy`, `WailsPathHandler`, `AppWebView`, `SecureStoreHelper`, `Haptics`, `DialogHelper`, `SystemEvents`, `PickerCache`).
- [x] `MainActivity` (WebViewAssetLoader at `https://wails.localhost`, origin-scoped `WebMessageListener` bridge + document-start shim, no `addJavascriptInterface`), `ExternalLinks`, back callback → `islamic-guide:back`.
- [x] Manifest: minimal permissions (INTERNET, ACCESS_NETWORK_STATE, POST_NOTIFICATIONS, foreground service only if used), `allowBackup="false"`.
- [x] App name `ইসলামিক সহায়িকা` in `strings.xml`; launcher + adaptive icons from `build/appicon.png`.
- [x] `build/android/scripts/androidtool/` (`main.go`, `deps.go`, `compile.go`, `assemble.go`, `adb.go`): `check-deps`, `compile` (NDK, `GOOS=android`, `c-shared`, `-tags production|debug,android,sqlite_fts5`), `assemble`, `run-apk`, `ensure-emulator`, `logs`.
- [x] `build/android/Taskfile.yml`: `install:deps`, `build`, `package`, `package:fat`, `bundle`, `bundle:fat`, `run`, `run:device`, `deploy-device`, `deploy-emulator`.

**Platform Go files**

- [x] `main_android.go` active (`application.RegisterAndroidMain` + process-wide `sync.Once`); lifecycle tracking, background reminder notifications and secure-store hooks in `internal/platform/runtime_android.go` + `secure_android.go`, wired to Wails Android events/native calls from `internal/shell/host_android.go` + `host_android_hooks.go`; the `*_desktop.go` files stay parity no-ops. The foreground-service bridge (`BackgroundService` / `application.Android.StartForegroundService`) exists but no Go long-running job requests it yet.
- [ ] `internal/platform/paths_android.go`, `server_android.go`, `secure_android.go` active and tested on emulator. (Paths + disabled server verified on emulator; Keystore-backed secure store path not yet exercised.)
- [x] Compass hook: Android `CompassSensor` emits `islamic-guide:compass`; frontend Qibla screen subscribes; manual fallback stays for devices without a sensor. Hardware sensor not present on emulator (unverified on device).
- [ ] Haptic feedback hook for Tasbih (optional, if host supports it). (Host hooks `AndroidHapticTick/Ok` are wired; frontend still calls `navigator.vibrate`.)

**Mobile UI & parity checks**

- [x] Mobile shell: drawer, compact top bar, bottom nav (হোম · কুরআন · নামাজ · AI · আরও), safe areas, IME resizing. (Verified rendering on emulator; IME resize not separately exercised.)
- [ ] Phone-width sweep of every screen + overlays at 360/390/412 px in light + dark; pixel pass (touch targets, wrapping, scrollable modals).
- [x] Hardware/gesture back closes modals, drawers, reader panes, AI screen, then exits at root. (Emulator: back from Qibla returned Home; back at Home exited to launcher.)
- [ ] Secrets stored via Android Keystore-backed storage; MCP shows unavailable with no `11437` listener.
- [ ] SAF restore verified end-to-end; sandbox backups folder works.
- [ ] Reminder notifications appear when backgrounded; permission flow handled.
- [x] Debug APK installed and launched on emulator; logcat clean of secrets/payloads.
- [x] Release APK (arm64 + fat) → `bin/islamic-guide.apk`; AAB → `bin/islamic-guide.aab`; verified with `aapt2` + `apksigner`; SHA-256 recorded. (Built locally with debug-keystore fallback; real-keystore signing + CI run pending.)
- [ ] `docs/ANDROID.md` parity log completed for every row in `CROSS_PLATFORM.md` §9.

**Done when:** release APK runs the full app on emulator/device with all modules, back navigation, notifications, backup/restore, and secrets parity verified.

---

## M23 — Release engineering & CI

- [x] `.github/workflows/desktop-packages.yml`: build Windows portable + NSIS and Linux binary/.deb/AppImage on hosted runners; `/health` smoke; upload artifacts + SHA-256. (Workflow ready; first run happens on tag push — no Linux host here.)
- [x] Optional Android workflow (build APK/AAB with SDK/NDK, upload artifacts). (`.github/workflows/android.yml`: debug APK, fat release APK + AAB, `aapt2`/`apksigner` verification, optional release keystore via secrets, checksums; first run on tag push.)
- [x] Version sync check (`tools/checks/versionsync`, `task check:versions`): `internal/app/version.go`, `build/config.yml`, `build/windows/info.json`, `build/linux/nfpm/nfpm.yaml`, `build/android/app/build.gradle`, `frontend/package.json`.
- [x] `docs/RELEASE.md` final checklist; `CHANGELOG.md`; `README.md` (product overview, screenshots, build instructions, download table); `LICENSE` (code) + third-party license notices (fonts OFL, content pack licenses) in `THIRD_PARTY_NOTICES.md`.
- [x] `SECURITY.md`, `CONTRIBUTING.md`, `CODE_OF_CONDUCT.md` (Persona pattern).
- [ ] Tag `v0.1.0`; publish release artifacts + checksums. (Blocked locally: no git remote configured; tag once CI artifacts are verified.)

**Done when:** CI produces all desktop packages from a tag and the release checklist passes end-to-end.

---

## M24 — QA, performance & security hardening

- [x] Corpus-size benchmarks: cold start, Quran search latency, hadith search latency, DB size per pack, memory ceiling; fix regressions. (Baseline in `docs/PERFORMANCE.md`: cold 7.08 s / 71.08 MB DB, warm 1.99 s, Quran search 21.2 ms, hadith search 58.3 ms with FTS5; no regression fix needed.)
- [x] Data integrity: DB integrity check on open/close, `PRAGMA optimize`, WAL checkpoint behavior, compact action verified. (`store.Open`/`Close` run `PRAGMA quick_check`; Close truncates WAL + `PRAGMA optimize`; tests in `internal/kernel/store/store_test.go`; compact test `TestRemoveOptionalPackAndVacuum` passes.)
- [x] Accessibility pass: contrast AA in both themes, focus rings, keyboard navigation (desktop), touch target audit, screen-reader labels on icon buttons. (Light tokens darkened to AA, `--control-border` ≥3:1, Modal focus trap + restore, 44px controls, 141 buttons audited with 0 unlabeled; details in `docs/QA_REVIEW.md`. Real screen-reader/OS font-scale session still recommended.)
- [ ] Edge cases: empty DB, no location set, no AI provider, offline mode, corrupt pack, interrupted download, low disk space, timezone/DST changes, Hijri ±1. (Reviewed in `docs/QA_REVIEW.md`: covered by tests — including interrupted downloads via `TestDownloaderInterruptedStreamStagesNothing` — except low disk space, an explicit DST-transition test, and Android IME resize.)
- [x] Security review: secrets never in logs/backups/DB, CSP verified, Android bridge/navigation allowlist, restore archive limits, MCP auth, tool input validation. (Static review + targeted tests pass; no dynamic penetration test; details in `docs/QA_REVIEW.md`.)
- [x] Full parity matrix re-verified; `docs/PROGRESS.md` complete; known-issues list written. (`docs/CROSS_PLATFORM.md` §9 updated to evidence-based statuses; `docs/KNOWN_ISSUES.md` tracks remaining items.)

**Done when:** all checks pass on Windows, Linux, and Android builds with no open blocker bugs.

---

## M25 — Later wave (after v0.1)

**Widgets on every device** *(architecture already documented — [CROSS_PLATFORM.md](CROSS_PLATFORM.md) §6.1, [BACKEND.md](BACKEND.md) §3.6, [FRONTEND.md](FRONTEND.md) §11, [STRUCTURE.md](STRUCTURE.md). Final widget kinds will be chosen by the project owner; candidates only: prayer times + next-prayer countdown, daily ayah/hadith, continue reading, tasbih quick counter, ibadah/qaza summary, Hijri & Bangla date.)*

- [x] Backend feature `internal/features/widgets/`: migrations (`widget_instances`), `instances.go`, `storage.go` (atomic snapshot writes to `<dataDir>/widgets/`), `snapshots.go`, `builders.go` + `snapshot_<kind>.go` per chosen kind, `ports.go`, `tools_read.go`, `tools_write.go`, tests (slot selection by time, `nextRefreshAt`, stale snapshot handling). (Six candidate kinds shipped: `prayer_times`, `daily_card`, `continue_reading`, `tasbih_quick`, `worship_summary`, `hijri_date`; snapshots precompute 8 local days; atomic temp-file + rename writes; 8-day rollover window.)
- [x] `WidgetsService` + `internal/shell/services/widgets_service.go`; regenerate bindings; tools `widgets_list_kinds`, `widgets_list_instances`, `widgets_get_snapshot`, `widgets_add`, `widgets_configure`, `widgets_remove`. (Facade registered in `services.All`; frontend calls services by `Call.ByName`, no checked-in binding files; all six tools registered and tested.)
- [ ] Snapshot rebuild hooks on relevant `islamic-guide:changed` events, date/timezone rollover, app start, manual refresh; `widgets:updated` + `widgets:snapshot` events; `app:open-route` handled by `shell/router.svelte.ts`. (Backend hooks done: `islamic-guide:changed` subscription, 30 s `widgets_refresh` scheduler job for prayer/date rollover, app-start `RefreshAll`, manual `Refresh`/`RefreshAll`; `widgets:updated` + `widgets:snapshot` emitted; `platform.Widgets.RequestRefresh` hook wired. Pending: `app:open-route` handling in `shell/router.svelte.ts`.)
- [ ] **Desktop (Windows + Linux, shared):** `internal/shell/widget_windows.go` — frameless, transparent, always-on-top windows, bounds persisted in `widget_instances.position_json`, close/remove behavior; `frontend/widget.html` (second Vite entry) + `src/widget-main.ts` + `features/widgets/widget/WidgetRoot.svelte`; one `<Kind>Widget.svelte` per chosen kind at S/M/L footprints; drag region, click-through to app route, live updates.
- [ ] **Android home-screen widgets:** `WidgetDataStore.java`, `WidgetRefreshWorker.java`, `WidgetRefreshScheduler.java`, `<Kind>WidgetProvider.java` per chosen kind; `res/layout/widget_<kind>_<size>.xml` (small/medium/large), `res/xml/widget_info_<kind>.xml`, light/dark colors mirroring tokens; refresh via `AlarmManager`/`WorkManager` at `nextRefreshAt` while the app is closed; `platform.Widgets.RequestRefresh` when the app is alive; tap → `app:open-route`.
- [ ] **Widgets manager:** `frontend/src/features/widgets/` (`screens/WidgetsScreen.svelte`, `components/WidgetPreviewCard.svelte`, `WidgetOptionsForm.svelte`, `WidgetInstanceRow.svelte`), route `widgets.manage` linked from More + Settings; desktop "ডেস্কটপে যোগ করুন", Android `requestPinAppWidget` + launcher-picker fallback; calm empty state.
- [ ] **Verification:** snapshot/file unit tests; desktop widget QC (S/M/L, light/dark, multi-monitor, restart restores bounds); Android emulator QC (pin, refresh at `nextRefreshAt`, tap-through, behavior with app closed); parity matrix + finder map updated.
- [ ] **Optional native integrations (only if needed later):** Windows 11 Widgets Board provider (packaged identity), KDE Plasma widget / GNOME extension reading snapshots.

**Other later-wave items**

- [ ] **More worship insights:** monthly/yearly namaz & qaza reports, habit trend charts, Ramadan mode (fasting tracker, tarawih, quran khatm plan), "sunnah missed" stats.
- [ ] **More modules:** e.g. Zakat calculator, inheritance calculator, 99 Names of Allah (asmaul husna), Prophet stories / seerah timeline, Islamic Q&A library, kids mode — each via the module system.
- [x] **Quran listening & khatm tracker (phase 1):** surah recitation streaming from free public CDNs (Al Quran Cloud, mp3quran.net), 15-reciter curated catalog, global mini player (seek, compact volume/mute, speed, repeat, next/prev), per-surah offline download cache served same-origin, progress events, Listen screen + Quran home banner + reader listen button, mock parity, tests. Reading/listening khatm tracker with separate current cycles, automatic surah-complete marking, editable monthly goals + khatm target days, permanent lifetime completions, monthly/yearly/previous-period UI, Home visual progress card, and `quran.tracker` screen. Details: `docs/AUDIO_VIDEO_PLAN.md`.
- [ ] **Offline audio (phase 2):** adhan audio packs, Android background playback/media notification, desktop media keys/sleep timer, per-ayah sync + highlighting, translation audio packs, storage controls.
- [ ] **Quran video (phase 3):** planned in `docs/AUDIO_VIDEO_PLAN.md`; starts only when lawful licensed sources are verified. No YouTube/Facebook embeds.
- [ ] **Cloud sync (optional):** E2E-encrypted multi-device sync reusing Persona's `internal/backupsync` pattern (Supabase/Firebase adapters), with local backup still first.
- [ ] **Dual language:** English UI + translations (locale switch, `en.ts`), more languages after.
- **More translations/tafsir/hadith packs:** expanded optional catalogue in Settings → Content. (Hadith expanded:
  Abu Dawud, Tirmidhi, Nasai, Ibn Majah, Muwatta Malik added as optional embedded packs; reader redesigned
  with paragraph formatting, inline Arabic typography, styled references/grades, font settings and
  previous/next navigation.)
- [ ] **AI enhancements:** optional on-device/offline model support if feasible, voice input, streaming TTS, richer citation previews, evaluation suite expansion.
- [ ] **Sharing & export:** journal export to Markdown, daily card image share, backup export to user-chosen folder on Android via SAF.

---

## Decisions log (append as we go)

| Date | Milestone | Decision |
|---|---|---|
| — | M0 | Stack: Go 1.26 + Wails v3 + SQLite (CGO, FTS5) + Svelte 5 / TS / Vite 8 / Tailwind v4 |
| — | M0 | Identity: Islamic Guide / ইসলামিক সহায়িকা / `com.islamicguide.app` |
| — | M0 | Bangla-only UI v1; fonts Baloo Da 2 (UI) + Noto Naskh Arabic (Arabic) |
| — | M0 | Emerald + gold + cream; light + dark system default; modern minimal + subtle Islamic geometry |
| — | M0 | Mobile nav: হোম · কুরআন · নামাজ · AI · আরও; AI = desktop side drawer / mobile full screen |
| — | M0 | App icon: flat 8-point star medallion, emerald field, cream lines, gold crescent-star, no text |
| — | M0 | Widgets on every device: desktop (Windows + Linux) = shared frameless always-on-top Wails widget windows with live data; Android = native AppWidgets rendering Go-precomputed snapshot JSONs (`<dataDir>/widgets/`); optional native board/plasma integrations later; widget kinds chosen by owner later |
| — | M0 | Modular structure rule: feature-first folders (`internal/features/<name>`, `frontend/src/features/<name>`), strict import matrix, hard **500-line cap** per code file enforced by `tools/checks/filelen` |
| 2026-12-20 | M25 | Quran listening phase 1: stream surah recitations from Al Quran Cloud + mp3quran.net, cache per surah under `<dataDir>/content/audio/quran/`, serve cache same-origin via asset handler, global mini player; video deferred until a licensed source is verified |
