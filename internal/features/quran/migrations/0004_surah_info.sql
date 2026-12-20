-- Advanced surah introductions, revelation context, audience, themes and key parts.
-- Rows are owned by the bundled `quran-surah-info` content pack.

CREATE TABLE IF NOT EXISTS quran_surah_info (
    surah_id         INTEGER PRIMARY KEY,
    other_names_bn   TEXT NOT NULL DEFAULT '',
    revelation_order INTEGER NOT NULL DEFAULT 0,
    pages_bn         TEXT NOT NULL DEFAULT '',
    context_bn       TEXT NOT NULL DEFAULT '',
    reason_bn        TEXT NOT NULL DEFAULT '',
    audience_bn      TEXT NOT NULL DEFAULT '',
    central_theme_bn TEXT NOT NULL DEFAULT '',
    topics_json      TEXT NOT NULL DEFAULT '[]',
    stories_json     TEXT NOT NULL DEFAULT '[]',
    highlights_json  TEXT NOT NULL DEFAULT '[]',
    lessons_json     TEXT NOT NULL DEFAULT '[]',
    note_bn          TEXT NOT NULL DEFAULT '',
    sajdah_ayah     INTEGER NOT NULL DEFAULT 0
);
