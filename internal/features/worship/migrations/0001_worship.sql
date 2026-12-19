-- Worship tracker schema: checklist items, daily status, qaza ledger and habits.

CREATE TABLE IF NOT EXISTS worship_items (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    key        TEXT NOT NULL UNIQUE,
    title_bn   TEXT NOT NULL,
    kind       TEXT NOT NULL,
    category   TEXT NOT NULL,
    sort_order INTEGER NOT NULL DEFAULT 0,
    active     INTEGER NOT NULL DEFAULT 1
);

INSERT OR IGNORE INTO worship_items(key, title_bn, kind, category, sort_order) VALUES
    ('fajr_farz', 'ফজর', 'farz', 'prayer', 10),
    ('dhuhr_farz', 'যোহর', 'farz', 'prayer', 20),
    ('asr_farz', 'আসর', 'farz', 'prayer', 30),
    ('maghrib_farz', 'মাগরিব', 'farz', 'prayer', 40),
    ('isha_farz', 'এশা', 'farz', 'prayer', 50),
    ('fajr_sunnah', 'ফজরের সুন্নত (২ রাকাত)', 'sunnah', 'prayer', 60),
    ('dhuhr_sunnah_before', 'যোহরের আগের সুন্নত (৪ রাকাত)', 'sunnah', 'prayer', 70),
    ('dhuhr_sunnah_after', 'যোহরের পরের সুন্নত (২ রাকাত)', 'sunnah', 'prayer', 80),
    ('maghrib_sunnah', 'মাগরিবের সুন্নত (২ রাকাত)', 'sunnah', 'prayer', 90),
    ('isha_sunnah', 'এশার সুন্নত (২ রাকাত)', 'sunnah', 'prayer', 100),
    ('witr', 'বিতর (৩ রাকাত)', 'witr', 'prayer', 110),
    ('tilawat', 'কুরআন তিলাওয়াত', 'tilawat', 'quran', 120),
    ('zikr', 'সকাল-সন্ধ্যার যিকির', 'zikr', 'dhikr', 130),
    ('nafl_fast', 'নফল রোজা', 'fasting', 'fast', 140);

CREATE TABLE IF NOT EXISTS worship_day_status (
    date       TEXT NOT NULL,
    item_id    INTEGER NOT NULL,
    status     TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    PRIMARY KEY (date, item_id)
);

CREATE TABLE IF NOT EXISTS qaza_entries (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    prayer     TEXT NOT NULL,
    kind       TEXT NOT NULL DEFAULT 'farz',
    count      INTEGER NOT NULL CHECK (count > 0),
    note       TEXT NOT NULL DEFAULT '',
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS qaza_makeups (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    date       TEXT NOT NULL,
    prayer     TEXT NOT NULL,
    kind       TEXT NOT NULL,
    count      INTEGER NOT NULL CHECK (count > 0),
    created_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS habits (
    id           INTEGER PRIMARY KEY AUTOINCREMENT,
    name_bn      TEXT NOT NULL,
    icon         TEXT NOT NULL DEFAULT '',
    target_type  TEXT NOT NULL DEFAULT 'check',
    target_value INTEGER NOT NULL DEFAULT 1,
    schedule     TEXT NOT NULL DEFAULT 'daily',
    created_at   TEXT NOT NULL,
    updated_at   TEXT NOT NULL,
    archived_at  TEXT NOT NULL DEFAULT ''
);

CREATE TABLE IF NOT EXISTS habit_logs (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    habit_id   INTEGER NOT NULL REFERENCES habits(id) ON DELETE CASCADE,
    date       TEXT NOT NULL,
    value      INTEGER NOT NULL DEFAULT 1,
    note       TEXT NOT NULL DEFAULT '',
    created_at TEXT NOT NULL,
    UNIQUE (habit_id, date)
);

CREATE INDEX IF NOT EXISTS idx_habit_logs_date ON habit_logs(habit_id, date);
