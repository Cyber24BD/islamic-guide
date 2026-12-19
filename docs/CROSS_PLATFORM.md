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
| Wails edge | Root `appservice_*.go` adapters + `main.go` | Same |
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

1. **One implementation per feature.** Shared logic in `internal/**`, shared UI in `frontend/src/**`, shared adapters in root `appservice_*.go`. Platform folders hold only build assets and host plumbing.
2. **Modular monolith.** One binary (or one Android shared library), one process, one local database; each feature is a Go package owning its tables, migrations, service, tools, and UI folder.
3. **A module owns its data.** Modules talk to each other through service interfaces, never by reading another module's tables.
4. **One tool registry.** Each module registers its operations once; AI chat and the MCP server use the same tools and rules.
5. **No Wails inside `internal/`.** Backend packages are plain Go; Wails lives only at the app edge (`main.go`, `appservice_*.go`, `platform_*.go`).
6. **Local-first.** Network only for user-configured AI providers, optional content downloads, user-added MCP servers, and optional later sync.
7. **Events, not polling.** Backend emits `islamic-guide:changed` after mutations; screens reload only what changed.
8. **Platform code is the exception, and it is complete.** Any OS-specific behavior is implemented for **every** platform in the matching file and recorded in the parity matrix (§9).

Backend internals are in [BACKEND.md](BACKEND.md); frontend internals in [FRONTEND.md](FRONTEND.md); the full file map in [STRUCTURE.md](STRUCTURE.md).

---

## 4. System overview

```mermaid
flowchart LR
    UI["Svelte 5 UI<br/>(shared, responsive)"] <-->|"Wails bindings + events"| S["Wails services<br/>appservice_*.go"]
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
| Root `appservice_*.go` | Thin Wails service adapters, DTOs, event emitters |
| Root `main.go`, `events.go` | Wails app shell, embedded `frontend/dist`, event names |
| `main_android.go` | `//go:build android` — `application.RegisterAndroidMain(main)` |

### 5.2 Platform-specific (only this)

| Concern | File(s) | Windows / Linux desktop | Android |
|---|---|---|---|
| Default data dir | `internal/app/paths_desktop.go`, `paths_android.go` | `%APPDATA%\IslamicGuide` / `~/.local/share/islamic-guide` | App sandbox `filesDir/IslamicGuide` |
| Secrets | `internal/secrets/platform_keyring.go`, `platform_android.go` | OS keychain via `go-keyring` (+ `0600` fallback file) | Keystore-backed `application.Mobile.Secure*` (+ fallback) |
| Local server | `internal/app/local_server_other.go`, `local_server_android.go` | Enabled | Disabled (`LocalServerSupported() == false`) |
| Lifecycle & notifications | `platform_android.go`, `platform_desktop.go` | No-op hooks; in-app reminders | Activity resume/pause tracking, background local notifications, optional foreground service |
| File open / restore | Shared backup code + Wails dialogs | Native dialog | Wails SAF picker (cache copy path) |
| Folder picker | Shared + platform branch | Native folder dialog | App sandbox `backups/` folder |
| Compass sensor (qibla) | Platform hook interface | Manual city/coordinates + bearing graphic | Device compass if the host exposes it; manual fallback always works |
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
| Home-screen widgets *(later wave)* | Windows widget via native host | Android AppWidget via native host; data served by shared Go services — no business logic in the widget |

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
- **Version locations** kept in sync: `internal/app/app.go`, `build/config.yml`, `build/windows/info.json`, `build/linux/nfpm/nfpm.yaml`, `build/android/app/build.gradle` (`versionName`/`versionCode`), `frontend/package.json`.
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
- AI keys, MCP tokens, and future sync credentials live in the OS keychain / Android Keystore via `internal/secrets`; never in SQLite, settings, logs, backups, or exports (only `key_ref`).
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
| Modules / DB / migrations / FTS5 | `internal/modules/**`, `internal/store/**` | planned | planned | planned | Same CGO SQLite + `sqlite_fts5` via NDK |
| Content packs (Quran/Hadith/Duas/…), large DB handling | `internal/content/**`, module importers | planned | planned | planned | Identical importer; shared HTTP client for optional downloads |
| AI engine / tools / audit | `internal/ai/**`, `internal/ai/prompts/**` | planned | planned | planned | Same |
| Local HTTP / MCP server | `internal/server/**`, `internal/mcp/**` | planned | planned | no (disabled; UI reports unavailable) | `internal/app/local_server_android.go` |
| External MCP client | `internal/mcp/**` | planned | planned | planned | Same |
| Backup / restore | `internal/backup/**` | planned (folder picker) | planned (folder picker) | planned (sandbox `backups/`, SAF restore) | `appservice_backup.go` branch + data-dir staging |
| Prayer times / qibla / reminders | `internal/modules/prayer/**`, `internal/scheduler/**` | planned | planned | planned (background local notification) | `platform_android.go` notification hook; compass hook |
| Worship tracker / daily / journal / tasbih / calendar | Module packages | planned | planned | planned | Same |
| Secure secrets | `internal/secrets/**` | planned | planned | planned | `platform_android.go` |
| Data directory | `internal/app/paths*.go` | planned | planned | planned | `paths_android.go` |
| UI / reader / design system | `frontend/src/**` | planned (desktop) | planned (desktop) | planned (mobile drawer + bottom nav) | Shared media queries + back handler |
| System back | `frontend/src/lib/back.svelte.ts` | n/a | n/a | Closes overlays/drawers/readers first | `MainActivity` back callback dispatches `islamic-guide:back` |

