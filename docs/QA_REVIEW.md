# QA, Accessibility & Security Review — 2026-12-20

Scope: M24 checklist review on the Windows development host, against the shared Go backend and Svelte
frontend. Android behavior is based on the emulator smoke log in `docs/ANDROID.md`; Linux is shared-code
review only (CI build pending).

## Accessibility pass

### Contrast (WCAG AA)

Computed from the final tokens in `frontend/src/styles/tokens.css` (relative luminance, sRGB):

| Pair | Light | Dark | Result |
|---|---|---|---|
| `--text` on `--bg` / `--surface` | 13.6 / 14.94 | 16.02 / 14.82 | AA |
| `--text-muted` on `--bg` / `--surface` / `--surface-muted` | 5.6 / 6.15 / 5.17 | 8.18 / 7.57 / 6.82 | AA |
| `--primary` on `--bg` / `--surface` | 7.35 / 8.07 | 6.4 / 5.92 | AA |
| `--primary-foreground` on `--primary` | 8.07 | 6.49 | AA |
| `--accent` on `--surface` / `--accent-soft` | 5.54 / 4.55 | 8.6 / 7.27 | AA |
| `--accent-foreground` on `--accent-soft` | 11.16 | 11.51 | AA |
| `--success` on `--primary-soft` | 4.53 | 4.97 | AA |
| `--warning` on `--accent-soft` | 5.19 | 6.6 | AA |
| `--danger` on `--surface-muted` / `--surface` | 4.83 / 5.74 | 5.07 / 5.63 | AA |
| `--control-border` on `--surface` / `--bg` | 3.62 / 3.3 | 3.37 / 3.64 | ≥3:1 UI boundary |

