# Islamic Guide — Architecture (as built)

Companion to [BACKEND.md](BACKEND.md), [STRUCTURE.md](STRUCTURE.md) and [FRONTEND.md](FRONTEND.md). This
file records the concrete tables, services, tools and events shipped in v0.1.

## 1. Layers

```text
internal/platform   OS boundary (build tags: !android / android)
internal/kernel     store, secrets, events, module, tools, packs, scheduler, notify, textnorm, ports
internal/content    content-pack engine (embedded bundled + optional packs, safe zip, registry)
internal/ai         OpenAI-compatible provider client, grounded chat loop, approvals, audit/undo
internal/mcp        protocol, Streamable HTTP MCP server, HTTP/stdio MCP client
internal/server     loopback HTTP server (127.0.0.1:11437) — /health, /mcp
internal/features   one isolated package per feature (see §2)
internal/app        Runtime composition root, wiring, ports, restore hooks
internal/shell      Wails v3 app + service adapters (the only Wails-facing package)
```

Features never import each other. Cross-feature reads go through `internal/kernel/ports` and adapters in
`internal/app/ports.go`. All tool inputs pass through the schema-validated, audited registry.

## 2. Module tables

| Module | Tables |
|---|---|
| core (store) | `schema_migrations`, `settings`, `attachments`, `tags`, `tag_links`, `activity_log`, `audit_log`, `content_packs`, `ai_providers`, `ai_models`, `ai_chat_sessions`, `ai_chat_messages`, `mcp_servers`, `mcp_server_tools`, `local_tokens`, `mcp_call_log`, `backup_runs` |
| quran | `surahs`, `ayahs`, `quran_translations`, `quran_translation_meta`, `quran_tafsir`, `quran_bookmarks`, `quran_last_read`, `quran_audio_downloads`, `quran_tracker_cycles`, `quran_tracker_progress`, `quran_khatm_completions`, `quran_tracker_settings`; FTS `fts_quran` |
| hadith | `hadith_collections`, `hadith_books`, `hadiths`, `hadith_bookmarks`; FTS `fts_hadith` |
| prayer | `prayer_settings`, `prayer_locations` |
| duas | `dua_categories`, `duas`, `dua_bookmarks`, `adhkar_daily_progress`; FTS `fts_duas` |
| tasbih | `tasbih_presets`, `tasbih_sessions` |
| worship | `worship_items`, `worship_day_status`, `qaza_entries`, `qaza_makeups`, `habits`, `habit_logs` |
| journal | `journal_entries`, `journal_tags`, `journal_entry_tags`; FTS `fts_journal` |
| calendar | `calendar_events`, `calendar_observances` |
| daily | `daily_items`, `daily_reads` |
| backup | uses core `backup_runs` + settings; staging directories under the data dir |
| widgets | `widget_instances`; snapshot cache under `<dataDir>/widgets/` |

FTS5 virtual tables are created at runtime **only when SQLite reports FTS5 available** (`sqlite_fts5`
build tag); plain builds transparently use normalized `LIKE` search. SQL migrations contain schema only.

## 3. Wails services (`internal/shell/services`)

| Service | Responsibility |
|---|---|
| `AppService` | status, settings, theme/profile/timezone/Hijri adjustment, open data folder, app info |
| `QuranService` | surahs, reader, search, translations, bookmarks, last read; reciters, surah audio stream/cache, offline downloads; reading/listening khatm tracker, goals, monthly/yearly lifetime history |
| `HadithService` | collections, books, hadith paging, reader, previous/next adjacency, search, bookmarks |
| `PrayerService` | today, month, next prayer, qibla, cities, location/method/reminders |
| `DuasService` | categories, duas, search, bookmarks, daily adhkar + toggle |
| `TasbihService` | presets, active session, count/reset/end, history, summary |
| `WorshipService` | day checklist, qaza ledger, habits, heatmap, summary |
| `JournalService` | entries CRUD, tags, search |
| `CalendarService` | Hijri today, conversion, month view, observances, events, upcoming |
| `DailyService` | today, by date, archive, mark read, save |
| `HomeService` | aggregated dashboard payload |
| `SearchService` | grouped global search |
| `ContentService` | installed/available packs, install/remove, storage stats, compact |
| `BackupService` | create/list/restore backups, retention/auto-backup settings |
| `AIService` | providers, models, sessions, send/stop/approve, audit/undo |
| `MCPService` | server status/token/read-only/port, external servers, tool sync, call log |
| `WidgetsService` | widget kinds/instances/snapshots, desktop window requests |

