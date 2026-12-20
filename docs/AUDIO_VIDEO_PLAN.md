# Quran Listening & Video — Plan and Implementation Notes

_Status: Phase 1 (surah listening + offline cache + compact volume + khatm tracker) shipped 2026-12-20. Phase 2 (background playback, per-ayah sync, translation/adhan audio) and video are planned only._

## 1. Goal

Many users cannot read Arabic or Bangla comfortably but can listen and understand. Listening to complete
surahs from trusted reciters — with optional offline downloads — is the first step. Video comes later and
only from lawful, openly licensed sources.

## 2. Phase 1 — Surah listening (implemented)

### Free sources used

| Source | URL pattern | Notes |
|---|---|---|
| Al Quran Cloud (Islamic Network) | `https://cdn.islamic.network/quran/audio-surah/128/{edition}/{surah}.mp3` | Free public API/CDN, no key, 128 kbps MP3, HTTP Range supported. 12 reciters in the catalog (editions verified for surahs 1, 2, 36, 114). |
| mp3quran.net | `https://cdn.mp3quran.net/audio/{folder}/r1/{surah:03d}.mp3` | Free public API/CDN, no key, MP3, HTTP Range supported. Reciters: Abdulrahman As-Sudais, Maher Al Muaiqly, Mahmoud Khalil Al-Husary. |

Attribution is shown in the reciter sheet and on the Listen screen. Recitations remain the works of their
reciters/institutions: the app streams public URLs and caches files per user for offline listening; no audio
is bundled or redistributed in the installer. If a source changes terms or availability, update the catalog
and `docs/CONTENT.md`.

### Backend (`internal/features/quran`)

- `audio_catalog.go` — curated 15-reciter catalog (Bangla/English/Arabic names, style `murattal`/`mujawwad`,
  note, source, bitrate, URL format string). Default reciter: `alafasy`.
- `audio.go` — remote/local source resolution, download with progress, list/delete downloads, path safety.
  - Cache: `<dataDir>/content/audio/quran/<reciterId>/<NNN>.mp3` (e.g. `.../alafasy/001.mp3`).
  - Downloads stream to `<file>.part`, verify HTTP 200, `audio/*` content type, size `1 KB…200 MB`, then
    atomic rename and metadata upsert in `quran_audio_downloads`; stale rows are cleaned on list.
  - URLs always come from the catalog; the frontend never supplies a URL or path.
- `audio_http.go` — `ServeAudio` serves cached files on the app's own origin under
  `/media/quran-audio/<reciter>/<NNN>.mp3` with Range/HEAD support (seeking) and strict filename checks.
- `migrations/0002_audio.sql` — `quran_audio_downloads(reciter_id, surah_id, source_url, size_bytes,
  downloaded_at)`.
- Wails adapter `internal/shell/services/quran_audio_service.go`: `ListReciters`, `GetSurahAudio`,
  `ListAudioDownloads`, `DownloadAudio`, `DeleteAudioDownload`.
- Event `quran:audio-progress` (`events.AudioProgressPayload`) reports download progress. The shell now
  forwards the runtime event bus to Wails (`internal/shell/events.go`) in both desktop and Android hosts.
- `internal/shell/asset_handler.go` wraps the Wails asset handler so `/media/quran-audio/...` is served
  read-only from the data dir while everything else falls through to embedded frontend assets. Works on
  Android too (no loopback listener needed).

### Frontend (`frontend/src/features/quran`)

- `state/player.svelte.ts` — singleton HTMLAudio controller shared across routes: play/pause, next/prev surah,
  continuous auto-next, repeat `off | one | all`, speed 0.75/1/1.25/1.5×, compact volume/mute control
  (persisted with playback prefs), seek, download/remove cache with progress, persisted reciter/rate/repeat
  in `localStorage`, stale-load guarding, error state, offline source swapping after download/delete, and
  automatic listening-completion marking when a surah finishes naturally.
- `screens/QuranListenScreen.svelte` (route `quran.listen`) — says who it is for, reciter card + picker,
  searchable 114-surah list with play and offline-download states, offline summary, attribution.
