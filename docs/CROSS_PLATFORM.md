# Islamic Guide — Cross-Platform Architecture

How **Islamic Guide** is built once and shipped on **Windows, Linux, and Android (APK)** with AI support. It follows the architecture of our Persona app (`../Persona/Persona`).

> **Status:** architecture only — no application code exists yet.
> **Companion docs:** [BACKEND.md](BACKEND.md) for the Go backend · [FRONTEND.md](FRONTEND.md) for the Svelte UI and design system · [STRUCTURE.md](STRUCTURE.md) for the file/folder plan · [ROADMAP.md](ROADMAP.md) for the master working checklist.

---

## 1. Reference: how Persona does it

| Layer | Persona implementation | Islamic Guide |
|---|---|---|
| Language | Go 1.26+ | Same |
| App shell | Wails v3 (native desktop webview + native Android WebView host) | Same |
| Backend | `internal/**` — plain Go modules, SQLite, AI, MCP, backup | Same pattern (see [BACKEND.md](BACKEND.md)) |
| UI | One responsive Svelte 5 + TypeScript + Vite + Tailwind app | Same pattern (see [FRONTEND.md](FRONTEND.md)) |
| Wails edge | Thin Wails adapters + shell entry (`internal/shell/`) | Same pattern, own layout ([STRUCTURE.md](STRUCTURE.md)) |
| Platform code | Build assets in `build/windows`, `build/linux`, `build/android` + a few build-tagged Go files | Same |
| Secrets | OS keychain on desktop, Android Keystore-backed storage, `0600` fallback file | Same |
| AI | OpenAI-compatible providers, streaming, tool loop, approvals, audit/undo, one tool registry for AI + MCP | Same, plus Islamic source-grounding rules |
| Local server | `127.0.0.1:11436` on desktop, disabled on Android | Same pattern, port `11437` |

**Core insight from Persona:** Windows, Linux, and Android are three shells around **one shared implementation**. Android is not a fork — it compiles the same `internal/**` packages and the same `frontend/src/**` into `libwails.so` + a Gradle host project. Only genuine OS differences (paths, secure storage, file pickers, lifecycle, notifications, sensors) live behind small build-tagged interfaces implemented for every platform.

---

## 2. Decisions at a glance

| Concern | Decision | Notes |
|---|---|---|
| Go module | `islamic-guide` | `go 1.26.0` |
| Product name | `Islamic Guide` | Bangla display name: **ইসলামিক সহায়িকা** |
| Application ID | `com.islamicguide.app` | Confirmed |
| Version | `0.1.0` | Kept in sync in every version location (§7) |
| App shell | `github.com/wailsapp/wails/v3` | Same major version as Persona |
| Backend | Go 1.26 + SQLite (`mattn/go-sqlite3`, CGO, WAL, FTS5) | Details in [BACKEND.md](BACKEND.md) |
| Frontend | Svelte 5 + TypeScript + Vite 8 + Tailwind CSS v4 | Details in [FRONTEND.md](FRONTEND.md) |
| UI language | Bangla only in v1; dual language later | i18n catalog from day one |
| Fonts | UI: **Baloo Da 2** · Arabic: **Noto Naskh Arabic** | Both self-hosted (OFL), no remote font requests |
| Design direction | Emerald + gold + cream · light + dark (system default) · modern minimal with subtle Islamic geometry | Tokens in [FRONTEND.md](FRONTEND.md) §8 |
| Dev Vite port | `9247` | Persona uses `9246` |
| Local server / MCP | `127.0.0.1:11437` (`/health`, `/mcp`, `/api/v1`) | Desktop only; disabled on Android |
| AI provider default | Any OpenAI-compatible provider; optional KeyRoute preset `http://127.0.0.1:11435/v1`, model `auto` | No key bundled |
| Data approach | Everything local in one SQLite DB | Large-corpus strategy in [BACKEND.md](BACKEND.md) §5 |

All other stack decisions (SQLite pragmas, FTS5 tag, module system, AI loop, package layout) follow Persona.

---

## 3. Golden rules

