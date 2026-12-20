// Display formatting helpers: Bangla digits, dates, times, relative time and bytes.
const BN_DIGITS = "০১২৩৪৫৬৭৮৯";
const EN_DIGITS = "0123456789";

export const BN_MONTHS = [
  "জানুয়ারি", "ফেব্রুয়ারি", "মার্চ", "এপ্রিল", "মে", "জুন",
  "জুলাই", "আগস্ট", "সেপ্টেম্বর", "অক্টোবর", "নভেম্বর", "ডিসেম্বর",
];
export const BN_WEEKDAYS = ["রবিবার", "সোমবার", "মঙ্গলবার", "বুধবার", "বৃহস্পতিবার", "শুক্রবার", "শনিবার"];
const BN_WEEKDAYS_SHORT = ["রবি", "সোম", "মঙ্গল", "বুধ", "বৃহঃ", "শুক্র", "শনি"];

export function toBn(value: string | number): string {
  return String(value).replace(/[0-9]/g, (d) => BN_DIGITS[Number(d)]);
}

export function toEnDigits(value: string): string {
  return value.replace(/[০-৯]/g, (d) => EN_DIGITS[BN_DIGITS.indexOf(d)]);
}

export function bnInt(value: number): string {
  const n = Number.isFinite(value) ? Math.round(value) : 0;
  return toBn(n.toLocaleString("en-US"));
}

export function bnFloat(value: number, digits = 1): string {
  if (!Number.isFinite(value)) return toBn("0");
  return toBn(value.toFixed(digits));
}

export function pad2(n: number): string {
  return n < 10 ? `0${n}` : String(n);
}

/** Converts a Date or ISO string into YYYY-MM-DD in the given IANA timezone. */
export function isoDate(value: Date | string = new Date(), timeZone?: string): string {
  if (typeof value === "string" && /^\d{4}-\d{2}-\d{2}$/.test(value)) return value;
  const d = typeof value === "string" ? new Date(value) : value;
  if (Number.isNaN(d.getTime())) return String(value).slice(0, 10);
  if (timeZone) {
    try {
      return new Intl.DateTimeFormat("en-CA", { timeZone, year: "numeric", month: "2-digit", day: "2-digit" }).format(d);
    } catch {
      /* fall through to local */
    }
  }
  return `${d.getFullYear()}-${pad2(d.getMonth() + 1)}-${pad2(d.getDate())}`;
}

export function addDays(date: string, days: number): string {
  const [y, m, d] = date.split("-").map(Number);
  const dt = new Date(Date.UTC(y || 1970, (m || 1) - 1, d || 1));
  dt.setUTCDate(dt.getUTCDate() + days);
  return `${dt.getUTCFullYear()}-${pad2(dt.getUTCMonth() + 1)}-${pad2(dt.getUTCDate())}`;
}

export interface DateParts {
  year: number;
  month: number;
  day: number;
  weekday: number;
}

export function parseISODate(date: string): DateParts {
  const [y, m, d] = (date || "").slice(0, 10).split("-").map(Number);
  const dt = new Date(Date.UTC(y || 1970, (m || 1) - 1, d || 1));
  return { year: dt.getUTCFullYear(), month: dt.getUTCMonth() + 1, day: dt.getUTCDate(), weekday: dt.getUTCDay() };
}

/** "২০ ডিসেম্বর ২০২৬" */
export function formatDateBn(date: string | Date): string {
  if (!date) return "";
  let iso: string;
  if (typeof date === "string" && /^\d{4}-\d{2}-\d{2}/.test(date)) iso = date.slice(0, 10);
  else iso = isoDate(date);
  const p = parseISODate(iso);
  if (!p.year) return String(date);
  return `${toBn(p.day)} ${BN_MONTHS[p.month - 1]} ${toBn(p.year)}`;
}

/** "রবিবার, ২০ ডিসেম্বর ২০২৬" */
export function formatLongDateBn(date: string | Date): string {
  if (!date) return "";
  const iso = typeof date === "string" ? date.slice(0, 10) : isoDate(date);
  const p = parseISODate(iso);
  return `${BN_WEEKDAYS[p.weekday]}, ${formatDateBn(iso)}`;
}

export function weekdayBn(date: string): string {
  return BN_WEEKDAYS[parseISODate(date).weekday] || "";
}

export function weekdayShortBn(date: string): string {
  return BN_WEEKDAYS_SHORT[parseISODate(date).weekday] || "";
}

export function monthNameBn(month: number): string {
  return BN_MONTHS[((month - 1) % 12 + 12) % 12];
}

function dayPeriod(hour24: number): string {
  if (hour24 < 4) return "রাত";
  if (hour24 < 6) return "ভোর";
  if (hour24 < 12) return "সকাল";
  if (hour24 < 16) return "দুপুর";
  if (hour24 < 18) return "বিকাল";
  if (hour24 < 19) return "সন্ধ্যা";
  return "রাত";
}

