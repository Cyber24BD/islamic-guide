# Islamic Guide — File & Folder Structure Plan

The complete target layout of the repository, the runtime data folders, and the rules for where code goes.
Companion docs: [CROSS_PLATFORM.md](CROSS_PLATFORM.md) · [BACKEND.md](BACKEND.md) · [FRONTEND.md](FRONTEND.md).

> **Status:** planned structure — nothing here exists in code yet. Mirrors Persona's layout (`../Persona/Persona`).

---

## 1. Repository tree

```text
Islamic-Guide/
├─ docs/
│  ├─ README.md                  # docs index + confirmed decisions at a glance
│  ├─ CROSS_PLATFORM.md          # one codebase → Windows / Linux / Android, build, security, parity
│  ├─ BACKEND.md                 # Go backend architecture
│  ├─ FRONTEND.md                # Svelte UI + design system
│  ├─ STRUCTURE.md               # this file
│  ├─ ROADMAP.md                 # master working checklist: milestones M0–M25, tasks, done gates
│  ├─ CONTENT.md                 # (M1) content pack catalogue: sources, licenses, sizes, bundled/optional
│  ├─ ARCHITECTURE.md            # (as code lands) module tables, API detail
│  ├─ ANDROID.md                 # (as code lands) Android runtime, parity log, release
│  ├─ DESIGN.md                  # (as code lands) final design tokens & components
│  ├─ PROGRESS.md                # (as code lands) milestone log & decisions
│  └─ RELEASE.md                 # (as code lands) release checklist
├─ AGENTS.md                     # agent orientation + golden rules + check commands
├─ main.go                       # shared Wails v3 app shell; embeds frontend/dist; registers services
├─ main_android.go               # //go:build android — RegisterAndroidMain(main)
├─ platform_android.go           # //go:build android — lifecycle, notifications, foreground service
├─ platform_desktop.go           # //go:build !android — no-op platform hooks
├─ events.go                     # event names + payload structs + emit helpers
├─ appservice.go                 # AppService: status, settings, lifecycle
├─ appservice_<module>.go        # one thin Wails adapter per module (see §2.2)
├─ go.mod / go.sum               # module islamic-guide
├─ Taskfile.yml                  # dev, build, run, package, test; includes platform taskfiles
├─ .gitignore                    # ignores bin/, frontend/bindings/ generated files, node_modules, secrets
├─ .github/
│  └─ workflows/
│     └─ desktop-packages.yml    # Windows + Linux packaging CI with checksums
├─ build/
│  ├─ appicon.png                # master icon (source for all platform icons)
│  ├─ config.yml                 # Wails build config: product info, version, dev mode
│  ├─ Taskfile.yml               # shared frontend build + bindings tasks
│  ├─ windows/
│  │  ├─ Taskfile.yml            # windows:build, windows:package (NSIS)
│  │  ├─ info.json               # Windows version resource
│  │  ├─ icon.ico                # generated from appicon.png
│  │  └─ installer/              # NSIS script + installer assets
│  ├─ linux/
│  │  ├─ Taskfile.yml            # linux:build, linux:package (binary, .deb, AppImage)
│  │  ├─ islamic-guide.desktop   # desktop entry
│  │  ├─ nfpm/nfpm.yaml          # .deb metadata + version
│  │  └─ appimage/               # AppImage metadata
│  └─ android/
│     ├─ Taskfile.yml            # android:install:deps, build, package, package:fat, bundle, run...
│     ├─ settings.gradle / build.gradle / gradle.properties / gradlew(.bat)
│     ├─ scripts/androidtool/    # cross-platform NDK compile + Gradle + adb helper (Go)
│     └─ app/
│        ├─ build.gradle         # applicationId com.islamicguide.app, versionName/versionCode
│        └─ src/main/
│           ├─ AndroidManifest.xml
│           ├─ java/com/wails/app/   # MainActivity, WailsBridge, ExternalLinks, foreground service
│           ├─ res/                  # strings.xml (ইসলামিক সহায়িকা), mipmap icons, themes
│           └─ jniLibs/<abi>/libwails.so   # build output, gitignored
├─ internal/
│  ├─ app/
│  │  ├─ app.go                  # Runtime struct, Start/Close, version constant, wiring
│  │  ├─ paths.go                # shared path resolution + ISLAMIC_GUIDE_DATA_DIR override
│  │  ├─ paths_desktop.go        # //go:build !android — %APPDATA%\IslamicGuide, XDG data dir
│  │  ├─ paths_android.go        # //go:build android — filesDir/IslamicGuide
│  │  ├─ local_server_other.go   # //go:build !android — LocalServerSupported() = true
│  │  └─ local_server_android.go # //go:build android — LocalServerSupported() = false
│  ├─ store/
│  │  ├─ store.go                # SQLite open, pragmas, single writer, tx helpers
│  │  ├─ migrations.go           # schema_migrations(module, version, applied_at) runner
│  │  ├─ settings.go             # settings key/value + validation
│  │  ├─ attachments.go          # attachment metadata + file storage under <dataDir>/attachments
│  │  ├─ audit.go                # audit_log + activity_log
│  │  └─ fts.go                  # FTS5 helpers + LIKE fallback + text normalization
│  ├─ secrets/
│  │  ├─ secrets.go              # Store interface + 0600 fallback file
│  │  ├─ platform_keyring.go     # //go:build !android — go-keyring
│  │  └─ platform_android.go     # //go:build android — Mobile.Secure*
│  ├─ content/
│  │  ├─ manifest.go             # pack manifest types, checksums, version compare
│  │  ├─ importer.go             # transactional pack import, idempotency, pack removal + VACUUM
│  │  ├─ registry.go             # installed packs, available packs, storage stats
│  │  ├─ download.go             # optional pack downloads (shared HTTP client, checksum verify)
│  │  └─ normalize.go            # Bangla/Arabic normalization for search
│  ├─ modules/
│  │  ├─ registry.go             # Module interface, Registry (fixed order), start/stop
│  │  ├─ quran/                  # module.go, migrations.go, service.go, tools.go, types.go, import.go
│  │  ├─ hadith/
│  │  ├─ prayer/                 # calculation engine, qibla bearing, locations, settings, reminders
│  │  ├─ duas/
│  │  ├─ tasbih/
│  │  ├─ worship/                # namaz/sunnah/qaza ledger + habit tracker
│  │  ├─ journal/
│  │  ├─ calendar/               # Hijri calendar, Islamic dates, user events
│  │  ├─ daily/                  # daily ayah/hadith selection, read state
│  │  └─ backup/                 # backup/restore engine, retention, Target interface
│  ├─ ai/
│  │  ├─ provider.go             # OpenAI-compatible client, model fetch, streaming
│  │  ├─ engine.go               # chat loop, tool loop, approvals, cancellation
│  │  ├─ tools.go                # Tool types, registry bridge, approval/audit wrapper
│  │  ├─ audit.go                # snapshots + undo
│  │  └─ prompts/                # system prompt templates (Bangla) + grounding rules
│  ├─ mcp/
│  │  ├─ server.go               # Streamable HTTP MCP server (desktop)
│  │  ├─ client.go               # stdio + http MCP client
│  │  └─ types.go                # JSON-RPC types
│  ├─ scheduler/
│  │  └─ scheduler.go            # in-process job runner + reminder scan
│  ├─ notify/
│  │  └─ notify.go               # reminder hook interface + platform dispatch
│  └─ server/
│     └─ server.go               # 127.0.0.1:11437 — /health, /mcp, /api/v1 (disabled on Android)
├─ frontend/
│  ├─ package.json
│  ├─ vite.config.ts
│  ├─ tsconfig.json
│  ├─ svelte.config.js
│  ├─ index.html                 # CSP meta, viewport-fit=cover
│  ├─ bindings/                  # generated by wails3 generate bindings (gitignored)
│  └─ src/
│     ├─ main.ts
│     ├─ App.svelte              # shell: sidebar/drawer, top bar, bottom nav, AI drawer, toasts, modals
│     ├─ app.css                 # Tailwind import, theme tokens (light/dark), fonts, base styles
│     ├─ assets/
│     │  └─ fonts/               # Baloo Da 2 (woff2), Noto Naskh Arabic (woff2) — self-hosted
│     └─ lib/
│        ├─ api/                 # one wrapper per backend service, typed, try/catch
│        ├─ components/          # shared UI kit (see FRONTEND.md §4)
│        ├─ screens/             # one folder per screen: home, quran, hadith, prayer, duas, tasbih,
│        │                       #   worship, journal, calendar, daily, ai, more, settings, search
│        ├─ stores/              # Svelte 5 runes stores: app, ai, notifications, palette, reader
│        ├─ i18n/                # bn.ts (Bangla strings), format.ts (Bangla numerals/dates), index.ts
│        ├─ viewport.svelte.ts   # isMobileViewport() — matchMedia(max-width: 899px)
│        ├─ back.svelte.ts       # islamic-guide:back handler stack (Android system back)
│        ├─ theme.svelte.ts      # theme mode (system/light/dark) + token helpers
│        ├─ toast.svelte.ts      # toast queue
│        └─ actions.ts           # small Svelte actions (focus trap, long-press, etc.)
└─ bin/                          # build outputs (gitignored; release distributables tracked intentionally)
```