1. **One implementation per feature.** Shared logic in `internal/**`, shared UI in `frontend/src/**`, shared adapters in `internal/shell/services/**`. Platform folders hold only build assets and host plumbing. Every feature lives in one backend folder and one frontend folder ([STRUCTURE.md](STRUCTURE.md)).
2. **Modular monolith.** One binary (or one Android shared library), one process, one local database; each feature is a Go package owning its tables, migrations, service, tools, and UI folder.
3. **A module owns its data.** Modules talk to each other through service interfaces, never by reading another module's tables.
4. **One tool registry.** Each module registers its operations once; AI chat and the MCP server use the same tools and rules.
5. **Wails stays at the edge.** Only `internal/shell/**`, the build-tagged Android files in `internal/platform/**`, and the root entry files touch Wails. Kernel packages, engines, and feature packages are plain Go.
6. **Local-first.** Network only for user-configured AI providers, optional content downloads, user-added MCP servers, and optional later sync.
7. **Events, not polling.** Backend emits `islamic-guide:changed` after mutations; screens reload only what changed.
8. **Platform code is the exception, and it is complete.** Any OS-specific behavior is implemented for **every** platform in the matching file and recorded in the parity matrix (§9).

Backend internals are in [BACKEND.md](BACKEND.md); frontend internals in [FRONTEND.md](FRONTEND.md); the full file map in [STRUCTURE.md](STRUCTURE.md).

---

## 4. System overview

```mermaid
flowchart LR
    UI["Svelte 5 UI<br/>(shared, responsive)"] <-->|"Wails bindings + events"| S["Wails services<br/>internal/shell/services"]
    S --> R["Go runtime + module registry"]
    R --> B["Backend docs →<br/>modules · SQLite/FTS5 · content packs"]
    R --> AI["AI engine<br/>grounded tools + approvals + audit"]
    R --> MCP["MCP server (desktop) + client"]
    R --> SCH["Scheduler<br/>prayer / reminder jobs"]
    B --> DB[("Local SQLite DB<br/>+ content packs + backups")]
    AI --> DB
    MCP --> DB
    SCH --> DB

    AI -.->|"optional"| LLM["OpenAI-compatible API"]
    MCP -.->|"optional"| EXT["External MCP servers"]
```

---

## 5. One app, three shells

### 5.1 Shared

| Shared source | Contents |
|---|---|
| `internal/**` | All business logic ([BACKEND.md](BACKEND.md)) |
| `frontend/src/**` | One responsive Svelte 5 UI ([FRONTEND.md](FRONTEND.md)) |
| `internal/shell/**` | Wails v3 edge: app creation, window, service registration, thin per-feature adapters, lifecycle hooks |
| `internal/app/**` | Composition root: runtime, wiring, ports, version |
| Root `main.go`, `main_android.go` | Tiny entry files: embed `frontend/dist` → `shell.Run(assets)`; Android entrypoint registration |

### 5.2 Platform-specific (only this)

| Concern | File(s) | Windows / Linux desktop | Android |
|---|---|---|---|
| Default data dir | `internal/platform/paths_desktop.go`, `paths_android.go` | `%APPDATA%\IslamicGuide` / `~/.local/share/islamic-guide` | App sandbox `filesDir/IslamicGuide` |
| Secure storage primitives | `internal/platform/secure_desktop.go`, `secure_android.go` (store API + fallback in `internal/kernel/secrets`) | OS keychain via `go-keyring` (+ `0600` fallback file) | Keystore-backed `application.Mobile.Secure*` (+ fallback) |
| Local server | `internal/platform/server_desktop.go`, `server_android.go` | Enabled | Disabled (`LocalServerSupported() == false`) |
| Lifecycle & notifications | `internal/platform/lifecycle_*.go`, `notify_*.go`, `internal/shell/hooks_*.go` | No-op hooks; in-app reminders | Activity resume/pause tracking, background local notifications, optional foreground service |
| File open / restore | Shared backup code + Wails dialogs | Native dialog | Wails SAF picker (cache copy path) |
| Folder picker | Shared + platform branch | Native folder dialog | App sandbox `backups/` folder |
| Compass sensor (qibla) | `internal/platform/sensor_*.go` (`Compass`) | Manual city/coordinates + bearing graphic | Device compass if the host exposes it; manual fallback always works |
| Widget refresh hook | `internal/platform/widgets_desktop.go`, `widgets_android.go` (`Widgets`) | No-op — desktop widget windows are shared windows managed by `internal/shell/widget_windows.go` | `RequestRefresh(kind)` asks the host to refresh AppWidgets after snapshots change |
| Build assets | `build/windows`, `build/linux`, `build/android` | Icons, NSIS, `.desktop`, nfpm, AppImage | Gradle host, Java Wails host, manifest, icons, `androidtool` |
| Entry hook | `main_android.go` | — | c-shared entrypoint |

