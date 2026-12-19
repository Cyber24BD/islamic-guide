-- Hijri calendar schema: observance definitions and user events.

CREATE TABLE IF NOT EXISTS calendar_observances (
    id             INTEGER PRIMARY KEY AUTOINCREMENT,
    key            TEXT NOT NULL UNIQUE,
    title_bn       TEXT NOT NULL,
    description_bn TEXT NOT NULL DEFAULT '',
    hijri_month    INTEGER NOT NULL,
    hijri_day      INTEGER NOT NULL,
    kind           TEXT NOT NULL DEFAULT 'recommended',
    sort_order     INTEGER NOT NULL DEFAULT 0
);

INSERT OR IGNORE INTO calendar_observances(key, title_bn, description_bn, hijri_month, hijri_day, kind, sort_order) VALUES
    ('hijri_new_year', 'হিজরি নববর্ষ', 'নতুন হিজরি বর্ষের সূচনা।', 1, 1, 'observance', 10),
    ('ashura', 'আশুরা', 'মুহাররমের ১০ তারিখ। এই দিনের রোজা রাখা মুস্তাহাব।', 1, 10, 'recommended', 20),
    ('rabi_ul_awwal_12', 'পবিত্র میلাদুন্নবী', 'রবিউল আউয়ালের ১২ তারিখ; রাসূল (সা.)-এর জন্ম ও ওফাতের স্মরণ।', 3, 12, 'recommended', 30),
    ('shab_e_meraj', 'শবে মিরাজ', 'রজবের ২৭ তারিখের রাত; মিরাজের ঘটনা সংঘটিত হয়।', 7, 27, 'recommended', 40),
    ('shab_e_barat', 'শবে বরাত', 'শাবানের ১৫ তারিখের রাত; লাইলাতুন নিসফি মিন শাবান।', 8, 15, 'recommended', 50),
    ('ramadan_start', 'রমজান মাস শুরু', 'রমজান মাসের প্রথম দিন; সিয়াম শুরু।', 9, 1, 'month', 60),
    ('laylatul_qadr', 'লাইলাতুল কদর (সম্ভাব্য)', 'রমজানের ২৭তম রাত; বেজোড় রাতগুলোতে অনুসন্ধান করা হয়।', 9, 27, 'recommended', 70),
    ('eid_ul_fitr', 'ঈদুল ফিতর', 'শাওয়ালের ১ তারিখ; রমজানের শেষে ঈদ।', 10, 1, 'eid', 80),
    ('arafah', 'আরাফাহর দিন', 'জিলহজ্জের ৯ তারিখ; হজের গুরুত্বপূর্ণ দিন।', 12, 9, 'recommended', 90),
    ('eid_ul_adha', 'ঈদুল আযহা', 'জিলহজ্জের ১০ তারিখ; কুরবানির ঈদ।', 12, 10, 'eid', 100);

CREATE TABLE IF NOT EXISTS calendar_events (
    id                INTEGER PRIMARY KEY AUTOINCREMENT,
    title             TEXT NOT NULL,
    description       TEXT NOT NULL DEFAULT '',
    start_date        TEXT NOT NULL,
    start_time        TEXT NOT NULL DEFAULT '',
    end_date          TEXT NOT NULL,
    all_day           INTEGER NOT NULL DEFAULT 1,
    basis             TEXT NOT NULL DEFAULT 'gregorian',
    hijri_year        INTEGER NOT NULL DEFAULT 0,
    hijri_month       INTEGER NOT NULL DEFAULT 0,
    hijri_day         INTEGER NOT NULL DEFAULT 0,
    reminder_minutes  INTEGER NOT NULL DEFAULT 0,
    color             TEXT NOT NULL DEFAULT '',
    tag               TEXT NOT NULL DEFAULT '',
    reminder_sent_at  TEXT NOT NULL DEFAULT '',
    created_at        TEXT NOT NULL,
    updated_at        TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_calendar_events_start ON calendar_events(start_date, end_date);
