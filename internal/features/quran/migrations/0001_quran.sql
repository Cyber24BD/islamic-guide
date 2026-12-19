-- Quran module schema. Pack-owned tables are written only by the content importer.

CREATE TABLE IF NOT EXISTS surahs (
    id          INTEGER PRIMARY KEY,
    name_ar     TEXT NOT NULL,
    name_bn     TEXT NOT NULL,
    meaning_bn  TEXT NOT NULL DEFAULT '',
    revelation  TEXT NOT NULL DEFAULT '',
    ayah_count  INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS ayahs (
    surah_id     INTEGER NOT NULL,
    ayah         INTEGER NOT NULL,
    text_ar      TEXT NOT NULL,
    text_ar_norm TEXT NOT NULL DEFAULT '',
    PRIMARY KEY (surah_id, ayah)
);

CREATE TABLE IF NOT EXISTS quran_translations (
    translation_id TEXT NOT NULL,
    surah_id       INTEGER NOT NULL,
    ayah           INTEGER NOT NULL,
    text_bn        TEXT NOT NULL,
    text_norm      TEXT NOT NULL DEFAULT '',
    PRIMARY KEY (translation_id, surah_id, ayah)
);
CREATE INDEX IF NOT EXISTS idx_quran_translations_ayah ON quran_translations(surah_id, ayah);

CREATE TABLE IF NOT EXISTS quran_translation_meta (
    translation_id TEXT PRIMARY KEY,
    name_bn        TEXT NOT NULL,
    author         TEXT NOT NULL DEFAULT '',
    language       TEXT NOT NULL DEFAULT 'bn',
    source         TEXT NOT NULL DEFAULT '',
    license        TEXT NOT NULL DEFAULT '',
    is_default     INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS quran_tafsir (
    tafsir_id TEXT NOT NULL,
    surah_id  INTEGER NOT NULL,
    ayah      INTEGER NOT NULL,
    text_bn   TEXT NOT NULL,
    PRIMARY KEY (tafsir_id, surah_id, ayah)
);

CREATE TABLE IF NOT EXISTS quran_bookmarks (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    surah_id   INTEGER NOT NULL,
    ayah       INTEGER NOT NULL,
    note       TEXT NOT NULL DEFAULT '',
    created_at TEXT NOT NULL,
    UNIQUE (surah_id, ayah)
);

CREATE TABLE IF NOT EXISTS quran_last_read (
    id         INTEGER PRIMARY KEY CHECK (id = 1),
    surah_id   INTEGER NOT NULL,
    ayah       INTEGER NOT NULL,
    updated_at TEXT NOT NULL
);
