# Security Policy — Islamic Guide

Islamic Guide is a **local-first** desktop and Android app. It has no hosted backend, no telemetry, and
no account system. Data stays in a local SQLite database under the user's data directory.

Copyright © 2026 Abid Shahriar Sakib. The project is released under the PolyForm Noncommercial License
1.0.0.

## Supported versions

| Version | Supported |
|---|---|
| 0.1.x | Yes |

## Reporting a vulnerability

Please report suspected vulnerabilities privately to the maintainers through the repository's security
advisory / private issue channel rather than opening a public issue. Include affected version, platform
(Windows / Linux / Android), reproduction steps, and impact. We aim to acknowledge reports within 72 hours
and to ship a fix or mitigation before public disclosure.

When reporting, **do not attach real API keys, bearer tokens, backups, or personal journal data**.

## Security model

- **Secrets**: AI provider keys and the local MCP token live in `internal/kernel/secrets` — OS keyring
  (Windows Credential Manager / Secret Service) with an encrypted-at-rest fallback file (`0600`) on
  desktop, and Android Keystore-backed `EncryptedSharedPreferences` with fallback on Android. The database
  stores only a `key_ref`; secrets are never written to settings, logs, backups, or AI prompts.
- **Local server & MCP**: binds `127.0.0.1:11437` only and is disabled on Android. `/mcp` always requires
  a bearer token; tokens are hashed/compared in constant time, rate-limited, and invalidated on rotation.
  Read-only mode filters write and delete tools.
- **AI tool approvals**: AI-initiated writes require explicit user approval; deletes always require
  approval. Every mutating call is audited with snapshots for undo.
- **Input handling**: all tool arguments are validated against strict JSON Schema; SQL is parameterized and
  dynamic identifiers are code constants; AI markdown is sanitized (DOMPurify) and rendered with a strict
  Content-Security-Policy (`frontend/index.html`).
- **Untrusted archives**: content zips and backup archives are verified for manifest, checksum, schema
  version, size/entry/ratio limits, path traversal, and symlinks before use; backups exclude secrets.
- **Android host**: WebView loads only `https://wails.localhost` via `WebViewAssetLoader`; the JS bridge is
  origin-scoped through `WebMessageListener` with a document-start shim (no `addJavascriptInterface`);
  navigation is allowlisted and external links open in the system browser.
- **Repository hygiene**: `opencode.json` (local tooling config that may contain an API key), `.env*`,
  fallback secret files, databases, local keystores, and build outputs are ignored by git and must never be
  committed. Only the curated release artifacts in `bin/` are tracked deliberately. The open-source
  pre-release audit is recorded in `docs/SECURITY_AUDIT.md`.

## Out of scope

- Vulnerabilities in third-party AI providers or user-configured MCP servers.
- Attacks requiring a rooted/jailbroken device or physical access to an unlocked, already-authenticated
  desktop session.
- Missing hardening on unofficial builds or builds signed with a non-release keystore.
