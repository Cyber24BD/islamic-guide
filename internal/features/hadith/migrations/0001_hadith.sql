-- Hadith module schema. Collection/books/hadiths are written only by content packs.

CREATE TABLE IF NOT EXISTS hadith_collections (
    id             TEXT PRIMARY KEY,
    name_bn        TEXT NOT NULL,
    name_ar        TEXT NOT NULL DEFAULT '',
    author_bn      TEXT NOT NULL DEFAULT '',
    description_bn TEXT NOT NULL DEFAULT '',
    hadith_count   INTEGER NOT NULL DEFAULT 0,
    book_count     INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS hadith_books (
    collection_id TEXT NOT NULL,
    book_number   INTEGER NOT NULL,
    name_bn       TEXT NOT NULL,
    name_en       TEXT NOT NULL DEFAULT '',
    PRIMARY KEY (collection_id, book_number)
);

CREATE TABLE IF NOT EXISTS hadiths (
    collection_id TEXT NOT NULL,
    hadith_number TEXT NOT NULL,
    arabic_number TEXT NOT NULL DEFAULT '',
    book_number   INTEGER NOT NULL DEFAULT 0,
    text_ar       TEXT NOT NULL DEFAULT '',
    text_bn       TEXT NOT NULL DEFAULT '',
    text_bn_norm  TEXT NOT NULL DEFAULT '',
    grade         TEXT NOT NULL DEFAULT '',
    reference     TEXT NOT NULL DEFAULT '',
    PRIMARY KEY (collection_id, hadith_number)
);
CREATE INDEX IF NOT EXISTS idx_hadiths_book ON hadiths(collection_id, book_number);

CREATE TABLE IF NOT EXISTS hadith_bookmarks (
    id            INTEGER PRIMARY KEY AUTOINCREMENT,
    collection_id TEXT NOT NULL,
    hadith_number TEXT NOT NULL,
    note          TEXT NOT NULL DEFAULT '',
    created_at    TEXT NOT NULL,
    UNIQUE (collection_id, hadith_number)
);