- `components/ReciterSheet.svelte`, `components/SurahListenRow.svelte`,
  `components/QuranMiniPlayer.svelte` (global fixed mini player; appears only while a track exists).
- Entry points: "কুরআন শুনুন" banner + header button on Quran home, and a listen button in the surah reader.
- Preview/mock parity: `lib/api/mock/quran-audio.ts` mirrors the service methods and uses the real CDN URLs so
  preview playback works with internet.
- CSP (`frontend/index.html`): `media-src 'self' data: blob: https://cdn.islamic.network https://cdn.mp3quran.net`.
  Offline cached files use `'self'`; no extra `connect-src`.

### Tests

`internal/features/quran/audio_test.go` covers catalog integrity/URL formatting, remote + local source
resolution, validation, download → list → delete lifecycle, progress events, rejection of bad responses
(status/content type/size), Range serving and path traversal rejection.

### Phase 1 limits

- Streaming needs internet; offline downloads are per surah and per reciter. Long surahs are large (up to
  ~120 MB at the source, capped at 200 MB).
- No Android background playback service/media notification or desktop media-key integration yet; the
  WebView may pause audio when backgrounded.
- No per-ayah sync/highlight, no Bangla translation audio, no adhan audio, no AI/MCP tools.
- Audio is not counted separately in storage stats yet (total data-dir usage includes it).

## 2.5 Khatm tracker — reading & listening (implemented 2026-12-20)

**Goal:** count complete-Quran khatms separately for reading and listening, let the user set monthly goals
and a target duration for one khatm, and keep lifetime monthly/yearly history in the database.

- **Data (SQLite, kept permanently):** migration `0003_tracker.sql`:
  - `quran_tracker_cycles(mode PK, cycle_id, started_at, updated_at)` — current cycle per mode.
  - `quran_tracker_progress(mode, cycle_id, surah_id, completed_at)` — current cycle surah marks only
    (cleared after a khatm completes, so the DB stays tiny).
  - `quran_khatm_completions(id, mode, cycle_id, started_at, completed_at, year, month, duration_days)` —
    permanent lifetime completion history (indexed by year/month/mode). `year`/`month` use the app timezone
    setting so monthly grouping is timezone-stable.
  - `quran_tracker_settings(id=1, reading_monthly_goal, listening_monthly_goal, khatm_target_days, updated_at)`
    — defaults 1 / 1 / 30; goals 0–100 (0 = no goal), target days 1–365.
- **Backend (`tracker.go`, `tracker_overview.go`, `tracker_types.go`):**
  - `MarkSurahFinished(mode, surah)` — idempotent per cycle; the 114th distinct surah inserts a khatm
    completion with inclusive local `duration_days`, clears the cycle's progress rows, advances the cycle,
    and emits `quran:tracker-updated` (`surah_finished` / `khatm_completed`). Reading and listening are
    stored and counted independently.
  - `UpdateTrackerSettings(in)` — validated and persisted; emits `settings_updated`.
  - `GetTrackerDashboard(year, month)` — returns settings, both current cycles, this month, previous month,
    this year, previous year, lifetime totals (counts, duration-day sums, first/last), selected year/month
    stats, 12-month breakdown for the selected year, available years, and recent completions.
  - Wails adapter `quran_tracker_service.go`; frontend wrappers + mock parity (`mock/quran-tracker.ts` with
    seeded sample history for preview).
- **Automatic marking:**
  - **Listening:** when the mini-player's audio `ended` event fires, the surah is marked listening-complete
    (repeat-one is still idempotent within a cycle).
  - **Reading:** at the end of `SurahScreen` a sentinel is watched by `IntersectionObserver`; when it stays
    visible for 1.2 s (or the user taps the visible "mark read complete" button), the surah is marked
    reading-complete. Each surah counts once per cycle; best-effort tracking never interrupts reading.
