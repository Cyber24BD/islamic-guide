-- Cached Quran recitation downloads (audio files live under content/audio/quran/).

CREATE TABLE IF NOT EXISTS quran_audio_downloads (
    reciter_id    TEXT NOT NULL,
    surah_id      INTEGER NOT NULL,
    source_url    TEXT NOT NULL,
    size_bytes    INTEGER NOT NULL DEFAULT 0,
    downloaded_at TEXT NOT NULL,
    PRIMARY KEY (reciter_id, surah_id)
);