**Build tags:** Android implies both `android` and `linux` Go tags. Android-only files use `//go:build android`; desktop hooks use `//go:build !android`; Linux-desktop-only files use `//go:build linux && !android`. Android builds include `sqlite_fts5` and either `debug` or `production`.

### 5.3 Android build mechanics (from Persona)

1. Frontend builds to `frontend/dist`, embedded by `main.go`.
2. `build/android/scripts/androidtool compile` locates the NDK, selects the host toolchain, sets `GOOS=android`, `GOARCH`, `CGO_ENABLED=1`, `CC/CXX` to the NDK clang wrapper, and runs `go build -buildmode=c-shared` for the root package with `-tags production,android,sqlite_fts5` (or `debug,android,sqlite_fts5`). Output: `build/android/app/src/main/jniLibs/<abi>/libwails.so`. No generated overlay files.
3. Gradle packages the Java host, manifest, resources, and only the ABIs present in `jniLibs` (`assembleRelease` → APK, `bundleRelease` → AAB).
4. `androidtool` wraps emulator/device helpers (install, launch, logs, dependency check). Android tasks run from Windows, Linux, or macOS.

---

## 6. Platform behavior map (parity contract)

| Concern | Windows / Linux desktop | Android |
|---|---|---|
| Data dir | `%APPDATA%\IslamicGuide` / XDG data dir (`ISLAMIC_GUIDE_DATA_DIR` overrides) | `filesDir/IslamicGuide` (`ISLAMIC_GUIDE_DATA_DIR` overrides) |
| Secure storage | OS keychain + `secrets.fallback` (0600) | Keystore-backed storage + fallback |
| UI shell | Sidebar (≥ 900 px), AI side drawer for chat | Drawer + bottom nav (**Home · Quran · Prayer · AI · More**), AI chat full screen |
| System back | Escape / UI close | `islamic-guide:back` closes overlays, drawers, detail views, reader panes before exiting |
| File open / restore | Native dialog | Wails SAF picker (cache copy path) |
| Backup folder | Native folder picker | App sandbox `backups/` folder |
| Backup staging temp | `<data dir>/islamic-guide-backup-*` | Same shared code (never `os.TempDir()`) |
| Reminders | In-app while running (native notification optional) | In-app toast in foreground; local notification when backgrounded |
| Local / MCP server | `127.0.0.1:11437` | Disabled; UI reports unavailable, URL/token hidden |
| External MCP client | Yes | Yes (same shared client) |
| Compass / qibla | Manual location + bearing graphic | Device compass when available + manual fallback |
| AI provider keys | Shared settings + secure storage | Same |
| Widgets — every device *(kinds TBD by owner)* | `internal/features/widgets` + `internal/shell/widget_windows.go` + `frontend/widget.html` | Desktop widget windows (shared) | Desktop widget windows (shared) | Native AppWidget (Java) reading Go snapshots from `<dataDir>/widgets/` | `build/android/.../widgets/*.java`, `internal/platform/widgets_android.go` |

---

## 7. Build, package, and release

### Requirements

| Tool | Version / notes |
|---|---|
| Go | 1.26+ with CGO enabled |
| Wails v3 CLI | `go install github.com/wailsapp/wails/v3/cmd/wails3@latest` |
| Node.js | 22+ |
| Windows | MinGW-w64 gcc on `PATH` |
| Linux | GTK 3 + WebKit2GTK 4.1 dev packages (`gtk3` build tag) |
| Android | JDK 21, Android SDK platform 35 + build-tools 35.0.0 + platform-tools, NDK 26.3+ |
| Optional packaging | NSIS (`makensis`) for the Windows installer; AppImage tooling downloaded by the Wails CLI |

### Commands and artifacts

