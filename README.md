# ইসলামিক সহায়িকা — Islamic Guide

A local-first Islamic guidance app for **Windows, Linux, and Android** with optional, grounded AI support.
One Go + Wails v3 + Svelte 5 codebase; Bangla-first UI; all scripture ships offline in checksummed content
packs; your data stays on your device.

![Islamic Guide home (mobile, light)](docs/screenshots/home-mobile-light.png)

| Home (desktop) | Qur'an | Prayer | Hadith | Tasbih | Dark |
|---|---|---|---|---|---|
| ![Home desktop](docs/screenshots/home-desktop-light.png) | ![Quran](docs/screenshots/quran-mobile-light.png) | ![Prayer](docs/screenshots/prayer-mobile-light.png) | ![Hadith](docs/screenshots/hadith-mobile-light.png) | ![Tasbih](docs/screenshots/tasbih-mobile-light.png) | ![Home dark](docs/screenshots/home-mobile-dark.png) |

*Screenshots captured from the in-browser mock backend at 390×844 (mobile) and 1360×860 (desktop).*

## Features (v0.1.0)

- **Qur'an** — Uthmani Hafs text, two Bangla translations (Muhiuddin Khan, Zohurul Hoque), surah/ayah
  reader, bookmarks, last-read resume, full-text search.
- **Prayer times & Qibla** — IFB default plus MWL, Umm al-Qura, Karachi, ISNA, Egyptian, and custom
  methods; 64 Bangladesh districts + 28 cities; monthly table; Qibla bearing with Android compass hook.
- **Hadith** — Sahih al-Bukhari, Sahih Muslim, Forty Hadith of An-Nawawi (Arabic + Bangla), reader,
  search, bookmarks.
- **Duas & Adhkar** — 40+ duas in 9 categories with Bangla meaning, search, bookmarks.
- **Tasbih, Worship tracker, Journal, Calendar** — dhikr counter with history; namaz/sunnah/qaza/habit
  tracking; private journal with search; Hijri + revised Bangla calendar.
- **Daily ayah / hadith**, **Home dashboard**, and **global search** (⌘/Ctrl+K command palette).
- **AI assistant** — bring your own OpenAI-compatible provider (optional KeyRoute preset); streaming
  Bangla answers grounded in your library, tool calls over app features, approval-gated writes/deletes,
  audit trail with undo.
- **MCP & local server** — optional `127.0.0.1:11437` bearer-protected Streamable HTTP MCP endpoint and
  external MCP clients (stdio + HTTP). Disabled on Android.
- **Backup & restore** — validated zip snapshots, scheduled auto-backup, safety backup before restore.
- **Settings & content** — profile/location, prayer settings, light/dark/system themes, content pack
  management, storage stats, compact.

## Download (v0.1.0)

Artifacts are published on the release page for tag `v0.1.0` (built by GitHub Actions). Checksums are
written alongside each build (`SHA256SUMS.txt` for desktop, `SHA256SUMS-android.txt` for Android).

| Platform | Artifact | Notes |
|---|---|---|
| Windows | `islamic-guide.exe` | Portable single executable, embedded UI |
| Windows | `islamic-guide-amd64-installer.exe` | Per-user NSIS installer (`%LOCALAPPDATA%\Programs\Islamic Guide`) |
| Linux | `islamic-guide` | Binary (GTK3 / WebKit2GTK 4.1) |
| Linux | `islamic-guide.deb` | Debian/Ubuntu package |
| Linux | `islamic-guide-*.AppImage` | Portable AppImage |
| Android | `islamic-guide.apk` | Universal release APK (arm64-v8a + x86_64) |
| Android | `islamic-guide.aab` | Android App Bundle for Play Store |

Requirements: Windows 10+ (x64), Linux with GTK3/WebKit2GTK 4.1, Android 8.0+ (API 26+).

## Build from source

Prerequisites: Go 1.26+, Node 22+, npm, Wails v3 CLI
(`go install github.com/wailsapp/wails/v3/cmd/wails3@v3.0.0`), MinGW-w64 gcc on Windows (or
build-essential on Linux), and GTK3 + WebKit2GTK 4.1 dev packages on Linux.

```bash
cd frontend && npm ci && cd ..

# checks
task check:filelen
task check:versions
go test -count=1 ./internal/... ./tools/...
go test -tags sqlite_fts5 -count=1 ./internal/... ./tools/...
go vet ./...
cd frontend && npm run check && npm run build && npm test

# desktop
wails3 task windows:build
wails3 task windows:package
wails3 task linux:package
```

### Android

Extra prerequisites: JDK 21, Android SDK platform 35 + build-tools 35.0.0 + platform-tools, NDK 26.3+.
`androidtool` builds the frontend, cross-compiles `libwails.so` with the NDK, and drives the Gradle host.

```bash
go run ./build/android/scripts/androidtool check-deps
wails3 task android:build                # debug compile (host ABI)
wails3 task android:assemble:apk         # debug APK -> bin/islamic-guide.apk
wails3 task android:run                  # emulator: build, install, launch
wails3 task android:package:fat          # release APK (arm64 + x86_64)
wails3 task android:bundle:fat           # release AAB
wails3 task android:logs                 # filtered logcat
```

Release signing uses `ANDROID_KEYSTORE_FILE`, `ANDROID_KEYSTORE_PASSWORD`, `ANDROID_KEY_ALIAS`, and
`ANDROID_KEY_PASSWORD`; without them, release builds are signed with the debug keystore for testing.
See `docs/ANDROID.md` for the emulator verification log and remaining on-device checks.

## Privacy & security

- Local-first: everything lives in one SQLite database under the app data dir
  (`%APPDATA%\IslamicGuide`, XDG data dir, or Android `filesDir/IslamicGuide`).
- Network is used only for user-configured AI providers, optional content downloads, and optional
  external MCP servers. There is no telemetry or account system.
- API keys and the MCP token live in the OS keyring / Android Keystore-backed storage, never in the
  database, logs, or backups. AI writes need approval; deletes always need approval.
- The local server binds `127.0.0.1` only and is off by default. See `SECURITY.md`.

## Repository layout

| Path | Contents |
|---|---|
| `internal/platform`, `internal/kernel`, `internal/features`, `internal/app`, `internal/shell` | Go backend (one-way layers, feature-first) |
| `frontend/src/features`, `frontend/src/shell`, `frontend/src/lib` | Svelte 5 UI, shell, API client, UI kit, i18n |
| `packs/`, `tools/packs`, `internal/content` | Pinned content sources and bundled packs |
| `build/windows`, `build/linux`, `build/android` | Platform packaging, Android host (Gradle + Java), `androidtool` |
| `docs/` | Architecture, roadmap, parity log, content licensing, release checklist |
| `.github/workflows/` | CI checks, desktop packages, Android packages |

Start with `docs/README.md` for the full documentation index. Mobile navigation: drawer, compact top bar,
and bottom nav (হোম · কুরআন · নামাজ · AI · আরও); Android hardware back closes overlays/screens first.

## Contributing

See `CONTRIBUTING.md` and `AGENTS.md`. The golden rules include a hard 500-line cap per code file,
feature-first isolation, strict layer imports, no Wails outside the edge, and no bulk content in code.

## License

Code: MIT (see `LICENSE`). Fonts: SIL OFL 1.1. Content packs and third-party dependencies keep their own
licenses; see `THIRD_PARTY_NOTICES.md` and `docs/CONTENT.md`.
