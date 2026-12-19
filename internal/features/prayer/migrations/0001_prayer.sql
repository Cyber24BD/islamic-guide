-- Prayer module schema: single-row settings and user-saved locations.

CREATE TABLE IF NOT EXISTS prayer_settings (
    id                INTEGER PRIMARY KEY CHECK (id = 1),
    location_id       TEXT NOT NULL DEFAULT 'bd-dhaka',
    manual            INTEGER NOT NULL DEFAULT 0,
    name_bn           TEXT NOT NULL DEFAULT 'ঢাকা',
    name_en           TEXT NOT NULL DEFAULT 'Dhaka',
    lat               REAL NOT NULL DEFAULT 23.8103,
    lon               REAL NOT NULL DEFAULT 90.4125,
    timezone          TEXT NOT NULL DEFAULT 'Asia/Dhaka',
    method            TEXT NOT NULL DEFAULT 'ifb',
    fajr_angle        REAL NOT NULL DEFAULT 18.5,
    isha_angle        REAL NOT NULL DEFAULT 18.5,
    isha_minutes      INTEGER NOT NULL DEFAULT 0,
    imsak_offset      INTEGER NOT NULL DEFAULT 10,
    maghrib_delay     INTEGER NOT NULL DEFAULT 0,
    madhab            TEXT NOT NULL DEFAULT 'hanafi',
    high_lat          TEXT NOT NULL DEFAULT 'angle_based',
    adjustments_json  TEXT NOT NULL DEFAULT '{}',
    reminders_json    TEXT NOT NULL DEFAULT '',
    updated_at        TEXT NOT NULL DEFAULT ''
);

INSERT OR IGNORE INTO prayer_settings(id) VALUES (1);

CREATE TABLE IF NOT EXISTS prayer_locations (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    name_bn    TEXT NOT NULL,
    name_en    TEXT NOT NULL DEFAULT '',
    lat        REAL NOT NULL,
    lon        REAL NOT NULL,
    timezone   TEXT NOT NULL DEFAULT 'Asia/Dhaka',
    created_at TEXT NOT NULL
);
