# Islamic Guide — Milestone Log

| Date | Milestone | Summary |
|---|---|---|
| 2026-12-20 | M0 | Architecture, content, frontend, structure, roadmap docs complete. |
| 2026-12-20 | M1 | Content sources pinned (`CONTENT.md`), architecture tables/tools fixed, design tokens/icon spec, Android parity log, release checklist, agent guide, 16 grounding cases. |
| 2026-12-20 | M2 | Repository scaffold, Go module, Wails v3 shell skeleton, Svelte/Vite/Tailwind frontend scaffold, task checks. |
| 2026-12-20 | M3 | Backend foundation: runtime composition root, SQLite store + migrations, secrets manager, event bus, module registry, tool registry + JSON Schema validation, scheduler, local server skeleton. |
| 2026-12-20 | M5 | Content pack builder (`tools/packs`) and downloader/verifier/stats; bundled `quran-text`, `quran-translation-bn-default`, `hadith-bukhari`, `duas-core`; optional packs schema. |
| 2026-12-20 | M6–M14 | Backend features complete: Quran reader/search/bookmarks/last-read; prayer times + Qibla (NOAA engine, 64 BD districts + 28 cities); hadith reader/search/bookmarks; duas/adhkar; tasbih; worship tracker (namaz, sunnah, qaza, habits); daily ayah/hadith; journal with FTS5; Hijri/revised Bangla calendar + events. Frontend screens pending. |
| 2026-12-20 | M15 | Backend home dashboard + global search via ports and adapters; dashboard warnings and search partial results. Frontend pending. |
| 2026-12-20 | M16 | Backend AI assistant complete: OpenAI-compatible provider client (streaming SSE), KeyRoute preset + provider secrets, Bangla grounded system prompt + 16-case prompt contract, chat sessions/messages, streaming tool loop (max 8 steps), approval manager (writes gated, deletes always gated), audit snapshots + undo specs for all mutating features, AI Wails facade. Frontend AI drawer pending. |
| 2026-12-20 | M17 | Backend MCP & local server complete: bearer-protected Streamable HTTP `/mcp` (JSON-RPC 2.0 initialize/ping/tools/list/tools/call, read-only filter, rate limit), token in `secrets` + `local_tokens` with rotation, audited write/delete calls (`actor=mcp`) + `mcp_call_log`, port setting/conflict error + `server:status` events, `/api/v1/...` reserved, Android disabled; external MCP clients via stdio (spawn on demand, keep alive, restart once, stderr ring) and HTTP with tool sync/toggles, `mcp_<server>_<tool>` AI tools with `readOnlyHint` kind mapping and 50k truncation; `MCPService` facade. Frontend MCP settings pending. |