| Target | Command | Output |
|---|---|---|
| Dev (hot reload) | `wails3 dev -config ./build/config.yml` | Desktop window with WebView2 / WebKitGTK |
| Windows portable | `wails3 task windows:build` | `bin/islamic-guide.exe` (single file, embedded UI) |
| Windows installer | `wails3 task windows:package` | `bin/islamic-guide-amd64-installer.exe` (per-user NSIS) |
| Linux packages | `wails3 task linux:package` (on Linux) | `bin/islamic-guide`, `bin/islamic-guide.deb`, `bin/islamic-guide-x86_64.AppImage` |
| Android release APK | `wails3 task android:package` (arm64) / `android:package:fat` (arm64 + x86_64) | `bin/islamic-guide.apk` |
| Android Play bundle | `wails3 task android:bundle` / `android:bundle:fat` | `bin/islamic-guide.aab` |
| Android debug on device | `wails3 task android:run` / `android:run:device` | Debug build installed in emulator/device |
| Bindings | `wails3 generate bindings -clean=true -ts -i` | `frontend/bindings/` (after Go service/model changes) |
| Tests | `task test` | Go tests (plain + `sqlite_fts5`) and frontend checks |

- Release builds use `-tags production,sqlite_fts5` (plus `gtk3` on Linux, `android` on Android).
- Android release builds use the debug keystore unless `ANDROID_KEYSTORE_FILE`, `ANDROID_KEYSTORE_PASSWORD`, `ANDROID_KEY_ALIAS`, `ANDROID_KEY_PASSWORD` are set.
- Desktop packaging CI (Persona pattern): `.github/workflows/desktop-packages.yml` builds Windows + Linux packages on hosted runners on dispatch or `v*` tag, smoke-tests Linux `/health`, uploads artifacts with SHA-256 checksums.
- **Version locations** kept in sync (checked by `task check:versions`): `internal/app/version.go`, `build/config.yml`, `build/windows/info.json`, `build/linux/nfpm/nfpm.yaml`, `build/android/app/build.gradle` (`versionName`/`versionCode`), `frontend/package.json`.
- Android identity note (from Persona): the Java package/namespace stays `com.wails.app` because Wails JNI symbols are tied to `Java_com_wails_app_*`; only the application ID is `com.islamicguide.app`. Verify against the Wails v3 version in use during the Android bring-up milestone.

### Checks per milestone

```bash
go test -count=1 ./internal/...
go test -tags sqlite_fts5 -count=1 ./internal/...
go vet ./internal/... .
cd frontend && npm run check && npm run build
wails3 task windows:build        # + linux:package / android:package for targets touched
```

---

## 8. Security & privacy

- Local-first: no accounts, no cloud backend, no telemetry. Network only for user-configured AI providers, user-added MCP servers, optional content downloads, and optional later sync.
- Local server binds `127.0.0.1` only, never `0.0.0.0`; bearer token required on `/mcp`; token rotatable; disabled entirely on Android.
- AI keys, MCP tokens, and future sync credentials live in the OS keychain / Android Keystore via `internal/kernel/secrets` (backed by `internal/platform` secure storage); never in SQLite, settings, logs, backups, or exports (only `key_ref`).
- Markdown rendered through DOMPurify. Embeds/iframes restricted to explicit `https://` sources with sandboxing. CSP in `frontend/index.html`: self scripts/styles, no remote scripts, `object-src 'none'`, `base-uri 'self'`, `form-action 'self'`.
- No remote fonts, scripts, or analytics. Fonts (Baloo Da 2, Noto Naskh Arabic) are bundled in the app.
- Android WebView: main-frame navigation allowlisted to the app origin (`https://wails.localhost`); external `https` links open in the system browser; other schemes blocked; origin-scoped `WebMessageListener` bridge with message size limits (no `addJavascriptInterface`); minimal manifest permissions (`INTERNET`, `ACCESS_NETWORK_STATE`, `POST_NOTIFICATIONS`, foreground-service permissions only if a foreground service is used); sanitized logs; `allowBackup="false"`.
- Backups exclude secrets and device-local metadata. Restore validates manifest, checksums, archive limits (entry count, per-entry and total size, compression ratio), refuses symlinks/non-regular entries, extracts with size bounds, and makes a safety backup first.
- AI never runs shell commands or reads arbitrary files. MCP stdio servers are user-chosen local processes.
- Location (for prayer times/qibla) stays in the local DB/settings; no server-side location lookup.

