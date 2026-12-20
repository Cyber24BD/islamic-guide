// Mock handlers: Quran khatm tracker (reading/listening separate, monthly/yearly lifetime history).
// Seeded with a small deterministic history so the preview shows a rich chart and rings.
import { emit } from "./state";

type Handler = (args: any[]) => unknown | Promise<unknown>;
type Mode = "reading" | "listening";

interface MockCompletion {
  id: number;
  mode: Mode;
  cycleId: number;
  startedAt: string;
  completedAt: string;
  durationDays: number;
  year: number;
  month: number;
}

interface MockCycle {
  cycleId: number;
  startedAt: string;
  done: Set<number>;
}

const settings = { readingMonthlyGoal: 1, listeningMonthlyGoal: 1, khatmTargetDays: 30 };
const now = new Date();
const curYear = now.getFullYear();
const curMonth = now.getMonth() + 1;
const prevMonth = curMonth === 1 ? 12 : curMonth - 1;
const prevMonthYear = curMonth === 1 ? curYear - 1 : curYear;

function localISO(year: number, month: number, day: number): string {
  return new Date(year, month - 1, day, 12, 0, 0).toISOString();
}

function daysAgoISO(days: number): string {
  return new Date(Date.now() - days * 86_400_000).toISOString();
}

function localYearMonth(iso: string): { year: number; month: number } {
  const d = new Date(iso);
  return { year: d.getFullYear(), month: d.getMonth() + 1 };
}

function range(n: number): Set<number> {
  const s = new Set<number>();
  for (let i = 1; i <= n; i++) s.add(i);
  return s;
}

const currentDay = Math.max(1, now.getDate());
const completions: MockCompletion[] = [];
let nextCompletionId = 1;

function seedCompletion(mode: Mode, year: number, month: number, day: number, durationDays: number): void {
  const completedAt = localISO(year, month, day);
  const startedAt = new Date(new Date(completedAt).getTime() - (durationDays - 1) * 86_400_000).toISOString();
  const cycleId = 1 + completions.filter((c) => c.mode === mode).length;
  completions.push({ id: nextCompletionId++, mode, cycleId, startedAt, completedAt, durationDays, year, month });
}

// Previous year + previous month + current month history.
seedCompletion("reading", curYear - 1, 6, 10, 20);
seedCompletion("listening", curYear - 1, 12, 20, 25);
seedCompletion("reading", prevMonthYear, prevMonth, 12, 18);
seedCompletion("listening", prevMonthYear, prevMonth, 22, 12);
seedCompletion("listening", curYear, curMonth, 1, 9);
seedCompletion("reading", curYear, curMonth, Math.max(1, Math.floor(currentDay / 2)), 14);
seedCompletion("reading", curYear, curMonth, currentDay, 11);

const cycles: Record<Mode, MockCycle> = {
  reading: {
    cycleId: 1 + completions.filter((c) => c.mode === "reading").length,
    startedAt: daysAgoISO(8),
    done: range(37),
  },
  listening: {
    cycleId: 1 + completions.filter((c) => c.mode === "listening").length,
    startedAt: daysAgoISO(3),
    done: range(12),
  },
};

function statsFor(year: number, month: number) {
  const list = completions.filter((c) => c.year === year && (month === 0 || c.month === month));
  const reading = list.filter((c) => c.mode === "reading");
  const listening = list.filter((c) => c.mode === "listening");
  return {
    year,
    month,
    reading: reading.length,
    listening: listening.length,
    total: list.length,
    readingDays: reading.reduce((n, c) => n + c.durationDays, 0),
    listeningDays: listening.reduce((n, c) => n + c.durationDays, 0),
  };
}

function cycleOut(mode: Mode) {
  const c = cycles[mode];
  const completedSurahs = c.done.size;
  return {
    mode,
    cycleId: c.cycleId,
    startedAt: c.startedAt,
    completedSurahs,
    totalSurahs: 114,
    percent: (completedSurahs * 100) / 114,
    targetDays: settings.khatmTargetDays,
  };
}