---

## 2. Root Go package (Wails edge)

### 2.1 Files

| File | Responsibility |
|---|---|
| `main.go` | Start runtime, start local server (if supported), wire reminder/emit hooks, create Wails app, register services, open window, embed `frontend/dist` |
| `main_android.go` | `//go:build android` — register `main` as the Android c-shared entrypoint |
| `platform_android.go` / `platform_desktop.go` | Same function names on both platforms: `platformAfterStart`, `platformNotifyReminder`, `platformSetBackgroundJob` |
| `events.go` | Event name constants + payload structs + `emit` helpers |
| `appservice.go` | `AppService`: `GetStatus`, settings get/set, open data folder, app info |
| `appservice_<module>.go` | Thin adapter per module: DTO mapping, calls the module service, emits `islamic-guide:changed`, returns fresh records |

### 2.2 Service adapters

`appservice_quran.go`, `appservice_hadith.go`, `appservice_prayer.go`, `appservice_duas.go`, `appservice_tasbih.go`, `appservice_worship.go`, `appservice_journal.go`, `appservice_calendar.go`, `appservice_daily.go`, `appservice_ai.go`, `appservice_mcp.go`, `appservice_content.go`, `appservice_backup.go`, `appservice_home.go` (Home dashboard aggregate), `appservice_search.go` (global search).