---

## 9. Feature parity matrix

| Feature area | Shared source of truth | Windows | Linux | Android | Android-specific code |
|---|---|---|---|---|---|
| Features / DB / migrations / FTS5 | `internal/features/**`, `internal/kernel/store/**` | done (tests, build, smoke) | shared code (CI build pending) | done (emulator: migrations + bundled import) | Same CGO SQLite + `sqlite_fts5` via NDK |
| Content packs (Quran/Hadith/Duas/…), large DB handling | `internal/content/**`, `features/*/import_*.go`, `packs/**` | done (tests, smoke) | shared code (CI build pending) | done (emulator: bundled import) | Identical importer; shared HTTP client for optional downloads |
| AI engine / tools / audit | `internal/ai/**` (`providers/`, `chat/`, `guard/`, `prompts/`) | done (tests) | shared code (CI build pending) | implemented (on-device provider call unverified) | Same |
| Local HTTP / MCP server | `internal/server/**`, `internal/mcp/**` | done (tests, `/health` smoke) | shared code (CI smoke pending) | no (disabled; tests verify; UI reports unavailable) | `internal/platform/server_android.go` |
| External MCP client | `internal/mcp/client/**` | done (tests: stdio + HTTP) | shared code (CI build pending) | implemented (on-device unverified) | Same |
| Backup / restore | `internal/features/backup/**` | done (tests; folder picker) | shared code (folder picker; CI build pending) | implemented (sandbox `backups/`; SAF restore UI unverified) | Shell service branch + `internal/platform` dialogs + data-dir staging |
| Prayer times / qibla / reminders | `internal/features/prayer/**` (`engine/`), `internal/kernel/scheduler/**` | done (tests) | shared code (CI build pending) | prayer times verified on emulator; notifications + compass unverified on device | `internal/platform/runtime_android.go` (notifier/lifecycle/compass hooks), `internal/shell/host_android_hooks.go`, `build/android/app/src/main/java/com/wails/app/{CompassSensor,NotificationHelper,BackgroundService}.java` |
| Worship tracker / daily / journal / tasbih / calendar | `internal/features/<name>/**` | done (tests, UI preview) | shared code (CI build pending) | shared code (emulator renders Home/Qibla; other screens unverified on device) | Same |
| Secure secrets | `internal/kernel/secrets/**`, `internal/platform/secure_*.go` | done (tests: keyring + fallback 0600) | shared code | implemented — fallback tested in Go; Keystore round-trip unverified on device | `secure_android.go` |
| Data directory | `internal/platform/paths_*.go` | done (tests, smoke) | shared code | done (emulator: `filesDir/IslamicGuide`) | `paths_android.go` |
| UI / reader / design system | `frontend/src/**` (`lib/**`, `shell/**`, `features/**`) | done (43 routes preview QA; Windows smoke) | shared UI (CI build pending) | done (mobile shell rendered on emulator; full screen sweep pending) | Shared media queries + back handler |
| System back | `frontend/src/lib/platform/back.svelte.ts` | n/a | n/a | Closes overlays/drawers/readers first; exits at root | `MainActivity` back callback dispatches cancelable `islamic-guide:back`; `App.svelte` calls `preventDefault()` when consumed, else WebView history / `finish()` |

### 6.1 Widgets across platforms

Widgets are planned for **every device** — Windows desktop, Linux desktop, and Android home screen. The final widget kinds will be chosen by the project owner; the architecture supports any kind that is a small read-mostly card plus optional settings (candidate list in [FRONTEND.md](FRONTEND.md) §11).

