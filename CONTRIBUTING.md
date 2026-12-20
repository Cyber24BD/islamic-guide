# Contributing to Islamic Guide

Thanks for your interest in **ইসলামিক সহায়িকা** (Islamic Guide). The project is a single Go + Wails v3 +
Svelte 5 codebase targeting Windows, Linux, and Android.

Before changing code, read `AGENTS.md`, `docs/ARCHITECTURE.md`, and `docs/STRUCTURE.md`. The architecture
rules are enforced, not advisory.

## Ground rules

1. **500-line cap (R1)** — no `*.go`, `*.svelte`, `*.ts`, `*.js`, `*.css`, `*.html`, `*.sql`, `*.java`,
   `*.kt`, or `*.gradle` file may exceed 500 physical lines. Split by responsibility.
2. **Feature-first isolation (R2)** — backend `internal/features/<name>`, frontend
   `frontend/src/features/<name>`; features own their tables, service, tools, screens, and i18n.
3. **One-way layers (R3)** — `platform → kernel → engines → features → app → shell → main`. Features never
   import each other; connect through `internal/kernel/ports` and adapters in `internal/app`.
4. **No Wails outside the edge (R4)** — only `internal/shell/**`, platform Android stubs, and entry files
   import Wails.
5. **Frontend imports (R5)** — `lib/ui` is presentational only; cross-feature imports go through a
   feature's `index.ts`; the shell uses `registry.ts`.
6. **Data is not code (R6)** — bulk scripture lives in content packs (`packs/`, `internal/content/`).
7. **One responsibility per file (R7)** — split before 350 lines.
8. **No comments in new code** unless they explain a non-obvious invariant; match neighbouring style.

## Setup

Prerequisites: Go 1.26+, Node 22+, npm, MinGW-w64 gcc (Windows) or build-essential (Linux), Wails v3 CLI
(`go install github.com/wailsapp/wails/v3/cmd/wails3@v3.0.0`), and for Android JDK 21 + Android SDK 35 +
NDK 26.3+. Linux also needs GTK3 and WebKit2GTK 4.1 development packages.

```bash
cd frontend && npm ci && cd ..
go run ./build/android/scripts/androidtool check-deps   # Android only
```

## Everyday checks

```bash
task check:filelen
task check:versions
go test -count=1 ./internal/... ./tools/...
go test -tags sqlite_fts5 -count=1 ./internal/... ./tools/...
go vet ./...
cd frontend && npm run check && npm run build && npm test
```

`task test` runs the full required check set. Tests must use `t.TempDir()` and never touch the real
`%APPDATA%\IslamicGuide` data directory; manual runs should set `ISLAMIC_GUIDE_DATA_DIR` to a scratch dir.

## Builds

```bash
wails3 task windows:build && wails3 task windows:package   # Windows
wails3 task linux:package                                  # Linux
wails3 task android:build                                  # debug APK inputs (compile)
wails3 task android:package:fat                            # arm64 + x86_64 release APK
wails3 task android:run                                    # emulator build + install + launch
```

Regenerate frontend bindings after changing Wails services/models:

```bash
wails3 generate bindings -clean=true -ts -i ./internal/shell/services
```

## Pull requests

- Keep changes scoped; update the relevant docs (`docs/ROADMAP.md` checkboxes, `docs/PROGRESS.md`,
  `docs/CROSS_PLATFORM.md` §9 parity matrix, feature docs) in the same change.
- Add or update tests for behaviour changes; include the exact commands you ran and their results.
- Do not commit development build outputs (`frontend/dist/`, `frontend/bindings/`, `jniLibs/`, local
  keystores, `.env`, or `opencode.json`). The curated release artifacts in `bin/`
  (`islamic-guide.exe`, `islamic-guide-amd64-installer.exe`, `islamic-guide.apk`, `islamic-guide.aab`,
  and `SHA256SUMS*.txt`) are intentionally committed so anyone can download them directly from GitHub;
  update them only in a dedicated release commit, together with their checksums and release notes.
- Commit messages follow `type(scope): summary` (e.g. `fix(android): …`, `feat(prayer): …`).
- Translations: Bangla UI strings live only in `frontend/src/lib/i18n/bn/`; content licensing must be
  recorded in `docs/CONTENT.md` before any new pack ships.

## License of contributions

The project is released under the **PolyForm Noncommercial License 1.0.0** (copyright © 2026 Abid
Shahriar Sakib). By submitting a pull request or patch you confirm that you wrote the contribution or
have the right to submit it, and you agree that it is provided under the same project license. Commercial
use requires separate written permission from the maintainer.

## Reporting issues

Include app version, platform, steps to reproduce, expected vs actual behaviour, and logs with secrets
removed. Security issues follow `SECURITY.md`.