function dashboard(year: number, month: number) {
  const selYear = year >= 2000 && year <= 2200 ? year : curYear;
  const selMonth = month >= 1 && month <= 12 ? month : curMonth;
  const months = Array.from({ length: 12 }, (_, i) => {
    const ms = statsFor(selYear, i + 1);
    return { month: i + 1, reading: ms.reading, listening: ms.listening, readingDays: ms.readingDays, listeningDays: ms.listeningDays };
  });
  const years = [...new Set([curYear, ...completions.map((c) => c.year)])].sort((a, b) => b - a);
  const sorted = [...completions].sort((a, b) => (a.completedAt === b.completedAt ? b.id - a.id : b.completedAt.localeCompare(a.completedAt)));
  const allReading = completions.filter((c) => c.mode === "reading");
  const allListening = completions.filter((c) => c.mode === "listening");
  const firstAt = sorted.length ? sorted[sorted.length - 1].completedAt : "";
  const lastAt = sorted.length ? sorted[0].completedAt : "";
  return {
    today: `${curYear}-${String(curMonth).padStart(2, "0")}-${String(currentDay).padStart(2, "0")}`,
    settings: { ...settings },
    current: { reading: cycleOut("reading"), listening: cycleOut("listening") },
    thisMonth: statsFor(curYear, curMonth),
    previousMonth: statsFor(prevMonthYear, prevMonth),
    thisYear: statsFor(curYear, 0),
    previousYear: statsFor(curYear - 1, 0),
    lifetime: {
      reading: allReading.length,
      listening: allListening.length,
      total: allReading.length + allListening.length,
      readingDays: allReading.reduce((n, c) => n + c.durationDays, 0),
      listeningDays: allListening.reduce((n, c) => n + c.durationDays, 0),
      firstAt,
      lastAt,
    },
    selectedYear: selYear,
    selectedMonth: selMonth,
    selectedStats: statsFor(selYear, selMonth),
    months,
    years,
    recent: sorted.slice(0, 12).map(({ year: _y, month: _m, ...rest }) => rest),
  };
}

function localDayDiff(startISO: string, end: Date): number {
  const s = new Date(startISO);
  const a = Date.UTC(s.getFullYear(), s.getMonth(), s.getDate());
  const b = Date.UTC(end.getFullYear(), end.getMonth(), end.getDate());
  return Math.max(1, Math.round((b - a) / 86_400_000) + 1);
}

function markFinished(mode: string, surahValue: number) {
  if (mode !== "reading" && mode !== "listening") throw new Error("tracker: mode must be reading or listening");
  const surah = Number(surahValue);
  if (!Number.isInteger(surah) || surah < 1 || surah > 114) throw new Error("quran: not found");
  const m = mode as Mode;
  const c = cycles[m];
  if (c.done.has(surah)) {
    return { mode: m, surahId: surah, cycleId: c.cycleId, completedSurahs: c.done.size, khatmCompleted: false };
  }
  c.done.add(surah);
  if (c.done.size < 114) {
    emit("quran:tracker-updated", { mode: m, action: "surah_finished", cycleId: c.cycleId, completedSurahs: c.done.size, khatmCompleted: false });
    return { mode: m, surahId: surah, cycleId: c.cycleId, completedSurahs: c.done.size, khatmCompleted: false };
  }
  const end = new Date();
  const ym = localYearMonth(end.toISOString());
  const cycleId = c.cycleId;
  completions.push({
    id: nextCompletionId++,
    mode: m,
    cycleId,
    startedAt: c.startedAt,
    completedAt: end.toISOString(),
    durationDays: localDayDiff(c.startedAt, end),
    year: ym.year,
    month: ym.month,
  });
  c.cycleId++;
  c.startedAt = end.toISOString();
  c.done = new Set();
  emit("quran:tracker-updated", { mode: m, action: "khatm_completed", cycleId, completedSurahs: 114, khatmCompleted: true });
  return { mode: m, surahId: surah, cycleId, completedSurahs: 114, khatmCompleted: true };
}

const quranTrackerHandlers: Record<string, Handler> = {
  "QuranService.GetTrackerDashboard": ([year, month]) => dashboard(Number(year) || 0, Number(month) || 0),
  "QuranService.UpdateTrackerSettings": ([input]) => {
    const rg = Number(input?.readingMonthlyGoal);
    const lg = Number(input?.listeningMonthlyGoal);
    const td = Number(input?.khatmTargetDays);
    if (!Number.isInteger(rg) || rg < 0 || rg > 100) throw new Error("tracker: reading monthly goal must be between 0 and 100");
    if (!Number.isInteger(lg) || lg < 0 || lg > 100) throw new Error("tracker: listening monthly goal must be between 0 and 100");
    if (!Number.isInteger(td) || td < 1 || td > 365) throw new Error("tracker: khatm target days must be between 1 and 365");
    settings.readingMonthlyGoal = rg;
    settings.listeningMonthlyGoal = lg;
    settings.khatmTargetDays = td;
    emit("quran:tracker-updated", { action: "settings_updated" });
    return { ...settings };
  },
  "QuranService.MarkSurahFinished": ([mode, surah]) => markFinished(String(mode ?? ""), Number(surah)),
};

export { quranTrackerHandlers };