Adapters take plain DTOs and return `(result, error)`; they never touch SQL. Mutations emit
`islamic-guide:changed {module, action, ids}`; feature-specific events follow [BACKEND.md](BACKEND.md) §10.
The shell forwards runtime bus events to Wails (`wireBus`) and serves cached Quran audio on the app origin
(`/media/quran-audio/...`, read-only, Range-capable) through the asset handler.

## 4. AI tool registry (names as shipped)

- **quran**: `quran_search`, `quran_get_ayah`, `quran_get_surah`, `quran_get_surah_info`,
  `quran_list_translations`, `quran_list_bookmarks`, `quran_get_last_read`, `quran_add_bookmark`,
  `quran_set_last_read`, `quran_delete_bookmark`
- **hadith**: `hadith_search`, `hadith_get`, `hadith_list_collections`, `hadith_list_bookmarks`,
  `hadith_add_bookmark`, `hadith_delete_bookmark`
- **prayer**: `prayer_times_for_date`, `prayer_qibla`, `prayer_get_settings`, `prayer_set_location`,
  `prayer_set_method`
- **duas**: `duas_search`, `duas_list_categories`, `duas_get`, `duas_get_daily_adhkar`,
  `duas_add_bookmark`, `duas_toggle_adhkar_item`, `duas_delete_bookmark`
- **tasbih**: `tasbih_list_presets`, `tasbih_get_session`, `tasbih_summary`, `tasbih_create_preset`,
  `tasbih_count`, `tasbih_reset`, `tasbih_delete_preset`
- **worship**: `worship_get_day`, `worship_summary`, `worship_qaza_summary`, `worship_list_habits`,
  `worship_habit_history`, `worship_mark_prayer`, `worship_set_qaza`, `worship_add_habit`,
  `worship_log_habit`, `worship_delete_habit`, `worship_delete_qaza`
- **journal**: `journal_list`, `journal_get`, `journal_search`, `journal_create`, `journal_update`,
  `journal_delete`
- **calendar**: `calendar_hijri_today`, `calendar_convert_date`, `calendar_list_events`,
  `calendar_list_observances`, `calendar_create_event`, `calendar_update_event`,
  `calendar_delete_event`
- **daily**: `daily_get_today`, `daily_get_history`, `daily_mark_read`
- **backup**: `backup_list`, `backup_status`, `backup_now`
- **widgets**: `widgets_list_kinds`, `widgets_list_instances`, `widgets_get_snapshot`, `widgets_add`,
  `widgets_configure`, `widgets_remove`

Every schema is a strict JSON object (`additionalProperties: false`). Write/delete tools carry an
`AuditSpec` (before snapshot + undo closure); `guard.Executor` records `pending → applied/failed`,
`rejected`, and `undone` rows in `audit_log`.

## 5. AI loop

`AIService.SendMessage` saves the user message and starts one cancellable run per session. The provider
client calls `POST {base}/chat/completions` with `stream: true`, accumulating SSE content/tool-call deltas
(and accepting plain JSON responses). Tool calls run up to 8 steps. Read tools run immediately; write
tools require approval unless session auto-approve is on; delete tools **always** require approval.
Rejections return `{"ok":false,"error":"User rejected this action"}` to the model. Tool outputs containing
Quran/hadith/dua references are scanned into citation chips. Final answer, tool rows and citations are
persisted; events: `ai:delta`, `ai:tool`, `ai:approval-request`, `ai:approval-resolved`, `ai:done`.

## 6. Restore lifecycle

Backup zips contain `manifest.json`, `islamic-guide.db`, `settings.json` (secret-like keys stripped) and
`attachments/`. Restore validates manifest/checksum/schema and archive limits into
`<dataDir>/islamic-guide-restore-*`, takes a `pre_restore` safety backup, asks the runtime to quiesce
(scheduler stops, AI streams cancel, DB checkpoints and closes), swaps DB/attachments, removes
`-wal`/`-shm`, reopens and re-validates migrations, then emits change events. Any validation failure
happens before the live DB is touched.
