// Mock handlers: Prayer times, Qibla, and the Hijri/Gregorian calendar.
import { cities, methods, observances as obsSeed } from "./data-deen";
import {
  addDays, banglaParts, hijriMonthLength, hijriParts, hijriToGregorian, HIJRI_MONTHS_BN,
  isoWeekday, pad2, parseISO, toISO, todayISO, weekdayBn,
} from "./hijri";
import { hijriAdjustment, nowISO, settings, today } from "./state";

type Handler = (args: any[]) => unknown;

// ---------- Prayer state ----------
const city0 = cities[0];
const prayerState = {
  locationId: city0.id,
  manual: false,
  nameBn: city0.nameBn,
  nameEn: city0.nameEn,
  lat: city0.lat,
  lon: city0.lon,
  timezone: city0.timezone,
  method: "ifb",
  fajrAngle: 18,
  ishaAngle: 18,
  ishaMinutes: 0,
  imsakOffset: 10,
  maghribDelay: 0,
  madhab: "hanafi",
  highLat: "angle_based",
  adjustments: { imsak: 0, fajr: 0, sunrise: 0, dhuhr: 0, asr: 0, maghrib: 0, isha: 0, midnight: 0 } as Record<string, number>,
  reminders: {
    fajr: { enabled: true, offsetMin: 10 },
    dhuhr: { enabled: false, offsetMin: 10 },
    asr: { enabled: false, offsetMin: 10 },
    maghrib: { enabled: true, offsetMin: 10 },
    isha: { enabled: false, offsetMin: 10 },
  } as Record<string, { enabled: boolean; offsetMin: number }>,
  updatedAt: nowISO(),
};

function currentMethod() {
  return methods.find((m) => m.id === prayerState.method) ?? methods[0];
}

function prayerSettingsOut() {
  return { ...prayerState, adjustments: { ...prayerState.adjustments }, reminders: { ...prayerState.reminders }, methodNameBn: currentMethod().nameBn };
}

function hhmm(total: number): string {
  const m = ((Math.round(total) % 1440) + 1440) % 1440;
  return `${pad2(Math.floor(m / 60))}:${pad2(m % 60)}`;
}

function toMinutes(s: string): number {
  const [h, m] = s.split(":").map(Number);
  return (h || 0) * 60 + (m || 0);
}

/** Deterministic, plausible prayer times for the selected city + date. */
export function computeDayTimes(date: string) {
  const dt = parseISO(date);
  const start = new Date(dt.getFullYear(), 0, 0);
  const doy = Math.floor((dt.getTime() - start.getTime()) / 86400000);
  // Dhaka baseline (mid-December ≈ base); longer days in summer.
  const seasonal = Math.sin((2 * Math.PI * (doy - 172)) / 365);
  const geoOffset = (prayerState.lon - 90.4125) * 4 + (23.81 - prayerState.lat) * 1.6;
  const method = currentMethod();
  const fajrShift = (18 - (prayerState.fajrAngle || method.fajrAngle)) * 3;
  const ishaBase = prayerState.ishaMinutes > 0
    ? toMinutes("17:16") - 15 * seasonal + prayerState.ishaMinutes
    : 18 * 60 + 30 + 8 * seasonal + (18 - (prayerState.ishaAngle || method.ishaAngle)) * 3;
  const raw: Record<string, number> = {
    imsak: 297 - 12 * seasonal,
    fajr: 307 - 12 * seasonal + fajrShift,
    sunrise: 391 - 22 * seasonal,
    dhuhr: 718 - 2 * seasonal,
    asr: 918 - 26 * seasonal,
    sunset: 1036 - 26 * seasonal,
    maghrib: 1036 - 26 * seasonal,
    isha: ishaBase - 12 * seasonal,
  };
  const adj = prayerState.adjustments;
  const out: Record<string, string> = {};
  for (const k of ["imsak", "fajr", "sunrise", "dhuhr", "asr", "sunset", "maghrib", "isha"]) {
    out[k] = hhmm(raw[k] + geoOffset + ae(k, adj));
  }
  const maghribMin = toMinutes(out.maghrib);
  const fajrMin = toMinutes(out.fajr);
  const nextFajr = fajrMin <= maghribMin ? fajrMin + 1440 : fajrMin;
  const night = nextFajr - maghribMin;
  out.midnight = hhmm(maghribMin + night / 2);
  out.firstThird = hhmm(maghribMin + night / 3);
  out.lastThird = hhmm(maghribMin + (2 * night) / 3);
  return { date, imsak: out.imsak, fajr: out.fajr, sunrise: out.sunrise, dhuhr: out.dhuhr, asr: out.asr, sunset: out.sunset, maghrib: out.maghrib, isha: out.isha, midnight: out.midnight, firstThird: out.firstThird, lastThird: out.lastThird };
}

