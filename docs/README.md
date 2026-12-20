# Islamic Guide — Documentation

**ইসলামিক সহায়িকা** — a local-first Islamic guidance app for Windows, Linux, and Android (APK) with AI support, built from one Go + Svelte codebase (the same architecture as Persona).

> **Status:** v0.1.0 feature-complete across backend and frontend; Windows packaging built locally, Linux and Android packages build in CI (`.github/workflows/desktop-packages.yml`, `android.yml`), Android debug host verified on an emulator. Release tag/publish and remaining QA (M24) are in progress — see [ROADMAP.md](ROADMAP.md) and [PROGRESS.md](PROGRESS.md).

| Document | What it covers |
|---|---|
| [CROSS_PLATFORM.md](CROSS_PLATFORM.md) | How one codebase ships on Windows, Linux, and Android; platform contract; build, packaging, release, security, parity matrix |
| [BACKEND.md](BACKEND.md) | Shared Go backend: module system, SQLite data layer, content packs & large-corpus handling, AI engine & grounding rules, MCP, scheduler, backup, events |
| [FRONTEND.md](FRONTEND.md) | Shared Svelte 5 UI: shell & navigation, screens, state, component kit, reader experience, typography, Bangla-first i18n, colors & design system |
| [STRUCTURE.md](STRUCTURE.md) | Complete repository file/folder plan, runtime data layout, naming and ownership rules |
| [ROADMAP.md](ROADMAP.md) | **Master working checklist:** every milestone M0–M25 with tasks, done gates, and dependencies — tick as we go |
| [ARCHITECTURE.md](ARCHITECTURE.md), [ANDROID.md](ANDROID.md), [DESIGN.md](DESIGN.md), [PROGRESS.md](PROGRESS.md), [RELEASE.md](RELEASE.md), [PERFORMANCE.md](PERFORMANCE.md), [QA_REVIEW.md](QA_REVIEW.md), [KNOWN_ISSUES.md](KNOWN_ISSUES.md) | Module tables, Android parity log, visual tokens, milestone log, release checklist, performance baseline, QA/accessibility/security review, known issues |

## Confirmed at a glance

- **Name:** Islamic Guide · **Bangla display name:** ইসলামিক সহায়িকা · **App ID:** `com.islamicguide.app`
- **Platforms:** Windows (portable `.exe` + NSIS installer), Linux (binary, `.deb`, AppImage), Android (APK, optional AAB)
- **Stack:** Go 1.26 · Wails v3 · SQLite (CGO, FTS5) · Svelte 5 · TypeScript · Vite 8 · Tailwind CSS v4
- **v0.1 modules:** Quran reader + search · Prayer times + Qibla · Duas & Adhkar · AI assistant · Hadith library · Tasbih · Worship tracker (namaz/sunnah/qaza + habits) · Journal · Calendar · Daily ayah/hadith · Backup
- **Local-first:** everything in one local SQLite database; network only for user-configured AI providers, optional content downloads, and optional later sync
- **Language:** Bangla-only UI in v1 (dual language later) · **UI font:** Baloo Da 2 · **Arabic font:** Noto Naskh Arabic
- **Design:** Emerald + gold + cream · light + dark themes (system default) · modern minimal with subtle Islamic geometry
- **Widgets (every device, later wave):** Windows + Linux desktop widget windows (shared) and Android home-screen AppWidgets reading Go-precomputed snapshots; final widget kinds chosen later — architecture in `CROSS_PLATFORM.md` §6.1, `BACKEND.md` §3.6, `FRONTEND.md` §11
- **Code rule:** feature-first isolated folders, strict layer/import matrix, hard **500-line cap per code file** (`STRUCTURE.md` §1 R1, enforced by `tools/checks/filelen`)
