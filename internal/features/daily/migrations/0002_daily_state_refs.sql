-- Track which item each read/saved state belongs to, so advancing the daily
-- pick shows the new item as unread/unsaved while preserving history.

ALTER TABLE daily_reads ADD COLUMN ref_id TEXT NOT NULL DEFAULT '';
ALTER TABLE daily_reads ADD COLUMN saved_ref TEXT NOT NULL DEFAULT '';
