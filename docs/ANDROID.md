# Islamic Guide — Android Parity Log

Android packaging is driven by `build/android/` (Gradle host, `com.wails.app` Java package, application ID
`com.islamicguide.app`) and `build/android/scripts/androidtool`. This log is updated as each parity row is
verified on an emulator/device. Rows not yet executed on hardware are marked **implemented (unverified)**.
CI builds the debug APK, fat release APK and AAB via `.github/workflows/android.yml` on `v*` tags or manual
dispatch.

| Parity row | Desktop | Android implementation | Status |
|---|---|---|---|
| Data dir | `%APPDATA%\IslamicGuide` / XDG | `application.Android.StoragePath()` (Java `getFilesDir()`) + `/IslamicGuide`, env override | verified on emulator: `/data/user/0/com.islamicguide.app/files/IslamicGuide` |
| Secure secrets | go-keyring + `secrets.fallback` 0600 | `SecureStoreHelper` EncryptedSharedPreferences (`islamic_guide_secure`, Keystore AES256_GCM) via `application.Android.Secure*`; fallback file when unavailable | implemented (fallback tested in Go; Keystore path unverified on emulator) |
| Local HTTP/MCP server | 127.0.0.1:11437 enabled | `LocalServerSupported() == false`; server refuses to bind; UI hides URL/token | implemented; shared test verifies disabled mode; no listener on emulator |
| External MCP client | HTTP + stdio | Same shared client | implemented; HTTP tested |
| UI shell | Sidebar, AI drawer | Drawer, compact top bar, bottom nav (হোম · কুরআন · নামাজ · AI · আরও), full-screen AI | implemented; emulator home dashboard rendered (Wails runtime ready, Bangla content, bottom nav, safe-area insets) |
| System back | Escape closes overlays | `MainActivity` dispatches cancelable `islamic-guide:back`; `App.svelte` calls `preventDefault()` when it consumes the action, otherwise WebView history / `finish()` | verified on emulator: back from Qibla returned Home; back at Home exited to launcher |
| Backup / restore | Native folder path | Sandbox `backups/`; SAF picker bridge (`ACTION_OPEN_DOCUMENT` → `PickerCache` copy) | shared restore tested; SAF UI not verified on emulator |
| Reminders | In-app toast + optional notify hook | In-app toast in foreground; `NotificationHelper` (`wails_default` channel, POST_NOTIFICATIONS prompt) for background; `x-guidance` foreground service bridge | scheduler tested; Android notification unverified |
| Compass/qibla | Manual bearing graphic | `CompassSensor` (rotation-vector → `islamic-guide:compass` event) + manual fallback | manual fallback verified; sensor unverified (emulator has no rotation-vector sensor) |
| Haptics | No-op | `Haptics` patterns via `application.Android.Haptic`; WebView `navigator.vibrate` fallback | host hooks wired; not yet exercised on emulator |
| Release packaging | Portable exe + NSIS; binary/deb/AppImage | Fat release APK + AAB built with `androidtool`; CI workflow `android.yml` | verified locally (debug-keystore fallback, v2 signature); arm64+x86_64 libs; real-keystore signing + CI run pending |
| Widgets | Shared desktop windows (Wails) | Java AppWidget providers read `<dataDir>/widgets/*.json` | snapshot files + layouts scaffolded; launcher QC pending |

## Emulator verification log (2026-12-20)

- Host toolchain: JDK 21 (`C:\Android\jdk21`), Android SDK platform 35 + build-tools 35.0.0, NDK 26.3.11579264,
  emulator + system image `android-35;google_apis;x86_64` (AVD `persona`, x86_64).
- `androidtool check-deps`, `compile -arch host -production=false` (debug tags `android,debug,sqlite_fts5`),
  `assemble -variant debug -type apk` → `bin/islamic-guide.apk` (`aapt2` badging: `com.islamicguide.app`,
  versionCode 1, versionName 0.1.0, minSdk 26, targetSdk 35, label `ইসলামিক সহায়িকা`, `lib/x86_64/libwails.so`).