**Adding a feature safely:** implement in shared Go/Svelte code first → if OS behavior is touched, implement it for every platform and update this table → keep service names/payloads identical on every platform → run the checks in §7.

---

## 10. Confirmed product decisions

| # | Decision | Value | Details |
|---|---|---|---|
| 1 | Identity | Islamic Guide · ইসলামিক সহায়িকা · `com.islamicguide.app` | this doc |
| 2 | Data approach | Everything local in one SQLite DB, large-corpus strategy | [BACKEND.md](BACKEND.md) §5 |
| 3 | v0.1 modules | Quran reader + search · Prayer times + Qibla · Duas & Adhkar · AI assistant · Hadith library · Tasbih · **Worship tracker (namaz/sunnah/qaza + habits)** · Journal · Calendar · **Daily ayah/hadith** · Backup | [BACKEND.md](BACKEND.md) §3, [FRONTEND.md](FRONTEND.md) §2 |
| 4 | More features later | Home-screen widgets, more habit/qaza insights, additional modules — each added through the module system | §6, roadmap |
| 5 | Language | Bangla-only UI in v1; catalog ready for dual language later | [FRONTEND.md](FRONTEND.md) §7 |
| 6 | Fonts | UI: Baloo Da 2 (Google Fonts `bhalo da 2`) · Arabic: Noto Naskh Arabic | [FRONTEND.md](FRONTEND.md) §6 |
| 7 | Colors & style | Emerald + gold + cream · light + dark, system default · modern minimal + subtle Islamic geometry | [FRONTEND.md](FRONTEND.md) §8 |
| 8 | Home screen | Prayer countdown + times, daily ayah/hadith, continue reading, quick actions, Hijri & Bangla date, Ask AI box, ibadah (namaz/qaza/sunnah) summary | [FRONTEND.md](FRONTEND.md) §2 |
| 9 | Navigation | Mobile bottom nav: Home · Quran · Prayer · AI · More | [FRONTEND.md](FRONTEND.md) §2 |
| 10 | AI assistant | Side drawer on desktop, full-screen chat on mobile | [FRONTEND.md](FRONTEND.md) §9 |
| 11 | Content sources & AI provider | Chosen by us: properly licensed public sources + any OpenAI-compatible provider with optional KeyRoute preset | [ROADMAP.md](ROADMAP.md) M1 |

---

## 11. Roadmap

The full working checklist — every task, done gate, and decision log entry for milestones **M0–M25** — lives in [ROADMAP.md](ROADMAP.md). Only M0 (this documentation set) is complete; work continues from M1 there.
