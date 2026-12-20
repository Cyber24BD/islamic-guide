# Changelog

All notable changes to Islamic Guide (**ইসলামিক সহায়িকা**) are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and the project uses
[Semantic Versioning](https://semver.org/).

## [Unreleased]

### Fixed

- **Content & Storage install state** — clicking a pack's Install button now shows the downloading state
  (spinner, percent, progress bar) only on that pack card; other available pack buttons stay labelled
  “ইনস্টল” and are merely disabled while an operation runs. The progress banner shows the pack title and
  stage updates (10% → 70% → 88% → 100%), optional-pack imports emit staged `content:progress` events, and
  failed installs clear their busy/progress state cleanly.

### Added

- **Open-source release preparation** — project relicensed under the **PolyForm Noncommercial License
  1.0.0** (copyright © 2026 Abid Shahriar Sakib; free for personal, educational, research, charitable and
  other non-commercial use, commercial use requires written permission). Added a polished project
  homepage README with download buttons, badges, fresh demo screenshots and build instructions; curated
  release artifacts in `bin/` (Windows portable EXE, NSIS installer, Android APK/AAB, SHA-256 checksums)
  are now intentionally tracked for direct downloads; hardened `.gitignore` while keeping `opencode.json`,
  `.env`, fallback secrets, databases and keystores ignored; added Dependabot, issue/PR templates,
  read-only CI permissions and a basic pre-publication security audit (`docs/SECURITY_AUDIT.md`).
- **Advanced per-surah information (all 114 surahs)** — new bundled `quran-surah-info` pack with a
  detailed Bangla introduction for every surah: revelation context, reason/occasion (with dispute caution
  where relevant), audience, central theme, key topics, stories, ayah-range highlights, lessons, scholarly
  notes and sajdah ayah. New `quran.surahInfo` screen and a preview card on the surah reader, plus the
  `quran_get_surah_info` AI/MCP read tool and `QuranService.GetSurahInfo` Wails method.
- **Hadith reader redesign** — paragraph-aware Arabic and Bangla text (`splitParagraphs`) with comfortable
  line-height and paragraph gaps; inline Quranic Arabic phrases/duas inside Bangla are isolated in the
  Arabic font; formatted reference and grade chips instead of plain footer text; Bangla grade labels; a
  dedicated reader bar with bookmark/copy/share/settings; reading settings sheet (Arabic/Bangla font sizes,
  show/hide sections, persisted); previous/next hadith navigation; metadata card; redesigned collection
  cards, search/bookmark cards with excerpt previews and styled reference chips; Hadith home now reloads
  after content changes and links to Content & Storage for optional collections.
- **Hadith content packs** — verified free/open Arabic+Bangla editions from pinned
  `fawazahmed0/hadith-api@df57907` (Unlicense): optional embedded packs `hadith-abudawud` (5,274),
  `hadith-tirmidhi` (3,998), `hadith-nasai` (5,765), `hadith-ibnmajah` (4,343), `hadith-malik` (1,858),
  alongside existing Bukhari/Muslim/Nawawi. Bangla book titles for all 240 sections mapped in
  `packs/hadith-books-bn.json`; new sources pinned with SHA-256 in `packs/sources.json`; content and
  third-party notices updated.

- **Quran listening** — stream full-surah recitations from a curated 15-reciter catalog (Al Quran Cloud and
  mp3quran.net free public CDNs), persistent global mini-player (seek, compact volume/mute, 0.75–1.5× speed,
  repeat one/all, next/previous surah), per-surah offline download cache served same-origin, download
  progress events, Bangla Listen screen + reciter picker, Quran home banner and reader "listen" button, plus
  browser-preview mock parity. Roadmap for video and next audio phases: `docs/AUDIO_VIDEO_PLAN.md`.
- **Quran khatm tracker** — reading and listening counted separately; automatic surah-complete marking
  (reader end-of-surah visibility / mini-player surah end); 114-surah cycles; permanent lifetime khatm
  completions; editable monthly goals for reading and listening + khatm target duration days; this/previous
  month, this/previous year, selected-year monthly bar chart, lifetime totals and recent history; visual
  progress card on Home; `quran.tracker` screen with modal goal settings sheet; event-driven toast on
  khatm completion; mock preview parity.
- **Shell** — runtime event bus now forwards events to the WebView (`wireBus`), and the asset handler serves
  cached Quran audio under `/media/quran-audio/` with Range support.

## [0.1.0] — 2026-12-20

First release. One Go + Wails v3 + Svelte 5 codebase for Windows, Linux, and Android; Bangla-first UI,
local-first data, optional grounded AI.

### Added

- **Quran** — Uthmani Hafs reader (ar), Muhiuddin Khan and Zohurul Hoque Bangla translations, surah
  metadata, reader navigation, bookmarks, last-read resume, full-text search.
- **Prayer times & Qibla** — pure-Go calculation (IFB default; MWL, Umm al-Qura, Karachi, ISNA, Egyptian,
  custom; high-latitude rules), 64 Bangladesh districts + 28 cities, monthly view, Qibla bearing with
  compass sensor hook on Android and manual fallback.
- **Hadith** — Sahih al-Bukhari, Sahih Muslim, and Forty Hadith of an-Nawawi (Arabic + Bangla), books,
  reader, search, bookmarks.
- **Duas & Adhkar** — 40+ duas across 9 categories with Arabic, transliteration, Bangla meaning, search,
  bookmarks.
- **Tasbih** — digital counter with presets, haptics hook, and session history.
- **Worship tracker** — namaz, sunnah, qaza, and custom habits with daily/monthly views.
- **Daily ayah / hadith** — rotating daily content with archive.
- **Journal** — private notes with FTS5 search.
- **Calendar** — Hijri + revised Bangla calendar with event markers.
- **Home dashboard & global search** — prayer summary, daily cards, cross-feature search and command
  palette.
- **AI assistant** — OpenAI-compatible provider (optional KeyRoute preset), streaming chat, grounded
  Bangla system prompt with 16-case contract, tool loop over app features, write approvals, delete
  approval-gated, audit log with undo snapshots.
- **MCP & local server** — optional `127.0.0.1:11437` server with bearer-protected Streamable HTTP `/mcp`,
  read-only filter, rate limit, token rotation; external MCP clients (stdio + HTTP).
- **Backup & restore** — validated zip snapshots with checksum, retention, scheduled auto-backup,
  pre-restore safety backup, atomic DB swap; SAF picker bridge on Android.
- **Settings & content** — profile/location, prayer method, themes (light/dark/system), content pack
  management, storage stats, compact.
- **Platforms** — Windows portable `.exe` + per-user NSIS installer + `SHA256SUMS.txt`; Linux binary,
  `.deb`, and AppImage recipes built in CI (`desktop-packages.yml`); Android host (Gradle, Java 11, minSdk
  26 / targetSdk 35, x86_64/arm64) with origin-scoped bridge, system events, compass, notifications,
  foreground-service bridge, widgets snapshot/prep, built via `androidtool` and verified on an Android 15
  x86_64 emulator; Android CI workflow (`android.yml`) builds debug APK, release fat APK and AAB.

### Known limitations

- Linux packages have not been built on this Windows development host; `.github/workflows/desktop-packages.yml`
  builds and smoke-tests them on CI.
- On Android, Keystore secret round-trip, SAF restore UI, background notifications, compass sensor,
  tasbih haptics, and widget launchers are implemented but still need on-device verification.
- The fat release APK (`bin/islamic-guide.apk`) and AAB (`bin/islamic-guide.aab`) were built locally and
  verified with `aapt2`/`apksigner`, but signed with the debug-keystore fallback. Provide
  `ANDROID_KEYSTORE_FILE` + password/alias env vars (or the `ANDROID_KEYSTORE_*` CI secrets) for a
  Play-ready signature. The Android CI workflow has not yet been exercised on a runner.
- Widgets (desktop + Android home-screen), audio, cloud sync, dual language, and expanded content packs
  are planned for the later wave (M25).