/** Prayer-time friendly 12h clock: "ভোর ৫:০১" */
export function formatClock(hhmm: string): string {
  if (!hhmm) return "";
  const [hRaw, mRaw] = toEnDigits(hhmm).split(":").map(Number);
  if (Number.isNaN(hRaw) || Number.isNaN(mRaw)) return hhmm;
  const h = ((hRaw % 24) + 24) % 24;
  const h12 = h % 12 === 0 ? 12 : h % 12;
  return `${dayPeriod(h)} ${toBn(h12)}:${toBn(pad2(mRaw))}`;
}

/** Short 12h clock: "৫:০১" */
export function formatTimeShort(hhmm: string): string {
  if (!hhmm) return "";
  const [hRaw, mRaw] = toEnDigits(hhmm).split(":").map(Number);
  if (Number.isNaN(hRaw) || Number.isNaN(mRaw)) return hhmm;
  const h = ((hRaw % 24) + 24) % 24;
  const h12 = h % 12 === 0 ? 12 : h % 12;
  return `${toBn(h12)}:${toBn(pad2(mRaw))}`;
}

/** Converts RFC3339 or epoch seconds into local HH:MM. */
export function localHHMM(iso?: string): string {
  if (!iso) return "";
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return "";
  return `${pad2(d.getHours())}:${pad2(d.getMinutes())}`;
}

export function formatDateTimeBn(iso: string): string {
  if (!iso) return "";
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return formatDateBn(iso);
  return `${formatDateBn(isoDate(d))} · ${toBn(pad2(d.getHours()))}:${toBn(pad2(d.getMinutes()))}`;
}

export function relativeBn(iso: string, today = isoDate()): string {
  if (!iso) return "";
  const date = iso.slice(0, 10);
  if (date === today) return "আজ";
  if (date === addDays(today, -1)) return "গতকাল";
  if (date === addDays(today, 1)) return "আগামীকাল";
  const diffMs = new Date(today + "T00:00:00Z").getTime() - new Date(date + "T00:00:00Z").getTime();
  const days = Math.round(diffMs / 86400000);
  if (days > 1 && days < 30) return `${toBn(days)} দিন আগে`;
  if (days < -1 && days > -30) return `${toBn(-days)} দিন পরে`;
  return formatDateBn(date);
}

export function formatBytes(bytes: number): string {
  if (!Number.isFinite(bytes) || bytes <= 0) return `${toBn(0)} বাইট`;
  if (bytes < 1024) return `${toBn(Math.round(bytes))} বাইট`;
  if (bytes < 1024 * 1024) return `${toBn((bytes / 1024).toFixed(1))} কিলোবাইট`;
  if (bytes < 1024 * 1024 * 1024) return `${toBn((bytes / (1024 * 1024)).toFixed(1))} মেগাবাইট`;
  return `${toBn((bytes / (1024 * 1024 * 1024)).toFixed(2))} গিগাবাইট`;
}

export function countdownBn(totalSeconds: number): string {
  const s = Math.max(0, Math.floor(totalSeconds));
  const h = Math.floor(s / 3600);
  const m = Math.floor((s % 3600) / 60);
  const sec = s % 60;
  if (h > 0) return `${toBn(h)} ঘণ্টা ${toBn(m)} মিনিট`;
  if (m > 0) return `${toBn(m)} মিনিট ${toBn(sec)} সেকেন্ড`;
  return `${toBn(sec)} সেকেন্ড`;
}

/** Playback clock: "৩:০৭" or "১:০২:০৯". */
export function formatPlaybackTime(seconds: number): string {
  const s = Math.max(0, Math.floor(Number.isFinite(seconds) ? seconds : 0));
  const h = Math.floor(s / 3600);
  const m = Math.floor((s % 3600) / 60);
  const sec = s % 60;
  if (h > 0) return `${toBn(h)}:${toBn(pad2(m))}:${toBn(pad2(sec))}`;
  return `${toBn(m)}:${toBn(pad2(sec))}`;
}

export function hijriLabel(n: number): string {
  return toBn(n);
}

export function percentBn(p: number): string {
  return `${toBn(Math.round(Number.isFinite(p) ? p : 0))}%`;
}

export function parseTimeToSeconds(hhmm: string): number {
  const [h, m] = toEnDigits(hhmm || "").split(":").map(Number);
  if (Number.isNaN(h) || Number.isNaN(m)) return 0;
  return h * 3600 + m * 60;
}

export function normalizeTimeInput(value: string): string {
  const digits = toEnDigits(value).replace(/[^\d:]/g, "");
  if (/^\d{1,2}:\d{2}$/.test(digits)) {
    const [h, m] = digits.split(":");
    return `${pad2(Number(h))}:${m}`;
  }
  return value;
}
