-- User-authored duas kept separate from pack content so pack upgrades never replace them.

CREATE TABLE IF NOT EXISTS custom_duas (
    id                 INTEGER PRIMARY KEY,
    title_bn           TEXT NOT NULL,
    text_ar            TEXT NOT NULL DEFAULT '',
    transliteration_bn TEXT NOT NULL DEFAULT '',
    meaning_bn         TEXT NOT NULL DEFAULT '',
    reference_bn       TEXT NOT NULL DEFAULT '',
    repeat_count       INTEGER NOT NULL DEFAULT 1,
    created_at         TEXT NOT NULL,
    updated_at         TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_custom_duas_updated ON custom_duas(updated_at DESC, id DESC);
