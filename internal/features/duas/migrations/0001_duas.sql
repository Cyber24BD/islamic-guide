-- Duas & adhkar module schema.

CREATE TABLE IF NOT EXISTS dua_categories (
    id             INTEGER PRIMARY KEY,
    slug           TEXT NOT NULL UNIQUE,
    title_bn       TEXT NOT NULL,
    description_bn TEXT NOT NULL DEFAULT '',
    sort_order     INTEGER NOT NULL DEFAULT 0,
    icon           TEXT NOT NULL DEFAULT ''
);

CREATE TABLE IF NOT EXISTS duas (
    id                 INTEGER PRIMARY KEY,
    category_id        INTEGER NOT NULL,
    title_bn           TEXT NOT NULL,
    text_ar            TEXT NOT NULL,
    transliteration_bn TEXT NOT NULL DEFAULT '',
    meaning_bn         TEXT NOT NULL DEFAULT '',
    reference_bn       TEXT NOT NULL DEFAULT '',
    repeat_count       INTEGER NOT NULL DEFAULT 1,
    is_daily           INTEGER NOT NULL DEFAULT 0,
    daily_slot         TEXT NOT NULL DEFAULT '',
    sort_order         INTEGER NOT NULL DEFAULT 0
);
CREATE INDEX IF NOT EXISTS idx_duas_category ON duas(category_id, sort_order);

CREATE TABLE IF NOT EXISTS dua_bookmarks (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    dua_id     INTEGER NOT NULL UNIQUE,
    created_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS adhkar_daily_progress (
    date       TEXT NOT NULL,
    dua_id     INTEGER NOT NULL,
    completed  INTEGER NOT NULL DEFAULT 0,
    updated_at TEXT NOT NULL,
    PRIMARY KEY (date, dua_id)
);
