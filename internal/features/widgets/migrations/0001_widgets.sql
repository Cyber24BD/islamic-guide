-- Widgets module schema: one row per widget instance. Snapshots themselves are
-- regenerated JSON files under <dataDir>/widgets/ and are not stored in SQLite.

CREATE TABLE IF NOT EXISTS widget_instances (
    id              TEXT PRIMARY KEY,
    kind            TEXT NOT NULL,
    options_json    TEXT NOT NULL DEFAULT '{}',
    size            TEXT NOT NULL DEFAULT 'M',
    theme           TEXT NOT NULL DEFAULT 'system',
    position_json   TEXT NOT NULL DEFAULT '{}',
    enabled         INTEGER NOT NULL DEFAULT 1,
    created_at      TEXT NOT NULL,
    updated_at      TEXT NOT NULL,
    last_refresh_at TEXT NOT NULL DEFAULT ''
);

CREATE INDEX IF NOT EXISTS idx_widget_instances_kind ON widget_instances(kind, enabled);