- **Frontend UI:**
  - Global Home card `QuranTrackerCard`: visual rings for both current cycles, this-month counts vs goals
    with progress bars, this-year and lifetime chips, link to the tracker.
  - Route `quran.tracker` (`QuranTrackerScreen` + `TrackerCycleCards`, `TrackerMonthSummary`,
    `TrackerStatsGrid`, `TrackerYearChart`, `TrackerRecentList`, `TrackerSettingsSheet`): current cycles,
    this vs previous month, this vs previous year, selected-month stats, lifetime totals, clickable
    12-month dual-bar year chart with year selector, recent khatm history, and editable goals/target days.
  - Successful khatm completion shows a Bangla congratulation toast through the tracker event.
- **Tests:** `internal/features/quran/tracker_test.go` covers separate modes, idempotent marks, cycle
  roll-over, settings validation, previous month/year, year-month breakdown, lifetime totals, selected-year
  browsing, and inclusive duration days.

## 3. Phase 2 — Listening improvements (planned)

1. **Background playback** — Android foreground service with `mediaPlayback` type + MediaSession/notification
   controls (reuse the existing foreground-service bridge); desktop media keys + sleep timer.
2. **Per-ayah listening & highlighting** — verify ayah-level audio (`cdn.islamic.network/quran/audio/128/{edition}/{globalAyah}.mp3`,
   plus 64 kbps) or ayah timing maps keyed to the surah MP3; highlight the active ayah in the reader,
   "listen from this ayah", and cache ayah ranges. Precompute global ayah numbers from surah lengths.
3. **Bangla translation/tafsir audio** — only with recorded written permission; new audio pack kind,
   download-on-demand.
4. **Adhan audio** (prayer concern or content pack) with user-chosen muadhdhin and Fajr variant.
5. **Storage controls** — Wi-Fi-only downloads, audio quota/eviction, storage row in Settings → Content,
   optional bulk download by juz.
6. **Catalog upkeep** — keep the catalog small and verified; add an optional health-check test/tool and
   per-reciter fallback source only when needed.

## 4. Phase 3 — Video (planned, not implemented)

Principles:

- Do **not** embed YouTube/Facebook iframes: the CSP blocks frames, their terms forbid downloading, offline
  playback is impossible, and third-party trackers leak. Avoid scraping or re-hosting third-party videos.
- Ship only videos with clear permission or an open licence (recorded per item in `docs/CONTENT.md`:
  source, licence/permission note, attribution). If no permitted Bangla tafsir/teaching videos are available
  yet, do not add a video tab.
- Prefer short, practical clips first (wudu, prayer method, short-surah recitation with text) from owners who
  grant written permission or publish under CC/open terms.

Technical shape when a licensed source exists:

- **Catalog:** quran-feature tables such as `quran_videos` (`id`, `title_bn`, `title_ar`, `scholar`,
  `duration_seconds`, `language`, `source`, `license`, `thumbnail_url`, `stream_url`, `downloadable`,
  `sort_order`) with metadata delivered via a content pack or static curated Go catalog (small, like
  reciters). No bulk video in source.
- **Delivery:** direct HTTPS MP4 (H.264/AAC) with Range, or HLS where needed; extend CSP `media-src` only
  with pinned hosts. Offline downloads reuse the audio pattern: size cap, content-type check, `.part` +
  atomic rename, same-origin `/media/quran-video/...` serving through `ServeAudio`-style handler.
- **UI:** `quran.watch` route/modal with a dedicated video player; no autoplay, Bangla captions/transcript
  when supplied, resume position, data-saver choice before download, explicit download sizes.
- **Safety:** same validation rules as audio (catalog-only URLs, path safety, size limits); thumbnails
  cached locally or loaded from a pinned host in `img-src`.
- **Acceptance gate:** each video entry has source + licence/permission + checksum/metadata verified before
  release; parity/QC in light/dark and phone/desktop widths; Android background behavior documented.

## 5. Decisions

- 2026-12-20 — Listening first: stream surah recitations from Al Quran Cloud + mp3quran.net, cache per surah
  locally, serve cache from the same asset origin; no audio bundled in the binary; video deferred until a
  licensed source is verified.
- 2026-12-20 — Khatm tracker: count complete-Quran cycles separately for reading and listening; permanent
  completion rows + small current-cycle progress tables; user-editable monthly goals and khatm target days;
  monthly/yearly/lifetime dashboard on Home and `quran.tracker`. Compact volume + mute added to mini-player.
