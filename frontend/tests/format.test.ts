import { test } from "node:test";
import assert from "node:assert/strict";
import {
  addDays,
  countdownBn,
  formatBytes,
  formatClock,
  formatDateBn,
  formatLongDateBn,
  formatPlaybackTime,
  formatTimeShort,
  normalizeTimeInput,
  parseISODate,
  parseTimeToSeconds,
  percentBn,
  relativeBn,
  toBn,
  toEnDigits,
  weekdayBn,
} from "../src/lib/i18n/format.ts";

test("Bangla digits convert both ways", () => {
  assert.equal(toBn(1234567890), "১২৩৪৫৬৭৮৯০");
  assert.equal(toBn("1024"), "১০২৪");
  assert.equal(toEnDigits("০১২৩৪৫৬৭৮৯"), "0123456789");
});

test("dates format in Bangla", () => {
  assert.equal(formatDateBn("2026-12-20"), "২০ ডিসেম্বর ২০২৬");
  assert.equal(formatLongDateBn("2026-12-20"), "রবিবার, ২০ ডিসেম্বর ২০২৬");
  assert.equal(weekdayBn("2026-12-20"), "রবিবার");
  assert.deepEqual(parseISODate("2026-12-20"), { year: 2026, month: 12, day: 20, weekday: 0 });
  assert.equal(addDays("2026-12-31", 1), "2027-01-01");
  assert.equal(addDays("2026-03-01", -1), "2026-02-28");
});

test("prayer-friendly clock and short time", () => {
  assert.equal(formatClock("05:07"), "ভোর ৫:০৭");
  assert.equal(formatClock("11:58"), "সকাল ১১:৫৮");
  assert.equal(formatClock("13:05"), "দুপুর ১:০৫");
  assert.equal(formatClock("18:30"), "সন্ধ্যা ৬:৩০");
  assert.equal(formatClock("20:45"), "রাত ৮:৪৫");
  assert.equal(formatClock("00:10"), "রাত ১২:১০");
  assert.equal(formatTimeShort("17:16"), "৫:১৬");
});

test("relative days", () => {
  assert.equal(relativeBn("2026-12-20", "2026-12-20"), "আজ");
  assert.equal(relativeBn("2026-12-19", "2026-12-20"), "গতকাল");
  assert.equal(relativeBn("2026-12-21", "2026-12-20"), "আগামীকাল");
  assert.equal(relativeBn("2026-12-18", "2026-12-20"), "২ দিন আগে");
  assert.equal(relativeBn("2026-12-23", "2026-12-20"), "৩ দিন পরে");
});

test("bytes, countdown, percent", () => {
  assert.equal(formatBytes(0), "০ বাইট");
  assert.equal(formatBytes(512), "৫১২ বাইট");
  assert.equal(formatBytes(1536), "১.৫ কিলোবাইট");
  assert.equal(formatBytes(15.5 * 1024 * 1024), "১৫.৫ মেগাবাইট");
  assert.equal(countdownBn(3725), "১ ঘণ্টা ২ মিনিট");
  assert.equal(countdownBn(125), "২ মিনিট ৫ সেকেন্ড");
  assert.equal(countdownBn(42), "৪২ সেকেন্ড");
  assert.equal(percentBn(49.6), "৫০%");
});

test("time input helpers", () => {
  assert.equal(parseTimeToSeconds("01:30"), 5400);
  assert.equal(parseTimeToSeconds("০৫:০৭"), 18420);
  assert.equal(normalizeTimeInput("9:05"), "09:05");
  assert.equal(normalizeTimeInput("05:07"), "05:07");
});

test("playback clock formats minutes and hours", () => {
  assert.equal(formatPlaybackTime(0), "০:০০");
  assert.equal(formatPlaybackTime(67.9), "১:০৭");
  assert.equal(formatPlaybackTime(3729), "১:০২:০৯");
  assert.equal(formatPlaybackTime(Number.NaN), "০:০০");
});