Changes made: light `--text-muted` #5f6f67 → **#56655d**, `--warning` #a96a12 → **#8a5310**,
`--accent` #b8892f → **#87621a** (accent is used as text in calendar/dua/hadith markers); added
`--control-border` (#8f866d light / #5b7367 dark) and applied it to `.input`, `.textarea`, `.select`.
Dark theme text pairs already passed AA and were not changed.

### Focus, keyboard, dialogs

- Global `:focus-visible` ring: `2px solid var(--primary)` with 2px offset (`base.css`) — passes 3:1 on
  both themes. Inputs use border + 3px `--primary-soft` halo on focus.
- `Modal.svelte`: now moves focus into the dialog (`tabindex="-1"` + `focus()`), traps Tab/Shift+Tab
  within visible focusables, closes on Escape, and restores focus to the previously focused element on
  close. `role="dialog" aria-modal="true" aria-label={title}` was already present.
- Ctrl/⌘+K opens the command palette; Escape closes palette/drawer/AI overlays; system back is wired to
  the same handler chain (`islamic-guide:back`).
- `prefers-reduced-motion: reduce` collapses animations/transitions and scroll behavior (`motion.css`).

### Labels, icons, touch targets

- Audited all 141 `<button>` elements in `frontend/src/**`: **0** icon-only buttons without an accessible
  name. All `.icon-btn` buttons carry `aria-label` or `title`; remaining buttons have text content
  (Bangla labels in i18n, including icon+text actions).
- Clickable non-button elements are limited to backdrop/scrim dismiss layers marked
  `role="presentation"`; they are not the only way to dismiss (Escape/back/close button available).
- Touch targets: `.btn` min-height 42→**44px**, `.icon-btn` 40→**44px**, `.input/.select` 42→**44px**,
  `.bottom-nav-item` 50px. Compact `.btn-sm`/`.tab` (34px) remain for dense/desktop secondary controls.

### Remaining accessibility gaps

- No screen-reader (NVDA/TalkBack/VoiceOver) session was run; verification is code-level only.
- OS font scaling / browser zoom beyond 100% was not tested on device; layout uses CSS tokens and
  wrapping classes, but an explicit large-text pass remains.
- Icon-button sizing audit was static (CSS classes); the Android WebView phone-width sweep is still
  pending (see `docs/KNOWN_ISSUES.md`).

## Edge-case review

| Case | Coverage | Status |
|---|---|---|
| Empty / first-run DB | `TestStartAndCloseWithIsolatedDataDir`, `TestBundledPacksImportedOnFirstStart`, idempotent migrations on reopen | Covered |
| No location set | `TestDefaultSettingsAndDhakaTimes`, `TestLocationAndMethodValidation` | Covered (Dhaka default) |
| No AI provider configured | `TestSendValidationAndProviderErrors`, `TestAIProviderConnectionAndModels`, `TestClientValidatesBaseURL` | Covered |
| Offline / provider failure | AI provider error tests, `TestDownloaderHTTPSAndChecksum`, external MCP failure/restart tests | Covered |
| Corrupt pack / archive | `TestCorruptAndTamperedArchivesRejected`, `TestInstallChecksumVersionGateAndIdempotency`, `TestArchiveSafetyLimits` | Covered |
| Corrupt database | `TestOpenRejectsCorruptDatabase`, quick-check on open/close | Covered |
| Restore rollback | `TestRestoreRollsBackWhenReopenFails`, `TestSchemaNewerAndUnknownFormatRefused` | Covered |
| Hijri ±1 / adjustment | `TestHijriTodayConvertAdjustmentAndObservances`, `TestHijriConversionAnchorsAndRoundTrips` | Covered |
| Timezone / DST | Prayer engine tests cover Dhaka, Makkah, London, New York, Jakarta with reference tables (`TestDhakaDecemberMatchesAladhanReference`, `TestHighLatitudeRulesAndAsrMadhab`) | Reference times covered; an explicit DST-transition clock-change test is not present |
| Interrupted download | `TestDownloaderInterruptedStreamStagesNothing`: server advertises a larger `Content-Length` and closes mid-body → fetch fails and leaves no `.zip` or `.zip.part`; `TestDownloaderHTTPSAndChecksum` covers bad checksum/size/status | Covered |
| Low disk space | Not simulated; write errors bubble up as generic errors | Gap (documented) |
| Android IME resize | Manifest `adjustResize`/`configChanges` set; not exercised on device | Gap (documented) |

## Security review

| Control | Evidence | Status |
|---|---|---|
| Secrets isolation | `TestFallbackFilePermissions` (0600), `TestSecurePreferredAndFallbackOnUnavailable`, `TestAIKeyRoutePresetAndProviderSecrets`; DB stores `key_ref` only. Audit of `log.Printf`/`fmt.Print` calls (3 non-test call sites) found no secret/token/payload values. | Pass |
| CSP | `frontend/index.html`: `default-src 'self'`, `script-src 'self'`, `object-src 'none'`, `base-uri 'self'`, `form-action 'self'`, `connect-src 'self' ipc: http://ipc.localhost`; `style-src` allows inline styles required by Svelte. | Pass |
| Brand-language & raw color rules | 0 Bangla code points outside `frontend/src/lib/i18n/`; 0 raw hex colors in `frontend/src` outside `tokens.css` (`theme-color` meta in `index.html` is the single platform exception). | Pass |
| Local server binding | Loopback-only listener; `TestLocalServerSupportedOnDesktop`, `TestDisabledServerRefusesToStart`, `TestPortConflictSurfaced`. | Pass |
| MCP auth & read-only filtering | `TestMCPLocalServerAuthReadOnlyAndAudit` (401 without/with wrong bearer, read-only filters writes, audit rows), `TestAuthTokenRotationAndErrors`, `TestInitializeAndToolsListReadOnly`. | Pass |
| AI approvals & delete gating | `TestAutoApproveSkipsWriteApprovalButNeverDelete`, `TestAIDeleteRejectedThroughFacadeAlwaysAsks`, `TestWriteToolApprovalReject`, `TestStopCancelsStreamAndApproval`. | Pass |
| Tool input validation | `TestStrictSchemaRequired`, `TestToolArgumentErrorsAreReportedToModel`, injected-argument rejection tests. | Pass |
| Backup/restore untrusted input | `TestArchiveSafetyLimits` (entry/size/ratio/symlink/traversal), `TestRestorePackDiffAndUntrustedSettings` (secret-like keys dropped), `TestSchemaNewerAndUnknownFormatRefused`. | Pass |
| Android WebView boundary | `OriginPolicy` restricts requests to `https://wails.localhost` with no userinfo/non-443 port and checks `Origin`/`Sec-Fetch-Site`/`Referer`; no `addJavascriptInterface`; origin-scoped `WebMessageListener` + document-start shim; `SecureStoreHelper` uses Keystore-backed EncryptedSharedPreferences with fallback. | Pass by code inspection (no dynamic penetration test) |
| SQL injection | Parameterized queries throughout; dynamic FTS identifiers validated by `identifierRe` (`TestStrictSchemaRequired` covers tool args). | Design rule; spot-checked |

No secret values were found in logs, the database schema (`key_ref` only), or backup manifests. No
high-severity issue was identified in this review; limitations above are tracked in
`docs/KNOWN_ISSUES.md`.

## Parity matrix re-verification

`docs/CROSS_PLATFORM.md` §9 rows were updated from "planned" to evidence-based statuses:

- **Windows**: done — Go tests (plain + FTS5), build and smoke (`bin/islamic-guide.exe`, installer,
  `/health`, Wails window).
- **Linux**: shared code, CI package build pending (no Linux host available here).
- **Android**: host compiled into APK and verified on the Android 15 x86_64 emulator for data dir,
  migrations, bundled import, UI shell, back handling, and runtime reuse; Keystore, SAF restore UI,
  background notifications, compass sensor, haptics, and full screen sweep remain on-device checks
  (`docs/ANDROID.md`).

## Open gaps

1. Linux CI package build (`desktop-packages.yml`) and Android CI workflow (`android.yml`) have not run on
   a runner yet; no git remote/tag is configured.
2. Android on-device checks listed in `docs/ANDROID.md` (Keystore, SAF, notifications, compass, haptics,
   phone-width sweep) and real-keystore release signing.
3. Edge-case gaps: low disk space, explicit DST-transition test, Android IME resize.
4. Accessibility verification on real assistive technology (screen reader, OS font scaling).
