# Open-Source Publication — Basic Security Audit

Date: **2026-12-21** · Project: **Islamic Guide / ইসলামিক সহায়িকা** · Maintainer: **Abid Shahriar Sakib**
License: **PolyForm Noncommercial License 1.0.0**

This is a basic pre-publication audit, not a formal penetration test. It focuses on repository hygiene,
accidental secret exposure, release artifacts, CI permissions, and the security controls that matter for a
local-first desktop/Android app.

## Scope and checks performed

| Area | Check | Result |
|---|---|---|
| Repository secrets | Scanned all tracked text files for API-key/token/private-key patterns, local Windows user paths, and email addresses | ✅ No production secrets tracked. The only `sk-…` hit is the synthetic fixture `sk-super-secret-value` in `internal/app/ai_test.go` |
| Local tooling config | Checked `opencode.json` (contains a local API key on the maintainer machine) | ✅ Ignored by `.gitignore`; never present in git history. Key value was not logged or copied into this audit |
| Ignored files | Checked `.env*`, `secrets.fallback`, `*.db`, `*.keystore`, `*.jks`, `*.p12`, `local.properties`, `opencode*` | ✅ Covered by `.gitignore` |
| Git history | Searched history for `opencode.json`, `.env`, keystores, fallback files, and `apiKey` additions | ✅ No secret/config files ever committed; `apiKey` additions were code/model fields and test fixtures only |
| Release artifacts | Inspected `bin/` and `.gitignore` exceptions | ✅ Curated binaries are intentionally tracked for direct download; they are rebuilt from current source and checksummed |
| CI permissions | Reviewed `.github/workflows/checks.yml`, `desktop-packages.yml`, `android.yml` | ✅ `checks.yml` now declares `permissions: contents: read`; release workflows already did. Added frontend tests to CI |
| Supply chain | Added Dependabot for Go modules, npm, and GitHub Actions | ✅ Weekly update PRs configured in `.github/dependabot.yml` |
| Community intake | Added issue templates for bugs, features, and content corrections, plus a PR checklist | ✅ Templates warn reporters not to include secrets or personal data |
| Local server & MCP | Confirmed loopback-only binding, bearer auth, read-only filtering, constant-time token compare, rate limiting, token rotation | ✅ Covered by existing tests (`internal/server`, `internal/mcp`) |
| Secrets storage | Confirmed AI keys and MCP token use `internal/kernel/secrets`; DB stores `key_ref` only; backups strip secret-like settings | ✅ Covered by tests (`internal/kernel/secrets`, `internal/app`, `internal/features/backup`) |
| AI safety | Write tools require approval; delete tools always require approval; audit/undo snapshots recorded | ✅ Covered by AI guard/app tests |
| Input & archive safety | Strict JSON Schema for tools, parameterized SQL, DOMPurify + CSP in `frontend/index.html`; content/backup archives verify manifest, checksum, limits, traversal, symlinks | ✅ Covered by tests and documented in `SECURITY.md` |
| Android host | WebView origin-scoped bridge and allowlisted navigation; local server disabled on Android | ✅ Implemented and documented; on-device checks listed in `docs/ANDROID.md` |

## Changes made for publication

1. **`.gitignore` hardened and release artifacts un-ignored** — ignored local config/secrets/databases
   and explicitly allowed only the curated files in `bin/` (`islamic-guide.exe`, installer, APK, AAB,
   and `SHA256SUMS*.txt`). `opencode.json` remains ignored and was not committed.
2. **Release binaries rebuilt** from current source (including all 114 surah information pages) and
   checksummed; sizes and SHA-256 digests are recorded in `docs/RELEASE.md` and `docs/ANDROID.md`.
3. **CI hardening** — added read-only `permissions` to `checks.yml` and a frontend test step; added
   Dependabot and issue/PR templates.
4. **License and ownership updated** — project code and original content are now under the PolyForm
   Noncommercial License 1.0.0, copyright © 2026 Abid Shahriar Sakib. Third-party dependencies, fonts,
   and content packs retain their own licenses (see `THIRD_PARTY_NOTICES.md` and `docs/CONTENT.md`).
5. **Documentation refreshed** — root `README.md`, `docs/README.md`, `SECURITY.md`, `CONTRIBUTING.md`,
   and `docs/RELEASE.md`.

## Residual risks / follow-ups (not blockers for publishing)

- **Android release signing**: published APK/AAB are signed with the Android debug keystore for user
  sideloading/testing. Use a real release keystore (`ANDROID_KEYSTORE_*` or CI secrets) before Play Store
  distribution. This is documented in the README download notes.
- **Windows code signing**: Windows EXE/installer are unsigned; SmartScreen may warn until signed with an
  Authenticode certificate.
- **GitHub Actions pinning**: workflows reference trusted actions by major version tags. Dependabot keeps
  them updated; SHA-pinning can be added later for stricter supply-chain control.
- **Local Linux build**: Linux artifacts are not bundled in `bin/`; build locally or via the CI workflow.
- **Local API key rotation**: `opencode.json` on the maintainer machine is ignored and untracked. If that
  key was ever shared or committed elsewhere, rotate it with the provider.

No production secret or credential was found in git-tracked files or history during this audit.
