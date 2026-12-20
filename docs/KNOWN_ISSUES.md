# Known Issues — Islamic Guide 0.1.0

| # | Area | Issue | Status / workaround |
|---|---|---|---|
| 1 | Linux | Linux packages (binary, `.deb`, AppImage) could not be built on the Windows development host; only CI (`desktop-packages.yml`) builds and smoke-tests them. | First `v*` tag run will verify; inspect workflow logs and artifacts. |
| 2 | Android | Keystore-backed secure store round-trip (`SecureStoreHelper`) not exercised on a device/emulator yet; fallback file path is unit-tested. | Verify by saving an AI provider key on device; fallback works if Keystore is unavailable. |
| 3 | Android | SAF restore picker (`PickerCache`) UI flow not exercised on emulator. | Shared restore logic is tested; use sandbox backups folder until verified. |
| 4 | Android | Background reminder notification (`NotificationHelper`, POST_NOTIFICATIONS prompt) not exercised on a device yet. | Foreground in-app reminders work. |
| 5 | Android | Compass sensor (`CompassSensor`) unverified on hardware (emulator has no rotation-vector sensor). | Manual Qibla bearing remains available. |
| 6 | Android | Tasbih haptics host hooks are wired but `navigator.vibrate` is still used by the frontend. | Cosmetic; device haptics will be verified in the parity sweep. |
| 7 | Android | Home-screen widgets are scaffolded (snapshot files + XML layouts) but providers/launcher QC are pending (M25). | Not shipped in v0.1.0. |
| 8 | Android | Release APK/AAB built locally are signed with the debug-keystore fallback; CI workflow `android.yml` has not run on a runner yet. | Provide `ANDROID_KEYSTORE_*` env/secrets for Play-ready signing; first tag run validates CI. |
| 9 | Android | Phone-width sweep of all screens at 360/390/412 px in light + dark not yet done on the WebView; Home/Qibla verified at 412×892. | Use Vite preview mock at 390×844 for visual checks. |
| 10 | Release | No git remote is configured in this working copy, so tag `v0.1.0` and artifact publication are pending. | Configure a remote, push, then push the tag to trigger release workflows. |
| 11 | QA | Accessibility fixes, contrast/focus/touch-target/label audit, security review, and parity matrix update are done (`docs/QA_REVIEW.md`); remaining M24 gaps: low-disk, explicit DST-transition test, Android IME resize, real screen-reader/OS font-scale pass. | Tracked in `docs/ROADMAP.md` M24 and `docs/QA_REVIEW.md` "Open gaps". |
| 12 | Content | Bangla tafsir, adhan audio packs and video are not bundled (licensing / later wave). Surah recitation audio is streamed from free public CDNs and cached per user on demand. | Bangla tafsir and video need verified permission; see `docs/AUDIO_VIDEO_PLAN.md`. |