Rules: no `context.Context` parameters (Wails limitation — adapters use the runtime context), no DB work in adapters, identical method names/payloads on every platform.

---

## 3. Platform-specific files (complete list)

| File | Build tag | Purpose |
|---|---|---|
| `main_android.go` | `android` | Android entrypoint registration |
| `platform_android.go` | `android` | Activity lifecycle tracking, background reminder notifications, foreground service |
| `platform_desktop.go` | `!android` | No-op platform hooks |
| `internal/app/paths_android.go` | `android` | Android sandbox data dir |
| `internal/app/paths_desktop.go` | `!android` | Windows / Linux / macOS data dirs |
| `internal/app/local_server_android.go` | `android` | Disable loopback server |
| `internal/app/local_server_other.go` | `!android` | Enable loopback server |
| `internal/secrets/platform_android.go` | `android` | Android Keystore-backed secret store |
| `internal/secrets/platform_keyring.go` | `!android` | Desktop OS keychain |
| `build/android/app/src/main/java/com/wails/app/*` | — | Java WebView host, secure bridge, external link handling, foreground service |
| `build/windows/*`, `build/linux/*`, `build/android/*` | — | Build assets and host project |

Anything not in this table lives in shared code. A file that needs `linux && !android` must say so explicitly.

---

## 4. Runtime data folders (per platform)

```text
<data dir>/
├─ islamic-guide.db               # SQLite (WAL: -wal / -shm alongside)
├─ attachments/                   # optional file attachments (journal images, etc.)
├─ content/                       # downloaded content packs (zips) + staging
├─ backups/                       # default backup folder on Android (desktop default: user-chosen)
├─ exports/                       # Markdown / text exports
├─ logs/                          # rotating local logs (no secrets)
├─ secrets.fallback               # only when OS secure storage is unavailable (0600)
├─ islamic-guide-backup-*/        # backup staging (removed after zip)
└─ islamic-guide-restore-*/       # restore staging (removed after restore)
```

