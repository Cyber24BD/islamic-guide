<div align="center">
  <img src="build/icons/appicon-256.png" width="110" alt="Islamic Guide app icon" />
  <h1>ইসলামিক সহায়িকা · Islamic Guide</h1>
  <p><strong>একটি লোকাল-ফার্স্ট, বাংলা-প্রথম ইসলামিক গাইড অ্যাপ — Windows, Linux ও Android-এর জন্য।</strong></p>
  <p>Qur'an, prayer times &amp; Qibla, Hadith, Duas, Tasbih, Worship tracker, Journal, Hijri calendar, and optional grounded AI — all in one private, offline-capable app built with Go + Wails v3 + Svelte 5.</p>

  ![Version](https://img.shields.io/badge/version-0.1.0-0b6e4f?style=flat-square)
  ![License](https://img.shields.io/badge/license-PolyForm%20Noncommercial%201.0.0-b48a3c?style=flat-square)
  ![Platforms](https://img.shields.io/badge/platforms-Windows%20%7C%20Linux%20%7C%20Android-0b6e4f?style=flat-square)
  ![Stack](https://img.shields.io/badge/stack-Go%20%C2%B7%20Wails%20v3%20%C2%B7%20Svelte%205-3f6b5c?style=flat-square)
  ![Privacy](https://img.shields.io/badge/local--first-no%20telemetry-0b6e4f?style=flat-square)
</div>

---

## ⬇️ Download

<p align="center">
  <a href="bin/islamic-guide.exe?raw=true"><img alt="Download Windows Portable EXE" src="https://img.shields.io/badge/Windows%20Portable-EXE-0b6e4f?style=for-the-badge&logo=windows&logoColor=white"></a>
  <a href="bin/islamic-guide-amd64-installer.exe?raw=true"><img alt="Download Windows Installer" src="https://img.shields.io/badge/Windows%20Installer-EXE-b48a3c?style=for-the-badge&logo=windows&logoColor=white"></a>
  <a href="bin/islamic-guide.apk?raw=true"><img alt="Download Android APK" src="https://img.shields.io/badge/Android-APK-3ddc84?style=for-the-badge&logo=android&logoColor=white"></a>
  <a href="bin/islamic-guide.aab?raw=true"><img alt="Download Android AAB" src="https://img.shields.io/badge/Android-AAB-0b6e4f?style=for-the-badge&logo=android&logoColor=white"></a>
</p>

| Platform | Download | Size | Notes |
|---|---|---|---|
| Windows 10+ (x64) | [`islamic-guide.exe`](bin/islamic-guide.exe?raw=true) | 40.5 MB | Portable single executable — no installation needed |
| Windows 10+ (x64) | [`islamic-guide-amd64-installer.exe`](bin/islamic-guide-amd64-installer.exe?raw=true) | 30.9 MB | Per-user installer (`%LOCALAPPDATA%\Programs\Islamic Guide`) |
| Android 8.0+ (API 26+) | [`islamic-guide.apk`](bin/islamic-guide.apk?raw=true) | 85.6 MB | Universal release APK (arm64-v8a + x86_64) for direct sideload |
| Android 8.0+ (API 26+) | [`islamic-guide.aab`](bin/islamic-guide.aab?raw=true) | 62.0 MB | Android App Bundle for Play Store / bundletool |
| Linux | Build from source | — | No prebuilt Linux binary is bundled yet; build locally or use the [`desktop-packages.yml`](.github/workflows/desktop-packages.yml) CI workflow |

**Checksums:** [`bin/SHA256SUMS.txt`](bin/SHA256SUMS.txt?raw=true) (Windows) · [`bin/SHA256SUMS-android.txt`](bin/SHA256SUMS-android.txt?raw=true) (Android) — verify before installing:

```bash
# Linux / macOS
sha256sum -c SHA256SUMS.txt
# Windows PowerShell
Get-FileHash .\islamic-guide.exe -Algorithm SHA256
```

> **Signing notes:** the Windows binaries are unsigned (SmartScreen may show a warning); the Android
> APK/AAB here are signed with the Android debug keystore for easy sideloading and are not Play Store
> ready. Build from source or use CI with your own release keystore for production distribution.

---

## 📸 Screenshots

| Home dashboard | Qur'an · advanced surah info | Hadith reader |
|---|---|---|
| ![Home dashboard](docs/screenshots/home-desktop-light.png) | ![Surah info](docs/screenshots/surah-info-desktop-light.png) | ![Hadith reader](docs/screenshots/hadith-desktop-light.png) |

*Fresh captures from the in-browser mock backend with demo data at 1360×900. More screenshots (mobile,
light/dark) live in [`docs/screenshots/`](docs/screenshots/).*

---

## ✨ Highlights

- **Qur'an, complete and offline** — Uthmani Hafs text, two Bangla translations (Muhiuddin Khan and
  Zohurul Hoque), full-text search, bookmarks, last-read resume, **detailed Bangla surah info for all 114
  surahs** (revelation context, reason/occasion, audience, themes, stories, ayah highlights, lessons and
  scholarly notes), khatm tracker with permanent history, and a curated 15-reciter audio player with
  streaming + per-surah offline cache.
- **Hadith library** — 8 collections with Arabic + Bangla: Bukhari bundled, plus Muslim, Nawawi,
  Abu Dawud, Tirmidhi, Nasa'i, Ibn Majah and Muwatta Malik available as one-click offline packs. Paragraph-
  aware reader, book search, bookmarks and prev/next navigation.
- **Prayer times & Qibla** — IFB default plus MWL, Umm al-Qura, Karachi, ISNA, Egyptian and custom
  methods; 64 Bangladesh districts + 28 cities; monthly timetable; Qibla bearing with Android compass hook.
- **Duas & Adhkar** — daily adhkar checklist, categories, Bangla meaning/transliteration, custom duas,
  search and bookmarks.
- **Worship & reflection** — tasbih counter with history; namaz/sunnah/qaza and habit tracker; private
  journal with FTS5 search; Hijri + revised Bangla calendar; daily ayah/hadith with archive.
- **Grounded AI assistant (optional)** — bring your own OpenAI-compatible provider (including a local
  KeyRoute preset); streaming Bangla answers grounded in your local library, read tools over app features,
  approval-gated writes and delete-approval audit trail with undo. No AI key is bundled.
- **Local MCP server (optional)** — `127.0.0.1:11437` bearer-protected Streamable HTTP MCP endpoint plus
  external MCP clients (stdio/HTTP), disabled on Android.
- **Backup & restore** — validated zip snapshots, scheduled auto-backup, checksum verification, safety
  backup before restore, and pack diff after restore.
- **Content & Storage** — bundled and optional offline content packs, per-pack install progress, storage
  stats and database compaction.

### Why local-first?

- **No account, no telemetry, no ads.** All data lives in one SQLite database under your app data folder
  (`%APPDATA%\IslamicGuide`, XDG data dir on Linux, or Android `filesDir/IslamicGuide`).
- **Offline by default.** Scripture, translations, hadith, duas and surah info ship as checksummed packs.
- **Network only when you choose it.** Optional AI provider calls, content downloads, and external MCP
  servers.
- **Secrets stay secret.** AI provider keys live in the OS keyring / Android Keystore-backed store (with a
  `0600` fallback file only when needed), never in the database, logs or backups. See
  [`SECURITY.md`](SECURITY.md).

---

## 🛠️ Build from source

**Prerequisites:** Go 1.26+, Node 22+, npm, Wails v3 CLI
(`go install github.com/wailsapp/wails/v3/cmd/wails3@v3.0.0`), MinGW-w64 gcc on Windows (or
`build-essential` on Linux), and GTK3 + WebKit2GTK 4.1 dev packages on Linux.

```bash
git clone https://github.com/Cyber24BD/islamic-guide.git
cd islamic-guide
cd frontend && npm ci && cd ..

# quality checks
go test -count=1 ./internal/... ./tools/...
go test -tags sqlite_fts5 -count=1 ./internal/... ./tools/...
go vet ./...
go run ./tools/checks/filelen -root .
go run ./tools/checks/versionsync -root .
cd frontend && npm run check && npm test && npm run build && cd ..

# Windows desktop packages
wails3 task windows:build       # bin/islamic-guide.exe
wails3 task windows:package     # + NSIS installer + SHA256SUMS.txt

# Linux packages (needs GTK3 / WebKit2GTK 4.1 toolchain)
task linux:package
```

Full documentation index: [`docs/README.md`](docs/README.md).

### Android

Extra prerequisites: JDK 21, Android SDK platform 35 + build-tools 35.0.0 + platform-tools, NDK 26.3+.
`androidtool` builds the frontend, cross-compiles `libwails.so` with the NDK, and drives the Gradle host.

```bash
go run ./build/android/scripts/androidtool check-deps
wails3 task android:package:fat                                    # release APK -> bin/
go run ./build/android/scripts/androidtool assemble \
  -variant release -type aab -app-name islamic-guide -bin-dir bin  # release AAB
```

Release signing uses `ANDROID_KEYSTORE_FILE`, `ANDROID_KEYSTORE_PASSWORD`, `ANDROID_KEY_ALIAS` and
`ANDROID_KEY_PASSWORD`; without them, release builds fall back to the debug keystore for testing. See
[`docs/ANDROID.md`](docs/ANDROID.md) for details.

### Rebuild content packs

```bash
# Windows: use a MinGW gcc on PATH
set CC=C:\mingw64\bin\gcc.exe
go run ./tools/packs -root . -only quran-surah-info
```

---

## 📁 Repository layout

| Path | Contents |
|---|---|
| `internal/platform`, `internal/kernel`, `internal/features`, `internal/app`, `internal/shell` | Go backend: one-way layers, feature-first modules, SQLite store, content engine, AI/MCP, shell adapters |
| `frontend/src/features`, `frontend/src/shell`, `frontend/src/lib` | Svelte 5 UI, shell, typed API client, UI kit, Bangla i18n |
| `packs/`, `tools/packs`, `internal/content` | Pinned content sources, pack builder, bundled/optional archives |
| `build/windows`, `build/linux`, `build/android` | Platform packaging, Android Gradle host, `androidtool` |
| `bin/` | Published release downloads (EXE, installer, APK, AAB) and SHA-256 checksums |
| `docs/` | Architecture, backend, frontend, content licensing, release, security audit, roadmap |
| `.github/` | CI checks, release workflows, Dependabot, issue templates |

**Golden rules:** hard 500-line cap per code file, feature-first isolation, strict one-way layers, no Wails
outside the edge, no bulk scripture in code, and Bangla UI strings only in `frontend/src/lib/i18n/bn/`.
See [`AGENTS.md`](AGENTS.md) and [`CONTRIBUTING.md`](CONTRIBUTING.md).

---

## 🤝 Contributing & issues

Contributions, bug reports, content corrections and feature ideas are welcome! Open an issue using the
templates, or send a pull request. Please do not post API keys, tokens, backups or personal data in
issues; report security problems privately as described in [`SECURITY.md`](SECURITY.md).

By contributing you agree that your contribution is provided under the project license below. Please
read [`CONTRIBUTING.md`](CONTRIBUTING.md) and [`CODE_OF_CONDUCT.md`](CODE_OF_CONDUCT.md) before starting.

---

## 📜 License

**Copyright © 2026 Abid Shahriar Sakib.** Released under the
**[PolyForm Noncommercial License 1.0.0](LICENSE)**.

- ✅ Free to use, copy, modify and share for **personal, educational, research, charitable and other
  non-commercial purposes**
- ✅ Free to contribute improvements and build on the project for non-commercial use
- ❌ **Commercial use is not permitted** without written permission from the copyright holder

This is a source-available, non-commercial license (not an OSI-approved open-source license). Third-party
fonts, libraries and content packs keep their own licenses — see [`THIRD_PARTY_NOTICES.md`](THIRD_PARTY_NOTICES.md)
and [`docs/CONTENT.md`](docs/CONTENT.md).

---

<div align="center">
  <sub>Built with ❤️ for the Bangla-speaking Ummah · <strong>ইসলামিক সহায়িকা</strong> · Maintained by Abid Shahriar Sakib</sub>
</div>
