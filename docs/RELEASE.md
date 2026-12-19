# Islamic Guide — Release Checklist

Version: **0.1.0** · App ID: `com.islamicguide.app`

## Pre-flight

- [ ] `go test -count=1 ./internal/... ./tools/...` passes (plain build; LIKE search fallback).
- [ ] `go test -tags sqlite_fts5 -count=1 ./internal/... ./tools/...` passes (FTS5 search).
- [ ] `go vet ./...` clean.
- [ ] `task check:filelen` passes (no code file > 500 lines).
- [ ] `task check:versions` passes across Go, build config, Windows info, Linux nfpm, Android Gradle, npm.
- [ ] `cd frontend && npm run check && npm run build` passes.
- [ ] Wails bindings regenerated (`wails3 generate bindings -clean=true -ts -i ./internal/shell/services`).
- [ ] No secrets (`opencode.json`, `.env`, keys, keystores) tracked; `git status` clean.
- [ ] Light + dark visual pass at 390×844 and 1360×860.

## Security

- [ ] Local server binds 127.0.0.1 only; `/mcp` rejects missing/wrong bearer token (401).
- [ ] MCP read-only mode filters write/delete tools; token rotation invalidates old token.
- [ ] AI write tools require approval; delete tools always require approval; audit/undo verified.
- [ ] Backup zip excludes secrets/settings with secret-like keys; restore rejects corrupt, oversized,
      zip-bomb, symlink and newer-schema archives.
- [ ] Content importer verifies checksum + minAppVersion + table allowlist in an isolated temp data dir.
- [ ] CSP present in `frontend/index.html` (self scripts/styles/fonts, `object-src 'none'`).
- [ ] No hardcoded Bangla strings outside `frontend/src/lib/i18n/bn/`; no raw hex outside tokens.css.

## Windows

- [ ] `wails3 task windows:build` → `bin/islamic-guide.exe` (single file, embedded UI, `-H windowsgui`).
- [ ] `wails3 task windows:package` → `bin/islamic-guide-amd64-installer.exe` (NSIS per-user).
- [ ] Portable `.exe` smoke-tested with an isolated `ISLAMIC_GUIDE_DATA_DIR`.
- [ ] SHA-256 checksums written to `bin/SHA256SUMS.txt`.

## Linux

- [ ] CI `desktop-packages.yml` builds `bin/islamic-guide`, `.deb`, `.AppImage` on ubuntu-22.04 (GTK3/WebKit2GTK 4.1).
- [ ] `/health` smoke test passes in CI; checksums uploaded.

## Android

- [ ] Built on a machine with JDK 21 + SDK 35 + NDK 26.3+: `wails3 task android:package:fat` / `bundle:fat`.
- [ ] Emulator QC: launch, navigation, back handling, notifications, backup/restore, MCP unavailable state.
- [ ] `apksigner verify` + `aapt2 dump badging`; SHA-256 recorded.

## Tag

- [ ] `CHANGELOG.md` updated; tag `v0.1.0`; GitHub release with artifacts + checksums.
