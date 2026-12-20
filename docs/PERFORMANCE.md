# Performance Baselines — Islamic Guide

Baseline recorded 2026-12-20 on Windows (`AMD Ryzen 7 5825U`, 16 threads, `go1.26.0 windows/amd64`,
SQLite from `mattn/go-sqlite3` with `sqlite_fts5` tag). Data directory is a fresh `t.TempDir()` per
benchmark; bundled packs are imported during cold start. Numbers are indicative, not gates.

## How to reproduce

```bash
# search latency + allocations (FTS5 build)
go test -tags sqlite_fts5 -run '^$' -bench 'Benchmark(QuranSearch|HadithSearch)' -benchmem -benchtime=30x ./internal/app

# cold start (fresh data dir, bundled import) and warm start (reopen existing DB)
go test -tags sqlite_fts5 -run '^$' -bench 'Benchmark(ColdStart|WarmStart)$' -benchtime=1x -benchmem ./internal/app
```

Plain builds (without `-tags sqlite_fts5`) use the LIKE fallback and are expected to be slower on large
corpora; run the same search benchmarks without the tag if needed.

## Results

| Metric | Result |
|---|---|
| Cold start (fresh data dir, installs bundled packs, quick integrity check, migrations, modules) | 7.08 s (1 run) |
| SQLite DB after bundled import | 71.08 MB |
| Cold-start allocations | 443.4 MB total, 694,959 allocs |
| Warm start (existing DB, migrations skipped, quick check, modules start) | 1.99 s (1 run) |
| Warm-start allocations | 109.7 MB total, 12,366 allocs |
| Qur'an search (`"আল্লাহ"`, 10 results, FTS5) | 21.2 ms/op, 45.7 KB/op, 257 allocs/op |
| Hadith search (`"আল্লাহ"`, collection `bukhari`, 10 results, FTS5) | 58.3 ms/op, 61.0 KB/op, 244 allocs/op |

## Notes

- Optimization added during M24: `store.Open` now runs `PRAGMA quick_check` before migrations, and
  `store.Close` runs `PRAGMA quick_check` before `PRAGMA wal_checkpoint(TRUNCATE)` + `PRAGMA optimize`;
  the costs above include those checks.
- DB size per pack: bundled content after first-run import totals **71.08 MB** (quran-text ~1.3 MB zip +
  Bangla translation ~0.9 MB zip + Bukhari ar+bn ~8 MB zip + duas-core <0.2 MB zip, expanded into
  `quran_*`, `hadith_*`, `duas` tables and FTS indexes). Optional embedded packs (Zohurul Hoque,
  Muslim, Nawawi) are installed on demand from Settings → Content.
- Memory ceiling: warm start holds ~110 MB of cumulative allocations; search operations allocate under
  65 KB per call. No leak or regression was observed in the baseline runs.
- Android cold start on the x86_64 emulator (first-run import under WebView warm-up) took ~11 s; the
  bridge retries asset requests for up to 90 s (`WailsBridge.ASSET_WARMUP_WINDOW_MS`).
