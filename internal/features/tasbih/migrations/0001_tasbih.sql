-- Tasbih module schema: dhikr presets and persisted counting sessions.

CREATE TABLE IF NOT EXISTS tasbih_presets (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    name_bn    TEXT NOT NULL,
    target     INTEGER NOT NULL DEFAULT 33,
    is_custom  INTEGER NOT NULL DEFAULT 0,
    sort_order INTEGER NOT NULL DEFAULT 0,
    created_at TEXT NOT NULL
);

INSERT OR IGNORE INTO tasbih_presets(id, name_bn, target, is_custom, sort_order, created_at) VALUES
    (1, 'সুবহানাল্লাহ', 33, 0, 1, '2026-01-01T00:00:00Z'),
    (2, 'আলহামদুলিল্লাহ', 33, 0, 2, '2026-01-01T00:00:00Z'),
    (3, 'আল্লাহু আকবার', 34, 0, 3, '2026-01-01T00:00:00Z'),
    (4, 'লা ইলাহা ইল্লাল্লাহ', 100, 0, 4, '2026-01-01T00:00:00Z'),
    (5, 'আস্তাগফিরুল্লাহ', 100, 0, 5, '2026-01-01T00:00:00Z'),
    (6, 'দরুদ শরিফ', 100, 0, 6, '2026-01-01T00:00:00Z');

CREATE TABLE IF NOT EXISTS tasbih_sessions (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    preset_id   INTEGER NOT NULL DEFAULT 0,
    dhikr_name  TEXT NOT NULL,
    count       INTEGER NOT NULL DEFAULT 0,
    target      INTEGER NOT NULL DEFAULT 33,
    started_at  TEXT NOT NULL,
    updated_at  TEXT NOT NULL,
    ended_at    TEXT NOT NULL DEFAULT ''
);

CREATE INDEX IF NOT EXISTS idx_tasbih_sessions_active ON tasbih_sessions(ended_at, started_at);