| Layer | Windows | Linux | Android |
|---|---|---|---|
| Host / rendering | **Shared desktop widget windows** — small frameless, transparent, always-on-top Wails windows created by the main app | Same shared windows | **Native AppWidget** (`AppWidgetProvider` + `RemoteViews` XML) |
| UI code | `frontend/widget.html` → `features/widgets/widget/WidgetRoot.svelte` (shared) | Same | Java providers + layouts in `build/android/app/src/main/java/com/wails/app/widgets/` and `res/layout/widget_*` |
| Data source | Live: `WidgetsService.GetSnapshot()` via bindings + `widgets:snapshot` events | Same | Go-written snapshot JSON files `<dataDir>/widgets/<instanceId>.json` |
| Refresh | Instant on any data change | Instant on any data change | Native `AlarmManager`/`WorkManager` at `nextRefreshAt` (works while the app is closed); when the app is alive, `platform.Widgets.RequestRefresh` |
| Add / remove | In-app Widgets manager ↔ `shell/widget_windows.go` | Same | In-app manager → launcher `requestPinAppWidget` (Android 8+), or launcher picker |
| Optional native integrations later | Windows 11 Widgets Board provider | KDE Plasma widget / GNOME extension reading snapshots | — |

**Why two mechanisms:** on desktop a widget is simply another small window of the same app — zero platform code, instant live data, one shared Svelte implementation. On Android, home-screen widgets must be native AppWidgets hosted by the launcher, which may bind them while the app is closed; the shared Go `widgets` feature therefore precomputes time-bounded **snapshots** (upcoming prayer times, daily cards, Hijri dates, `nextRefreshAt`) so the native provider can render the right slot offline and reschedule itself. No business logic lives in a widget or a Java provider. Full pipeline: [BACKEND.md](BACKEND.md) §3.6. Files: [STRUCTURE.md](STRUCTURE.md).

**Adding a feature safely:** implement in shared Go/Svelte code first → if OS behavior is touched, implement it for every platform and update this table → keep service names/payloads identical on every platform → run the checks in §7.

---

## 10. Confirmed product decisions

| # | Decision | Value | Details |
|---|---|---|---|
| 1 | Identity | Islamic Guide · ইসলামিক সহায়িকা · `com.islamicguide.app` | this doc |
| 2 | Data approach | Everything local in one SQLite DB, large-corpus strategy | [BACKEND.md](BACKEND.md) §5 |
| 3 | v0.1 modules | Quran reader + search · Prayer times + Qibla · Duas & Adhkar · AI assistant · Hadith library · Tasbih · **Worship tracker (namaz/sunnah/qaza + habits)** · Journal · Calendar · **Daily ayah/hadith** · Backup | [BACKEND.md](BACKEND.md) §3, [FRONTEND.md](FRONTEND.md) §2 |
| 4 | More features later | **Widgets on every device** (Windows + Linux desktop widget windows, Android home-screen AppWidgets; optional native board/plasma integrations later), more habit/qaza insights, additional modules — each added through the module system. Widget kinds are chosen by the project owner later. | §6, §6.1, [FRONTEND.md](FRONTEND.md) §11 |
| 5 | Language | Bangla-only UI in v1; catalog ready for dual language later | [FRONTEND.md](FRONTEND.md) §7 |
| 6 | Fonts | UI: Baloo Da 2 (Google Fonts `bhalo da 2`) · Arabic: Noto Naskh Arabic | [FRONTEND.md](FRONTEND.md) §6 |
| 7 | Colors & style | Emerald + gold + cream · light + dark, system default · modern minimal + subtle Islamic geometry | [FRONTEND.md](FRONTEND.md) §8 |
| 8 | Home screen | Prayer countdown + times, daily ayah/hadith, continue reading, quick actions, Hijri & Bangla date, Ask AI box, ibadah (namaz/qaza/sunnah) summary | [FRONTEND.md](FRONTEND.md) §2 |
| 9 | Navigation | Mobile bottom nav: Home · Quran · Prayer · AI · More | [FRONTEND.md](FRONTEND.md) §2 |
| 10 | AI assistant | Side drawer on desktop, full-screen chat on mobile | [FRONTEND.md](FRONTEND.md) §9 |
| 11 | Content sources & AI provider | Chosen by us: properly licensed public sources + any OpenAI-compatible provider with optional KeyRoute preset | [ROADMAP.md](ROADMAP.md) M1 |

---

## 11. Roadmap

The full working checklist — every task, done gate, and decision log entry for milestones **M0–M25** — lives in [ROADMAP.md](ROADMAP.md). M0–M20 are complete; M21 (Linux CI packages), M22 (Android device checks + real-keystore signing), M23 (tag/publish) and M24 (accessibility, edge cases, security sign-off) have remaining items tracked there; M25 is the post-v0.1 later wave.
