# Islamic Guide — Android Parity Log

Android packaging is driven by `build/android/` (Gradle host, `com.wails.app` Java package, application ID
`com.islamicguide.app`) and `build/android/scripts/androidtool`. This log is updated as each parity row is
verified on an emulator/device. Rows not yet executed on hardware are marked **implemented (unverified)**
or **blocked (no SDK)**.

| Parity row | Desktop | Android implementation | Status |
|---|---|---|---|
| Data dir | `%APPDATA%\IslamicGuide` / XDG | `application.Mobile.StoragePath()` + `/IslamicGuide`, env override | implemented; desktop verified, Android build blocked (SDK/JDK absent on build host) |
| Secure secrets | go-keyring + `secrets.fallback` 0600 | Keystore-backed storage (Wails mobile) + fallback file | implemented (fallback tested); Android build blocked |
| Local HTTP/MCP server | 127.0.0.1:11437 enabled | `LocalServerSupported() == false`; server refuses to bind; UI hides URL/token | implemented; shared test verifies disabled mode |
| External MCP client | HTTP + stdio | Same shared client | implemented; HTTP tested |
| UI shell | Sidebar, AI drawer | Drawer, compact top bar, bottom nav (হোম · কুরআন · নামাজ · AI · আরও), full-screen AI | implemented; browser viewport verified |
| System back | Escape closes overlays | `MainActivity` dispatches `islamic-guide:back`; JS handler stack closes overlays/panes then exits | implemented; Android build blocked |
| Backup / restore | Native folder path | Sandbox `backups/`; SAF picker bridge | shared restore tested; SAF UI not verified on emulator |
| Reminders | In-app toast + optional notify hook | In-app toast in foreground; `NotificationHelper` for background | scheduler tested; Android notification unverified |
| Compass/qibla | Manual bearing graphic | `CompassSensor` bridge + manual fallback | manual verified; sensor unverified |
| Haptics | No-op | WebView vibration / host hook | no-op fallback implemented |
| Widgets | Shared desktop windows (Wails) | Java AppWidget providers read `<dataDir>/widgets/*.json` | snapshot files + layouts scaffolded; launcher QC blocked |

## Build requirements (for a machine with the SDK)

- JDK 21, Android SDK platform 35 + build-tools 35.0.0 + platform-tools, NDK 26.3+
- `wails3 task android:install:deps`, `wails3 task android:build`, `wails3 task android:package:fat`
- Run `aapt2`/`apksigner` verification and record SHA-256 in `docs/RELEASE.md`.

The current build host has Go, Node, MinGW and NSIS but no JDK/Android SDK/emulator; therefore M22's APK
installation and emulator QC boxes remain unchecked in `ROADMAP.md` rather than being claimed.