- Cold start on emulator: WebView asset requests now wait through the Go runtime warm-up (first-run content
  import took ~11 s under the emulator); page loaded at `https://wails.localhost/`, `wails:runtime:ready`
  logged, home dashboard rendered (title `হোম · ইসলামিক সহায়িকা`, prayer times, daily ayah/hadith).
- Wails bridge: `window.wails.invoke/invokeAsync` shim detected by `inWails()`; runtime calls flow through
  the origin-scoped `WebMessageListener`; system events forwarded (`Common.ApplicationStarted`, battery,
  network, screen, theme).
- Back: JS `islamic-guide:back` listener consumes navigation (`preventDefault()`); hardware back pops
  in-app navigation, then finishes at Home.
- Warm relaunch: process and Go runtime survive activity finish (`sync.Once` main, no `nativeShutdown` in
  `onDestroy`); relaunch reused the same PID and served assets immediately.
- Logcat clean of secrets/payloads; only the expected `custom.js` not-found debug line.

### Release packaging (local, 2026-12-20)

- `androidtool compile -arch arm64 -production=true` → `jniLibs/arm64-v8a/libwails.so` (28,718,688 bytes);
  `compile -arch amd64 -production=true -clean=false` → `jniLibs/x86_64/libwails.so` (29,887,536 bytes).
  Production tags: `production,android,sqlite_fts5` with `-trimpath -ldflags=-w -s`; release logger discards logs.
- Rebuilt 2026-12-21 from current code (advanced per-surah information for all 114 surahs, Quran listening + khatm
  tracker, redesigned Hadith reader, five optional embedded hadith packs, Content & Storage per-pack progress, and
  `time/tzdata` embedded via `internal/app/tzdata.go`).
- `androidtool assemble -variant release -type apk` → `bin/islamic-guide.apk` (85,583,094 bytes,
  SHA-256 `eb031a4a98f278b4e0ceafeff8e5e635767027aa7bb1ea8124f6eb953f92de09`).
- `androidtool assemble -variant release -type aab` → `bin/islamic-guide.aab` (62,047,942 bytes,
  SHA-256 `767f551e2fa8b6cfc047d4fd87a407d05c0863ffae3f3b9f9d03ab4c928f55a1`).
- Both archives contain `arm64-v8a` + `x86_64` `libwails.so` (APK paths `lib/…`, AAB paths `base/lib/…`).
- `aapt2 dump badging`: `package: name='com.islamicguide.app' versionCode='1' versionName='0.1.0'`,
  `targetSdkVersion:'35'`, `application-label:'ইসলামিক সহায়িকা'`,
  `native-code: 'arm64-v8a' 'x86_64'`.
- `apksigner verify --verbose --print-certs`: Verifies; APK Signature Scheme v2 true; 1 signer
  `CN=Android Debug` (debug-keystore fallback — no `ANDROID_KEYSTORE_FILE` set on this host, not Play-ready).
- `.github/workflows/android.yml` repeats these steps on `ubuntu-latest` with SDK 35 / build-tools 35.0.0 /
  NDK 26.3.11579264 and optional release-keystore secrets; first run happens on tag push.

## Remaining Android verification

- Release signing with a real keystore (`ANDROID_KEYSTORE_FILE` + password/alias env); Play Store upload via AAB.
- CI run of `.github/workflows/android.yml` (not run locally; no remote/tag yet).
- Keystore secure store round-trip (AI provider key), SAF restore end-to-end, background reminder
  notification on a real device/emulator, compass sensor on hardware, tasbih haptics, widget launchers.
- Phone-width sweep of all screens at 360/390/412 px in light + dark on the emulator WebView.

## Build requirements

- JDK 21, Android SDK platform 35 + build-tools 35.0.0 + platform-tools, NDK 26.3+
- `task android:install:deps`, `task android:build`, `task android:assemble:apk`, `task android:package:fat`
- Run `aapt2`/`apksigner` verification and record SHA-256 in `docs/RELEASE.md`.