| Platform | Default data dir | Override |
|---|---|---|
| Windows | `%APPDATA%\IslamicGuide` | `ISLAMIC_GUIDE_DATA_DIR` |
| Linux | `$XDG_DATA_HOME/islamic-guide` or `~/.local/share/islamic-guide` | `ISLAMIC_GUIDE_DATA_DIR` |
| Android | App sandbox `filesDir/IslamicGuide` | `ISLAMIC_GUIDE_DATA_DIR` |

---

## 5. Where does new code go?

| You are adding… | Put it in |
|---|---|
| New feature with its own data | `internal/modules/<name>/` + `appservice_<name>.go` + `frontend/src/lib/screens/<name>/` |
| New AI/MCP tool | `tools.go` inside the owning module; registered through the module's `Tools()` |
| New table | A new append-only migration in the owning module's `migrations.go` |
| New SQLite pragma / DB helper | `internal/store/` |
| New content corpus | Pack manifest + importer in the owning module, shared logic in `internal/content/` |
| New OS difference | Matching platform files for **every** target + update the parity matrix in `CROSS_PLATFORM.md` §9 |
| New shared UI control | `frontend/src/lib/components/` |
| New screen | `frontend/src/lib/screens/<screen>/` + one navigation entry |
| New user-visible string | `frontend/src/lib/i18n/bn.ts` (never hardcoded in components) |
| Color / spacing / radius value | Token in `frontend/src/app.css` (and documented in `FRONTEND.md` §8) |
| Build asset (icon, installer script, Android manifest) | `build/<platform>/` |
| New backend service adapter | Root `appservice_<name>.go`, registered in `main.go` |

### Ownership rules

- A module reads/writes only its own tables; other modules call its service interface.
- `internal/**` never imports Wails or anything under `frontend/`.
- `frontend/` never contains business rules; it calls services via generated bindings.
- Generated files (`frontend/bindings/`), build outputs (`bin/`, `jniLibs/`, `.so`, keystores, secrets) are never hand-edited or committed — except intentional published release distributables in `bin/`.
- Module folder anatomy (identical for every module): `module.go`, `migrations.go`, `service.go`, `tools.go`, `types.go`, plus `import.go` if it owns content packs, plus `*_test.go`.

---

## 6. Mapping: module ↔ backend folder ↔ frontend folder ↔ service

| Module | Backend package | Frontend screens folder | Wails adapter | Service name |
|---|---|---|---|---|
| Quran | `internal/modules/quran` | `screens/quran` | `appservice_quran.go` | `QuranService` |
| Hadith | `internal/modules/hadith` | `screens/hadith` | `appservice_hadith.go` | `HadithService` |
| Prayer & Qibla | `internal/modules/prayer` | `screens/prayer` | `appservice_prayer.go` | `PrayerService` |
| Duas & Adhkar | `internal/modules/duas` | `screens/duas` | `appservice_duas.go` | `DuasService` |
| Tasbih | `internal/modules/tasbih` | `screens/tasbih` | `appservice_tasbih.go` | `TasbihService` |
| Worship tracker | `internal/modules/worship` | `screens/worship` | `appservice_worship.go` | `WorshipService` |
| Journal | `internal/modules/journal` | `screens/journal` | `appservice_journal.go` | `JournalService` |
| Calendar (Hijri) | `internal/modules/calendar` | `screens/calendar` | `appservice_calendar.go` | `CalendarService` |
| Daily ayah/hadith | `internal/modules/daily` | `screens/daily` | `appservice_daily.go` | `DailyService` |
| Backup | `internal/modules/backup` | `screens/settings` (Backup panel) | `appservice_backup.go` | `BackupService` |
| AI assistant | `internal/ai` (core) | `screens/ai` + `components/ai/` | `appservice_ai.go` | `AIService` |
| MCP | `internal/mcp` (core) | `screens/settings` (MCP panel) | `appservice_mcp.go` | `MCPService` |
| Content packs | `internal/content` (core) | `screens/settings` (Content & Storage panel) | `appservice_content.go` | `ContentService` |
| Home dashboard | aggregate | `screens/home` | `appservice_home.go` | `HomeService` |
| Global search | aggregate | `components/search/` | `appservice_search.go` | `SearchService` |
