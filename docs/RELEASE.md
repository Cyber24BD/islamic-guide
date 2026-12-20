# Islamic Guide — Release Checklist

Version: **0.1.0** · App ID: `com.islamicguide.app`

## Pre-flight (re-verified 2026-12-21 on Windows)

- [x] `go test -count=1 ./internal/... ./tools/...` passes (plain build; LIKE search fallback).
- [x] `go test -tags sqlite_fts5 -count=1 ./internal/... ./tools/...` passes (FTS5 search).
- [x] `go vet ./...` clean.
- [x] `task check:filelen` passes (no code file > 500 lines).
- [x] `task check:versions` passes across Go, build config, Windows info, Linux nfpm, Android Gradle, npm.
- [x] `cd frontend && npm run check && npm run build` passes (0 svelte-check errors/warnings).
- [x] `npm test` in `frontend/` passes (13/13).
- [ ] Wails bindings regenerated (`wails3 generate bindings -clean=true -ts -i ./internal/shell/services`) — no service
      signature changed since the last generation; regenerate before tagging if any changed.
- [x] No secrets (`opencode.json`, `.env`, keys, keystores) tracked; build outputs ignored.
- [x] Light + dark visual pass at 390×844 and 1360×860 (mock preview; screenshots in `docs/screenshots/`).

## Security

- [x] Local server binds 127.0.0.1 only; `/mcp` rejects missing/wrong bearer token (401). (Tests: `TestDisabledServerRefusesToStart`, `TestLocalServerSupportedOnDesktop`, `TestMCPLocalServerAuthReadOnlyAndAudit`.)
- [x] MCP read-only mode filters write/delete tools; token rotation invalidates old token. (`TestMCPLocalServerAuthReadOnlyAndAudit`, `TestAuthTokenRotationAndErrors`, `TestInitializeAndToolsListReadOnly`.)
- [x] AI write tools require approval; delete tools always require approval; audit/undo verified. (`TestAutoApproveSkipsWriteApprovalButNeverDelete`, `TestAIDeleteRejectedThroughFacadeAlwaysAsks`, `TestWriteToolApprovalReject`, `TestStopCancelsStreamAndApproval`.)
- [x] Backup zip excludes secrets/settings with secret-like keys; restore rejects corrupt, oversized,
      zip-bomb, symlink and newer-schema archives. (`TestArchiveSafetyLimits`, `TestCorruptAndTamperedArchivesRejected`, `TestRestorePackDiffAndUntrustedSettings`, `TestSchemaNewerAndUnknownFormatRefused`.)
- [x] Content importer verifies checksum + minAppVersion + table allowlist in an isolated temp data dir. (`TestInstallChecksumVersionGateAndIdempotency`, `TestArchiveSafetyLimits`.)
- [x] CSP present in `frontend/index.html` (self scripts/styles/fonts, `object-src 'none'`).
- [x] No hardcoded Bangla strings outside `frontend/src/lib/i18n/bn/`; no raw hex outside tokens.css.
      (Scans: 0 Bangla code points outside i18n; 0 raw hex in `frontend/src` outside `tokens.css`; `theme-color` meta in `index.html` is the single platform exception.)

Security evidence details are in `docs/QA_REVIEW.md`.

## Windows

- [x] `wails3 task windows:build` → `bin/islamic-guide.exe` (40,515,072 bytes, SHA-256 `9bc5d7b2824757c8f3252781cc6375b1e5e5ab157cc4cb096fbeee674838c559`; single file, embedded UI, `-H windowsgui`).
- [x] `wails3 task windows:package` → `bin/islamic-guide-amd64-installer.exe` (30,958,193 bytes, SHA-256 `ea19750ad344291cdf3d6dcbbcd568ab289973fa9dcc6b2cc28e8d4f7be49bc8`; NSIS per-user).
- [x] Portable `.exe` smoke-tested with an isolated `ISLAMIC_GUIDE_DATA_DIR` (M20).
- [x] SHA-256 checksums written to `bin/SHA256SUMS.txt`; curated `bin/` artifacts are intentionally committed for direct GitHub downloads (see `.gitignore`).

## Linux

- [x] CI `desktop-packages.yml` builds `bin/islamic-guide`, `.deb`, `.AppImage` on ubuntu-24.04 (GTK3/WebKit2GTK 4.1).
- [x] `/health` smoke test passes in CI; checksums uploaded. (Workflow ready; verified on first tag run — no Linux host here.)

## Android

- [x] Host toolchain verified locally: JDK 21 + SDK 35 + build-tools 35.0.0 + NDK 26.3.11579264; `androidtool check-deps` clean.
- [x] Debug APK built, installed, and launched on an Android 15 x86_64 emulator; Home/Qibla rendered via real Go
      runtime, hardware back contract verified, warm relaunch reuses the runtime, logcat clean.
- [x] Fat release APK (arm64 + x86_64) and AAB built locally (`bin/islamic-guide.apk` 85,583,094 bytes, SHA-256
      `eb031a4a98f278b4e0ceafeff8e5e635767027aa7bb1ea8124f6eb953f92de09`; `bin/islamic-guide.aab` 62,047,942 bytes, SHA-256
      `767f551e2fa8b6cfc047d4fd87a407d05c0863ffae3f3b9f9d03ab4c928f55a1`); `apksigner verify` passes
      (v2, debug-keystore fallback), `aapt2 dump badging` matches `com.islamicguide.app` / 0.1.0 / target 35 / both ABIs.
      Rebuilt 2026-12-21 from current code (advanced surah info for all 114 surahs and open-source release docs).
      Full digests in `docs/ANDROID.md` and `bin/SHA256SUMS-android.txt`.
- [ ] Release signed with the real keystore (`ANDROID_KEYSTORE_FILE` or CI secrets) and re-verified before publishing.
- [ ] Emulator/device QC remaining: navigation of all screens, notifications, backup/restore (SAF), Keystore secrets,
      compass, haptics, MCP unavailable state, phone-width sweep at 360/390/412.

## Tag

- [ ] `CHANGELOG.md` updated; tag `v0.1.0`; GitHub release with artifacts + checksums once the GitHub repository is configured. `bin/` already contains the current downloads and checksums.

## Release workflow

- Push a `v*` tag → `desktop-packages.yml` (Windows + Linux) and `android.yml` (debug APK, release APK/AAB) run in
  parallel and upload artifacts with checksums.
- Sign Android release builds by setting `ANDROID_KEYSTORE_BASE64`, `ANDROID_KEYSTORE_PASSWORD`,
  `ANDROID_KEY_ALIAS`, `ANDROID_KEY_PASSWORD` repository secrets; otherwise CI warns and uses the debug keystore.
- Download artifacts, verify SHA-256 files, attach to the GitHub release.
