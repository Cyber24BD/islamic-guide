-- Daily ayah/hadith selection cache and per-date read/saved state.

CREATE TABLE IF NOT EXISTS daily_items (
    date       TEXT NOT NULL,
    kind       TEXT NOT NULL,
    ref_id     TEXT NOT NULL,
    created_at TEXT NOT NULL,
    PRIMARY KEY (date, kind)
);

CREATE TABLE IF NOT EXISTS daily_reads (
    date       TEXT NOT NULL,
    kind       TEXT NOT NULL,
    read_at    TEXT NOT NULL DEFAULT '',
    saved      INTEGER NOT NULL DEFAULT 0,
    updated_at TEXT NOT NULL,
    PRIMARY KEY (date, kind)
);
