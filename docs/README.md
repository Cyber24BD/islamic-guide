# Islamic Guide — Documentation

**ইসলামিক সহায়িকা** is a local-first Islamic guidance app for Windows, Linux, and Android (APK), built
from one Go + Wails v3 + Svelte 5 codebase with a Bangla-first UI.

> **Status:** v0.1.0 feature-complete across backend and frontend. Windows portable EXE, NSIS installer,
> and Android fat release APK/AAB are built and published in [`../bin/`](../bin/); Linux packages build
> locally or through the CI workflow (`.github/workflows/desktop-packages.yml`). See
> [`ROADMAP.md`](ROADMAP.md), [`PROGRESS.md`](PROGRESS.md), and [`RELEASE.md`](RELEASE.md).

**Project owner & license:** Copyright © 2026 **Abid Shahriar Sakib**. Released under the
**PolyForm Noncommercial License 1.0.0** — free for personal, educational, research, charitable, and
other non-commercial use; commercial use requires written permission. See [`../LICENSE`](../LICENSE).

| Document | What it covers |
|---|---|
| [`../README.md`](../README.md) | Project homepage, download buttons, screenshots, quick start, and contribution entry points |
| [`CROSS_PLATFORM.md`](CROSS_PLATFORM.md) | How one codebase ships on Windows, Linux, and Android; platform contract; build, packaging, release, security, parity matrix |
| [`BACKEND.md`](BACKEND.md) | Shared Go backend: module system, SQLite data layer, content packs and large-corpus handling, AI engine and grounding rules, MCP, scheduler, backup, events |
| [`FRONTEND.md`](FRONTEND.md) | Shared Svelte 5 UI: shell and navigation, screens, state, component kit, reader experience, typography, Bangla-first i18n, colors and design system |
| [`STRUCTURE.md`](STRUCTURE.md) | Complete repository file/folder plan, runtime data layout, naming and ownership rules |
| [`ROADMAP.md`](ROADMAP.md) | Master working checklist: milestones M0–M25 with tasks, done gates, and dependencies |
| [`ARCHITECTURE.md`](ARCHITECTURE.md) | Module tables, IPC surface, AI tools, restore lifecycle |
| [`CONTENT.md`](CONTENT.md) | Content pack catalogue, verified sources, licenses, and attribution |
| [`SECURITY_AUDIT.md`](SECURITY_AUDIT.md) | Pre-publication security and repository-hygiene audit |
| [`ANDROID.md`](ANDROID.md) | Android parity log, packaging, emulator verification, remaining device checks |
| [`RELEASE.md`](RELEASE.md) | Release checklist, artifact digests, signing notes, and CI workflow |
| [`DESIGN.md`](DESIGN.md) | Visual tokens, colors, typography, and component rules |
| [`PROGRESS.md`](PROGRESS.md) | Milestone log |
| [`PERFORMANCE.md`](PERFORMANCE.md) | Startup, search, and storage baseline measurements |
| [`QA_REVIEW.md`](QA_REVIEW.md) | Accessibility, security, and visual QA evidence |
| [`KNOWN_ISSUES.md`](KNOWN_ISSUES.md) | Known limitations and follow-up work |
| [`AUDIO_VIDEO_PLAN.md`](AUDIO_VIDEO_PLAN.md) | Quran audio and video roadmap |
| [`GROUNDING.md`](GROUNDING.md) | Grounding cases and citation expectations for AI answers |

## At a glance

- **Name:** Islamic Guide · **Bangla display name:** ইসলামিক সহায়িকা · **App ID:** `com.islamicguide.app`
- **Version:** 0.1.0
- **Platforms:** Windows (portable `.exe` + NSIS installer), Linux (binary, `.deb`, AppImage), Android (APK, AAB)
- **Stack:** Go 1.26 · Wails v3 · SQLite (CGO, FTS5) · Svelte 5 · TypeScript · Vite 8 · Tailwind CSS v4
- **Modules:** Qur'an reader + advanced surah info + search + listening + khatm tracker · Prayer times & Qibla · Hadith library (8 collections) · Duas & Adhkar · Tasbih · Worship tracker · Journal · Calendar · Daily ayah/hadith · Backup & restore · Content & Storage · optional AI assistant · optional local MCP server
- **Local-first:** everything in one local SQLite database; network only for user-configured AI providers, optional content downloads, and optional external MCP servers. No telemetry or accounts.
- **Language:** Bangla-first UI · **UI font:** Baloo Da 2 · **Arabic font:** Noto Naskh Arabic
- **Design:** Emerald + gold + cream · light and dark themes (system default)
- **Code rules:** feature-first isolated folders, strict layer/import matrix, hard **500-line cap per code file** (`STRUCTURE.md` §1 R1, enforced by `tools/checks/filelen`)