function ae(k: string, adj: Record<string, number>): number {
  const v = Number(adj[k] ?? 0);
  return Number.isFinite(v) ? v : 0;
}

const PRAYER_NAMES: [string, string][] = [["fajr", "ফজর"], ["dhuhr", "যোহর"], ["asr", "আসর"], ["maghrib", "মাগরিব"], ["isha", "এশা"]];

export function nextPrayerInfo() {
  const now = new Date();
  const nowMin = now.getHours() * 60 + now.getMinutes() + now.getSeconds() / 60;
  const t = computeDayTimes(todayISO());
  for (const [key, nameBn] of PRAYER_NAMES) {
    const m = toMinutes(t[key as keyof typeof t] as string);
    if (m > nowMin) {
      return { prayer: key, nameBn, date: t.date, time: t[key as keyof typeof t] as string, remainingSeconds: Math.max(0, Math.round((m - nowMin) * 60)), tomorrow: false, timezone: prayerState.timezone };
    }
  }
  const tm = addDays(t.date, 1);
  const tt = computeDayTimes(tm);
  const m = toMinutes(tt.fajr);
  return { prayer: "fajr", nameBn: "ফজর", date: tm, time: tt.fajr, remainingSeconds: Math.max(0, Math.round((1440 - nowMin + m) * 60)), tomorrow: true, timezone: prayerState.timezone };
}

export function qiblaFor(lat: number, lon: number) {
  const kLat = (21.4225 * Math.PI) / 180;
  const kLon = (39.8262 * Math.PI) / 180;
  const pLat = (lat * Math.PI) / 180;
  const pLon = (lon * Math.PI) / 180;
  const dLon = kLon - pLon;
  const y = Math.sin(dLon) * Math.cos(kLat);
  const x = Math.cos(pLat) * Math.sin(kLat) - Math.sin(pLat) * Math.cos(kLat) * Math.cos(dLon);
  const bearing = ((Math.atan2(y, x) * 180) / Math.PI + 360) % 360;
  const R = 6371.0088;
  const dLat = kLat - pLat;
  const a = Math.sin(dLat / 2) ** 2 + Math.cos(pLat) * Math.cos(kLat) * Math.sin(dLon / 2) ** 2;
  const distance = Math.round(2 * R * Math.asin(Math.min(1, Math.sqrt(a))));
  return { bearing: Math.round(bearing * 10) / 10, distanceKm: distance, locationName: prayerState.nameBn, lat, lon };
}

function applyMethodArgs(method: string, madhab: string, highLat: string, fa: number | null, ia: number | null, im: number | null) {
  const m = methods.find((x) => x.id === method) ?? methods[0];
  prayerState.method = m.id;
  prayerState.fajrAngle = fa != null ? Number(fa) : m.fajrAngle;
  prayerState.ishaAngle = ia != null ? Number(ia) : m.ishaAngle;
  prayerState.ishaMinutes = im != null ? Number(im) : m.ishaMinutes;
  prayerState.madhab = ["hanafi", "shafi"].includes(madhab) ? madhab : m.madhab;
  prayerState.highLat = ["none", "middle_of_night", "one_seventh", "angle_based"].includes(highLat) ? highLat : "angle_based";
  prayerState.updatedAt = nowISO();
  return prayerSettingsOut();
}

