-- Quran khatm tracker: reading and listening progress/completions are tracked separately.
-- Completions are kept permanently (lifetime history); only the in-progress surah list is recycled.

CREATE TABLE IF NOT EXISTS quran_tracker_cycles (
    mode       TEXT PRIMARY KEY CHECK (mode IN ('reading', 'listening')),
    cycle_id   INTEGER NOT NULL DEFAULT 1,
    started_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS quran_tracker_progress (
    mode         TEXT NOT NULL CHECK (mode IN ('reading', 'listening')),
    cycle_id     INTEGER NOT NULL,
    surah_id     INTEGER NOT NULL,
    completed_at TEXT NOT NULL,
    PRIMARY KEY (mode, cycle_id, surah_id)
);

CREATE TABLE IF NOT EXISTS quran_khatm_completions (
    id            INTEGER PRIMARY KEY AUTOINCREMENT,
    mode          TEXT NOT NULL CHECK (mode IN ('reading', 'listening')),
    cycle_id      INTEGER NOT NULL,
    started_at    TEXT NOT NULL,
    completed_at  TEXT NOT NULL,
    year          INTEGER NOT NULL,
    month         INTEGER NOT NULL,
    duration_days INTEGER NOT NULL DEFAULT 1,
    UNIQUE (mode, cycle_id)
);
CREATE INDEX IF NOT EXISTS idx_quran_khatm_period ON quran_khatm_completions(year, month, mode);

CREATE TABLE IF NOT EXISTS quran_tracker_settings (
    id                     INTEGER PRIMARY KEY CHECK (id = 1),
    reading_monthly_goal   INTEGER NOT NULL DEFAULT 1,
    listening_monthly_goal INTEGER NOT NULL DEFAULT 1,
    khatm_target_days      INTEGER NOT NULL DEFAULT 30,
    updated_at             TEXT NOT NULL
);
