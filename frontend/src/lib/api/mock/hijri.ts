// Lightweight Hijri (tabular) + revised Bangla calendar helpers for the mock backend.
import { toBn } from "../../i18n/format";

export const HIJRI_MONTHS_BN = [
  "মুহাররম", "সফর", "রবিউল আউয়াল", "রবিউস সানি", "জমাদিউল আউয়াল", "জমাদিউস সানি",
  "রজব", "শাবান", "রমজান", "শাওয়াল", "জিলকদ", "জিলহজ্জ",
];

export const BANGLA_MONTHS_BN = [
  "বৈশাখ", "জ্যৈষ্ঠ", "আষাঢ়", "শ্রাবণ", "ভাদ্র", "আশ্বিন",
  "কার্তিক", "অগ্রহায়ণ", "পৌষ", "মাঘ", "ফাল্গুন", "চৈত্র",
];

export const WEEKDAYS_BN = ["রবিবার", "সোমবার", "মঙ্গলবার", "বুধবার", "বৃহস্পতিবার", "শুক্রবার", "শনিবার"];

export function pad2(n: number): string {
  return n < 10 ? `0${n}` : String(n);
}

export function toISO(d: Date): string {
  return `${d.getFullYear()}-${pad2(d.getMonth() + 1)}-${pad2(d.getDate())}`;
}

export function todayISO(): string {
  return toISO(new Date());
}

export function parseISO(date: string): Date {
  const [y, m, d] = date.slice(0, 10).split("-").map(Number);
  return new Date(y || 1970, (m || 1) - 1, d || 1);
}

export function addDays(date: string, days: number): string {
  const d = parseISO(date);
  d.setDate(d.getDate() + days);
  return toISO(d);
}

export function daysBetween(a: string, b: string): number {
  const da = Date.UTC(...(a.slice(0, 10).split("-").map(Number) as [number, number, number]));
  const db = Date.UTC(...(b.slice(0, 10).split("-").map(Number) as [number, number, number]));
  return Math.round((db - da) / 86400000);
}

export function isoWeekday(date: string): number {
  return parseISO(date).getDay();
}

export function weekdayBn(date: string): string {
  return WEEKDAYS_BN[isoWeekday(date)] ?? "";
}

// ---- Julian day helpers (Gregorian <-> JD) ----
function gregToJD(y: number, m: number, d: number): number {
  let a = Math.floor((14 - m) / 12);
  const yy = y + 4800 - a;
  const mm = m + 12 * a - 3;
  a = Math.floor((153 * mm + 2) / 5) + d + 365 * yy + Math.floor(yy / 4) - Math.floor(yy / 100) + Math.floor(yy / 400) - 32045;
  return a;
}

function jdToGreg(jd: number): [number, number, number] {
  const a = jd + 32044;
  const b = Math.floor((4 * a + 3) / 146097);
  const c = a - Math.floor((146097 * b) / 4);
  const d = Math.floor((4 * c + 3) / 1461);
  const e = c - Math.floor((1461 * d) / 4);
  const m = Math.floor((5 * e + 2) / 153);
  const day = e - Math.floor((153 * m + 2) / 5) + 1;
  const month = m + 3 - 12 * Math.floor(m / 10);
  const year = 100 * b + d - 4800 + Math.floor(m / 10);
  return [year, month, day];
}

function islamicToJD(y: number, m: number, d: number): number {
  return d + Math.ceil(29.5 * (m - 1)) + (y - 1) * 354 + Math.floor((3 + 11 * y) / 30) + 1948439.5 - 1;
}

function jdToIslamic(jd: number): [number, number, number] {
  const ijd = Math.floor(jd) + 0.5;
  const year = Math.floor((30 * (ijd - 1948439.5) + 10646) / 10631);
  const month = Math.min(12, Math.max(1, Math.ceil((ijd - (29 + islamicToJD(year, 1, 1))) / 29.5) + 1));
  const day = Math.floor(ijd - islamicToJD(year, month, 1)) + 1;
  return [year, month, day];
}

function toJD(date: string): number {
  const [y, m, d] = date.slice(0, 10).split("-").map(Number);
  return gregToJD(y, m, d);
}

export interface HijriParts {
  year: number;
  month: number;
  day: number;
  monthBn: string;
  weekdayBn: string;
  gregorian: string;
  banglaDate: string;
  formatted: string;
}

export function hijriParts(date: string, adjust = 0): HijriParts {
  const [year, month, day] = jdToIslamic(toJD(date) + adjust);
  const monthBn = HIJRI_MONTHS_BN[month - 1] ?? "";
  const wd = weekdayBn(date);
  const bn = banglaParts(date);
  return {
    year, month, day, monthBn, weekdayBn: wd, gregorian: date,
    banglaDate: bn.formatted,
    formatted: `${toBn(day)} ${monthBn}, ${toBn(year)} হিজরি`,
  };
}

export function hijriLabel(date: string, adjust = 0): string {
  const h = hijriParts(date, adjust);
  return `${h.day} ${h.monthBn} ${h.year} হিজরি`;
}

export function hijriToGregorian(year: number, month: number, day: number, adjust = 0): string {
  const jd = Math.floor(islamicToJD(year, month, day) - adjust + 0.5);
  const [y, m, d] = jdToGreg(jd);
  return `${y}-${pad2(m)}-${pad2(d)}`;
}

export function hijriMonthLength(year: number, month: number): number {
  const start = Math.floor(islamicToJD(year, month, 1) + 0.5);
  const next = month === 12 ? islamicToJD(year + 1, 1, 1) : islamicToJD(year, month + 1, 1);
  return Math.floor(next + 0.5) - start;
}

export interface BanglaParts {
  year: number;
  month: number;
  day: number;
  monthBn: string;
  weekdayBn: string;
  formatted: string;
}

export function banglaParts(date: string): BanglaParts {
  const dt = parseISO(date);
  const y = dt.getFullYear();
  const april14 = new Date(y, 3, 14);
  let startYear = y;
  if (dt.getTime() < april14.getTime()) startYear = y - 1;
  const offset = Math.floor((dt.getTime() - new Date(startYear, 3, 14).getTime()) / 86400000);
  // Falgun has 31 days in Gregorian leap years.
  const lengths = [31, 31, 31, 31, 31, 31, 30, 30, 30, 30, isLeapYear(startYear + 1) ? 31 : 30, 30];
  let rem = ((offset % 365) + 365) % 365;
  let month = 0;
  while (month < 11 && rem >= lengths[month]) {
    rem -= lengths[month];
    month++;
  }
  const monthBn = BANGLA_MONTHS_BN[month];
  const day = rem + 1;
  const year = startYear - 593;
  return {
    year, month: month + 1, day, monthBn, weekdayBn: weekdayBn(date),
    formatted: `${toBn(day)} ${monthBn}, ${toBn(year)} বঙ্গাব্দ`,
  };
}

function isLeapYear(y: number): boolean {
  return (y % 4 === 0 && y % 100 !== 0) || y % 400 === 0;
}