const prayerHandlers: Record<string, Handler> = {
  "PrayerService.GetSettings": () => prayerSettingsOut(),
  "PrayerService.GetTimes": ([date]) => computeDayTimes(String(date || today())),
  "PrayerService.GetMonth": ([y, m]) => {
    const year = Number(y) || new Date().getFullYear();
    const month = Number(m) || new Date().getMonth() + 1;
    const len = new Date(year, month, 0).getDate();
    const out = [];
    for (let d = 1; d <= len; d++) out.push(computeDayTimes(`${year}-${pad2(month)}-${pad2(d)}`));
    return out;
  },
  "PrayerService.GetNextPrayer": () => nextPrayerInfo(),
  "PrayerService.GetQibla": () => qiblaFor(prayerState.lat, prayerState.lon),
  "PrayerService.QiblaAt": ([lat, lon]) => qiblaFor(Number(lat), Number(lon)),
  "PrayerService.MethodList": () => methods,
  "PrayerService.ListCities": ([q]) => {
    const needle = String(q ?? "").trim().toLowerCase();
    return needle ? cities.filter((c) => c.nameBn.toLowerCase().includes(needle) || c.nameEn.toLowerCase().includes(needle) || c.countryBn.includes(needle)) : cities;
  },
  "PrayerService.SetLocationCity": ([id]) => {
    const c = cities.find((x) => x.id === String(id));
    if (!c) throw new Error("prayer: city not found");
    Object.assign(prayerState, { locationId: c.id, manual: false, nameBn: c.nameBn, nameEn: c.nameEn, lat: c.lat, lon: c.lon, timezone: c.timezone, updatedAt: nowISO() });
    return prayerSettingsOut();
  },
  "PrayerService.SetManualLocation": ([nameBn, lat, lon, tz]) => {
    Object.assign(prayerState, { locationId: "manual", manual: true, nameBn: String(nameBn || "নিজের অবস্থান"), nameEn: String(nameBn || "Custom"), lat: Number(lat) || 23.81, lon: Number(lon) || 90.41, timezone: String(tz || "Asia/Dhaka"), updatedAt: nowISO() });
    return prayerSettingsOut();
  },
  "PrayerService.SetMethod": ([method, madhab, highLat, fa, ia, im]) => applyMethodArgs(String(method), String(madhab), String(highLat), fa, ia, im),
  "PrayerService.SetAdjustments": ([adj]) => {
    for (const k of Object.keys(prayerState.adjustments)) prayerState.adjustments[k] = Number(adj?.[k]) || 0;
    prayerState.updatedAt = nowISO();
    return prayerSettingsOut();
  },
  "PrayerService.SetReminders": ([rem]) => {
    for (const [k, v] of Object.entries(rem ?? {})) {
      prayerState.reminders[k] = { enabled: Boolean((v as any)?.enabled), offsetMin: Number((v as any)?.offsetMin) || 0 };
    }
    prayerState.updatedAt = nowISO();
    return prayerSettingsOut();
  },
};

// ---------- Calendar ----------
interface CalEvent {
  id: number; title: string; description: string; startDate: string; startTime: string; endDate: string;
  allDay: boolean; basis: string; hijriYear: number; hijriMonth: number; hijriDay: number;
  reminderMinutes: number; color: string; tag: string; createdAt: string; updatedAt: string;
}

const calEvents: CalEvent[] = [];
let nextEventId = 1;

function addCalendarEvent(inp: any): CalEvent {
  const adj = hijriAdjustment();
  const startDate = String(inp?.startDate || todayISO());
  let g = startDate;
  if (inp?.basis === "hijri" && inp?.hijriYear && inp?.hijriMonth && inp?.hijriDay) {
    g = hijriToGregorian(Number(inp.hijriYear), Number(inp.hijriMonth), Number(inp.hijriDay), adj);
  }
  const hp = hijriParts(g, adj);
  const ev: CalEvent = {
    id: nextEventId++, title: String(inp?.title || "নতুন ইভেন্ট"), description: String(inp?.description || ""),
    startDate: g, startTime: String(inp?.startTime || ""), endDate: String(inp?.endDate || g),
    allDay: inp?.allDay !== false, basis: inp?.basis === "hijri" ? "hijri" : "gregorian",
    hijriYear: hp.year, hijriMonth: hp.month, hijriDay: hp.day,
    reminderMinutes: Number(inp?.reminderMinutes) || 0, color: String(inp?.color || "primary"),
    tag: String(inp?.tag || ""), createdAt: nowISO(), updatedAt: nowISO(),
  };
  calEvents.push(ev);
  return ev;
}

