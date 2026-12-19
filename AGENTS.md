# Agent Guide — Islamic Guide

Quick orientation for human and AI contributors. Read `docs/ARCHITECTURE.md` and `docs/STRUCTURE.md`
before changing code.

## Golden rules (R1–R7)

1. **R1 — 500-line hard cap.** No `*.go`, `*.svelte`, `*.ts`, `*.js`, `*.css`, `*.html`, `*.sql`, `*.java`,
   `*.kt`, `*.gradle` file may exceed 500 physical lines (soft budget 350). `task check:filelen` enforces it.
   Split by responsibility; never minify or cram lines.
2. **R2 — Feature-first isolation.** Backend: `internal/features/<name>`, frontend:
   `frontend/src/features/<name>`, same name, own tables/migrations/service/tools/screens/i18n.
3. **R3 — One-way layers.** `platform → kernel → engines → features → app → shell → main`. Features never
   import each other; use `internal/kernel/ports` + adapters in `internal/app`.
4. **R4 — No Wails outside the edge.** Only `internal/shell/**`, platform Android stubs, and entry files
   import Wails. Features, kernel, and engines are plain Go.
5. **R5 — Frontend imports.** `lib/ui` is presentational only; features use `lib/*` and their own files;
   cross-feature imports only through a feature's `index.ts`; shell imports features via `registry.ts`.
6. **R6 — Data is not code.** Bulk scripture lives in content packs (`packs/`, `internal/content/bundled`),
   never in Go/TS/SQL source.
7. **R7 — One responsibility per file.** File names say what they hold; split before 350 lines.

## Security rules

- Secrets only via `internal/kernel/secrets` (keyring → `secrets.fallback`, 0600). DB stores `key_ref` only.
- Local server binds `127.0.0.1`; disabled on Android; `/mcp` always requires bearer auth.
- All tool args validated against strict JSON Schema; AI writes need approval, deletes always need approval.
- SQL is parameterized; dynamic identifiers are code constants only.
- Content zips and backup archives are untrusted input: verify manifest, checksum, limits, no symlinks.
- Never log secrets, API keys, tokens, or full AI payloads. CSP lives in `frontend/index.html`.

## Platform behavior map

| Concern | Windows / Linux | Android |
|---|---|---|
| Data dir | `%APPDATA%\IslamicGuide` / XDG | `filesDir/IslamicGuide` (`ISLAMIC_GUIDE_DATA_DIR` overrides) |
| Secrets | go-keyring + fallback | Keystore-backed + fallback |
| Local server/MCP server | 127.0.0.1:11437 | disabled; UI hides URL/token |
| Shell | sidebar + AI drawer | drawer + bottom nav (হোম · কুরআন · নামাজ · AI · আরও) + full-screen AI |
| Temp/staging | `<dataDir>/islamic-guide-backup-*` | same (never `os.TempDir()`) |

## Commands

```bash
# checks
go test -count=1 ./internal/... ./tools/...
go test -tags sqlite_fts5 -count=1 ./internal/... ./tools/...
go vet ./...
task check:filelen
task check:versions
cd frontend && npm run check && npm run build

# bindings (after Go service/model changes)
wails3 generate bindings -clean=true -ts -i ./internal/shell/services

# desktop builds
wails3 task windows:build
wails3 task windows:package
wails3 task dev
```

## Isolated testing

Never run tests against the real `%APPDATA%\IslamicGuide`. Tests use `t.TempDir()`; manual smoke runs set
`ISLAMIC_GUIDE_DATA_DIR` to a temporary directory. Frontend visual checks use Vite preview with the
in-browser mock backend at `http://127.0.0.1:9247`.