// Seed a couple of sample events so the calendar looks alive in preview.
{
  const t = todayISO();
  calEvents.push(
    { id: nextEventId++, title: "সাপ্তাহিক পারিবারিক আলোচনা", description: "পরিবারের সাথে সাপ্তাহিক দ্বীনি আলোচনা।", startDate: addDays(t, 2), startTime: "19:30", endDate: addDays(t, 2), allDay: false, basis: "gregorian", hijriYear: 0, hijriMonth: 0, hijriDay: 0, reminderMinutes: 30, color: "primary", tag: "পরিবার", createdAt: nowISO(), updatedAt: nowISO() },
    { id: nextEventId++, title: "রোজার নিয়ত ও প্রস্তুতি", description: "ঐচ্ছিক নফল রোজার প্রস্তুতি।", startDate: addDays(t, 5), startTime: "", endDate: addDays(t, 5), allDay: true, basis: "gregorian", hijriYear: 0, hijriMonth: 0, hijriDay: 0, reminderMinutes: 60, color: "accent", tag: "ইবাদত", createdAt: nowISO(), updatedAt: nowISO() },
  );
}

function observanceOn(date: string, adj: number) {
  const hp = hijriParts(date, adj);
  return obsSeed
    .filter((o) => o.hijriMonth === hp.month && o.hijriDay === hp.day)
    .map((o) => ({ ...o, hijriYear: hp.year, gregorianDate: date, weekdayBn: hp.weekdayBn }));
}

function observancesForYear(hijriYear: number) {
  const adj = hijriAdjustment();
  return obsSeed.map((o) => {
    const g = hijriToGregorian(hijriYear, o.hijriMonth, o.hijriDay, adj);
    return { ...o, hijriYear, gregorianDate: g, weekdayBn: weekdayBn(g) };
  });
}

const GREG_MONTHS_BN = ["জানুয়ারি", "ফেব্রুয়ারি", "মার্চ", "এপ্রিল", "মে", "জুন", "জুলাই", "আগস্ট", "সেপ্টেম্বর", "অক্টোবর", "নভেম্বর", "ডিসেম্বর"];

function eventsOnDate(date: string): CalEvent[] {
  return calEvents.filter((e) => e.startDate <= date && (e.endDate || e.startDate) >= date);
}

function hijriDateObj(date: string) {
  const hp = hijriParts(date, hijriAdjustment());
  const bn = banglaParts(date);
  return { year: hp.year, month: hp.month, day: hp.day, monthBn: hp.monthBn, weekdayBn: hp.weekdayBn, formatted: hp.formatted, gregorian: date, banglaDate: bn.formatted };
}

const calendarHandlers: Record<string, Handler> = {
  "CalendarService.HijriToday": () => hijriDateObj(today()),
  "CalendarService.HijriAdjustment": () => hijriAdjustment(),
  "CalendarService.SetHijriAdjustment": ([days]) => {
    settings.hijri_adjustment = String(Math.max(-2, Math.min(2, Math.trunc(Number(days) || 0))));
    return null;
  },
  "CalendarService.ConvertDate": ([date, from]) => {
    const adj = hijriAdjustment();
    let g = String(date);
    if (from === "hijri") {
      const [y, m, d] = String(date).split("-").map(Number);
      g = hijriToGregorian(y, m, d, adj);
    }
    return { gregorian: g, hijri: hijriDateObj(g), bangla: banglaParts(g), weekdayBn: weekdayBn(g), observances: observanceOn(g, adj) };
  },
  "CalendarService.ListObservances": ([year]) => observancesForYear(Number(year) || hijriParts(today(), hijriAdjustment()).year),
  "CalendarService.MonthView": ([hy, hm]) => {
    const year = Number(hy) || hijriParts(today(), hijriAdjustment()).year;
    const month = Math.min(12, Math.max(1, Number(hm) || 1));
    const adj = hijriAdjustment();
    const len = hijriMonthLength(year, month);
    const t = today();
    const days = [];
    for (let d = 1; d <= len; d++) {
      const g = hijriToGregorian(year, month, d, adj);
      const bn = banglaParts(g);
      const wd = isoWeekday(g);
      days.push({
        hijriDay: d, gregorian: g, weekday: wd, weekdayBn: weekdayBn(g), banglaDay: bn.day, banglaMonthBn: bn.monthBn,
        banglaDate: bn.formatted, isToday: g === t, isFriday: wd === 5, observances: observanceOn(g, adj), eventCount: eventsOnDate(g).length,
      });
    }
    return {
      hijriYear: year, hijriMonth: month, monthBn: HIJRI_MONTHS_BN[month - 1], days,
      prevYear: month === 1 ? year - 1 : year, prevMonth: month === 1 ? 12 : month - 1,
      nextYear: month === 12 ? year + 1 : year, nextMonth: month === 12 ? 1 : month + 1,
    };
  },
  "CalendarService.GregorianMonthView": ([y, m]) => {
    const year = Number(y) || new Date().getFullYear();
    const month = Math.min(12, Math.max(1, Number(m) || 1));
    const adj = hijriAdjustment();
    const len = new Date(year, month, 0).getDate();
    const t = today();
    const days = [];
    for (let d = 1; d <= len; d++) {
      const g = `${year}-${pad2(month)}-${pad2(d)}`;
      const hp = hijriParts(g, adj);
      const bn = banglaParts(g);
      const wd = isoWeekday(g);
      days.push({
        date: g, day: d, weekday: wd, weekdayBn: weekdayBn(g), hijriDay: hp.day, hijriMonth: hp.month,
        hijriMonthBn: hp.monthBn, hijriYear: hp.year, hijriLabel: `${hp.day} ${hp.monthBn}`, banglaDate: bn.formatted,
        isToday: g === t, isFriday: wd === 5, observances: observanceOn(g, adj), eventCount: eventsOnDate(g).length,
      });
    }
    return { year, month, monthBn: GREG_MONTHS_BN[month - 1], days };
  },
  "CalendarService.ListEvents": ([from, to]) => calEvents.filter((e) => e.startDate <= String(to) && (e.endDate || e.startDate) >= String(from)).sort((a, b) => a.startDate.localeCompare(b.startDate)),
  "CalendarService.EventsOn": ([date]) => eventsOnDate(String(date)),
  "CalendarService.Upcoming": ([limit]) => calEvents.filter((e) => (e.endDate || e.startDate) >= todayISO()).sort((a, b) => a.startDate.localeCompare(b.startDate)).slice(0, Number(limit) || 5),
  "CalendarService.GetEvent": ([id]) => {
    const ev = calEvents.find((e) => e.id === Number(id));
    if (!ev) throw new Error("calendar: event not found");
    return ev;
  },
  "CalendarService.CreateEvent": ([inp]) => addCalendarEvent(inp),
  "CalendarService.UpdateEvent": ([id, inp]) => {
    const ev = calEvents.find((e) => e.id === Number(id));
    if (!ev) throw new Error("calendar: event not found");
    const next = addCalendarEvent(inp);
    Object.assign(ev, next, { id: ev.id, createdAt: ev.createdAt });
    calEvents.pop();
    return ev;
  },
  "CalendarService.DeleteEvent": ([id]) => {
    const i = calEvents.findIndex((e) => e.id === Number(id));
    if (i < 0) throw new Error("calendar: event not found");
    calEvents.splice(i, 1);
    return null;
  },
};

export const prayerCalendarHandlers: Record<string, Handler> = {
  ...prayerHandlers,
  ...calendarHandlers,
};

export { toISO };
