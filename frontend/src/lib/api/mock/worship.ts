// Mock handlers: Worship tracker, Tasbih, and Journal.
import { tasbihPresets, worshipItems } from "./data-deen";
import { addDays, nowISO, seeded, today } from "./state";

type Handler = (args: any[]) => unknown;

// ---------- Worship ----------
const dayStatus: Record<string, Record<number, string>> = {};
const qazaEntries = [
  { id: 1, prayer: "fajr", kind: "farz", count: 3, note: "রমজানে অসুস্থতার সময়ের", createdAt: nowISO(), updatedAt: nowISO() },
  { id: 2, prayer: "witr", kind: "witr", count: 2, note: "", createdAt: nowISO(), updatedAt: nowISO() },
];
const qazaMakeups: { id: number; date: string; prayer: string; kind: string; count: number; createdAt: string }[] = [];
let nextId = 100;

interface HabitRow {
  id: number; nameBn: string; icon: string; targetType: string; targetValue: number; schedule: string;
  createdAt: string; updatedAt: string; archivedAt: string;
}
const habits: HabitRow[] = [];
const habitLogs: Record<number, Record<string, number>> = {};
let nextHabitId = 1;

function addHabitRow(nameBn: string, icon: string, targetType: string, targetValue: number): HabitRow {
  const h: HabitRow = {
    id: nextHabitId++, nameBn, icon: icon || "star", targetType: targetType === "count" ? "count" : "check",
    targetValue: Math.max(1, Number(targetValue) || 1), schedule: "daily", createdAt: nowISO(), updatedAt: nowISO(), archivedAt: "",
  };
  habits.push(h);
  habitLogs[h.id] = {};
  return h;
}

// Seed habits + a little history so the UI shows streaks.
{
  addHabitRow("দৈনিক কুরআন তিলাওয়াত", "book", "check", 1);
  addHabitRow("সকাল-সন্ধ্যার আযকার", "sun", "check", 1);
  addHabitRow("পানি পান", "droplet", "count", 8);
  addHabitRow("হাঁটা / ব্যায়াম", "footprints", "count", 20);
  const rnd = seeded(4242);
  for (let i = 1; i <= 21; i++) {
    const d = addDays(today(), -i);
    if (rnd() > 0.3) habitLogs[1][d] = 1;
    if (rnd() > 0.4) habitLogs[2][d] = 1;
    habitLogs[3][d] = Math.floor(rnd() * 9);
    if (rnd() > 0.5) habitLogs[4][d] = 10 + Math.floor(rnd() * 25);
  }
  for (let i = 0; i < 4; i++) habitLogs[1][addDays(today(), -i)] = 1;
}

function habitProgress(h: HabitRow, date: string) {
  const logs = habitLogs[h.id] ?? {};
  const value = logs[date] ?? 0;
  const done = h.targetType === "check" ? value >= 1 : value >= h.targetValue;
  const percent = Math.min(100, Math.round((value / Math.max(1, h.targetValue)) * 100));
  let streak = 0;
  let d = done ? date : addDays(date, -1);
  while ((logs[d] ?? 0) >= h.targetValue && streak < 3650) {
    streak++;
    d = addDays(d, -1);
  }
  return { habit: { ...h }, value, done, streak, percent };
}

function qazaSummary() {
  const PRAYER_BN: Record<string, string> = { fajr: "ফজর", dhuhr: "যোহর", asr: "আসর", maghrib: "মাগরিব", isha: "এশা", witr: "বিতর" };
  const map = new Map<string, { prayer: string; prayerBn: string; kind: string; total: number; madeUp: number }>();
  for (const e of qazaEntries) {
    const key = `${e.prayer}:${e.kind}`;
    const cur = map.get(key) ?? { prayer: e.prayer, prayerBn: PRAYER_BN[e.prayer] ?? e.prayer, kind: e.kind, total: 0, madeUp: 0 };
    cur.total += e.count;
    map.set(key, cur);
  }
  for (const m of qazaMakeups) {
    const key = `${m.prayer}:${m.kind}`;
    const cur = map.get(key) ?? { prayer: m.prayer, prayerBn: PRAYER_BN[m.prayer] ?? m.prayer, kind: m.kind, total: 0, madeUp: 0 };
    cur.madeUp += m.count;
    map.set(key, cur);
  }
  const rows = [...map.values()].map((r) => ({ ...r, madeUp: Math.min(r.madeUp, r.total), remaining: Math.max(0, r.total - r.madeUp) }));
  return {
    rows, entries: [...qazaEntries].reverse(), makeups: [...qazaMakeups].reverse(),
    totalRemaining: rows.reduce((n, r) => n + r.remaining, 0),
  };
}

function dayView(date: string) {
  const st = dayStatus[date] ?? {};
  const items = worshipItems.map((it) => ({ ...it, status: st[it.id] ?? "" }));
  const farz = items.filter((i) => i.kind === "farz");
  const farzDone = farz.filter((i) => i.status === "done").length;
  const doneCount = items.filter((i) => i.status === "done").length;
  return { date, items, farzDone, farzTotal: farz.length, doneCount, totalCount: items.length, percent: Math.round((doneCount / items.length) * 100) };
}

const worshipCore: Record<string, Handler> = {
  "WorshipService.ListItems": () => worshipItems,
  "WorshipService.GetDay": ([date]) => dayView(String(date || today())),
  "WorshipService.MarkItem": ([date, itemId, status]) => {
    const d = String(date || today());
    if (!dayStatus[d]) dayStatus[d] = {};
    if (status === "done" || status === "missed") dayStatus[d][Number(itemId)] = status;
    else delete dayStatus[d][Number(itemId)];
    return dayView(d);
  },
  "WorshipService.Summary": ([date]) => {
    const d = String(date || today());
    const dv = dayView(d);
    const active = habits.filter((h) => !h.archivedAt);
    const hp = active.map((h) => habitProgress(h, d));
    return {
      date: d, farzDone: dv.farzDone, farzTotal: dv.farzTotal, doneCount: dv.doneCount, totalCount: dv.totalCount,
      percent: dv.percent, qazaRemaining: qazaSummary().totalRemaining, habits: hp,
      habitsDone: hp.filter((p) => p.done).length, habitsTotal: hp.length,
    };
  },
  "WorshipService.GetQazaSummary": () => qazaSummary(),
  "WorshipService.AddQaza": ([prayer, kind, count, note]) => {
    const e = { id: nextId++, prayer: String(prayer), kind: String(kind || "farz"), count: Math.max(1, Number(count) || 1), note: String(note ?? ""), createdAt: nowISO(), updatedAt: nowISO() };
    qazaEntries.push(e);
    return { ...e };
  },
  "WorshipService.UpdateQaza": ([id, count, note]) => {
    const e = qazaEntries.find((x) => x.id === Number(id));
    if (!e) throw new Error("worship: qaza not found");
    e.count = Math.max(1, Number(count) || e.count);
    e.note = String(note ?? e.note);
    e.updatedAt = nowISO();
    return { ...e };
  },
  "WorshipService.DeleteQaza": ([id]) => {
    const i = qazaEntries.findIndex((x) => x.id === Number(id));
    if (i >= 0) qazaEntries.splice(i, 1);
    return null;
  },
  "WorshipService.MarkQazaMadeUp": ([date, prayer, kind, count]) => {
    const m = { id: nextId++, date: String(date || today()), prayer: String(prayer), kind: String(kind || "farz"), count: Math.max(1, Number(count) || 1), createdAt: nowISO() };
    qazaMakeups.push(m);
    return { ...m };
  },
  "WorshipService.ListHabits": ([includeArchived]) => habits.filter((h) => includeArchived || !h.archivedAt).map((h) => ({ ...h })),
  "WorshipService.AddHabit": ([name, icon, targetType, targetValue]) => ({ ...addHabitRow(String(name), String(icon || "star"), String(targetType || "check"), Number(targetValue) || 1) }),
  "WorshipService.UpdateHabit": ([id, name, icon, targetType, targetValue]) => {
    const h = habits.find((x) => x.id === Number(id));
    if (!h) throw new Error("worship: habit not found");
    h.nameBn = String(name ?? h.nameBn);
    h.icon = String(icon ?? h.icon);
    h.targetType = targetType === "count" ? "count" : "check";
    h.targetValue = Math.max(1, Number(targetValue) || 1);
    h.updatedAt = nowISO();
    return { ...h };
  },
  "WorshipService.ArchiveHabit": ([id]) => {
    const h = habits.find((x) => x.id === Number(id));
    if (!h) throw new Error("worship: habit not found");
    h.archivedAt = nowISO();
    h.updatedAt = nowISO();
    return { ...h };
  },
  "WorshipService.DeleteHabit": ([id]) => {
    const i = habits.findIndex((x) => x.id === Number(id));
    if (i >= 0) habits.splice(i, 1);
    delete habitLogs[Number(id)];
    return null;
  },
  "WorshipService.LogHabit": ([habitId, date, value]) => {
    const id = Number(habitId);
    const d = String(date || today());
    if (!habitLogs[id]) habitLogs[id] = {};
    const v = Math.max(0, Number(value) || 0);
    if (v === 0) delete habitLogs[id][d];
    else habitLogs[id][d] = v;
    return { id: nextId++, habitId: id, date: d, value: v, note: "", createdAt: nowISO() };
  },
  "WorshipService.HabitHistory": ([habitId, from, to]) => {
    const id = Number(habitId);
    const h = habits.find((x) => x.id === id);
    if (!h) throw new Error("worship: habit not found");
    const logs = habitLogs[id] ?? {};
    const start = String(from || addDays(today(), -29));
    const end = String(to || today());
    const out = [];
    let streak = 0;
    let best = 0;
    let run = 0;
    let doneDays = 0;
    for (let d = start; d <= end; d = addDays(d, 1)) {
      const v = logs[d] ?? 0;
      if (v > 0) out.push({ id: 0, habitId: id, date: d, value: v, note: "", createdAt: `${d}T12:00:00Z` });
      if (v >= h.targetValue) {
        run++;
        doneDays++;
        if (run > best) best = run;
        if (d === end) streak = run;
      } else {
        run = 0;
      }
    }
    return { habit: { ...h }, logs: out, streak, bestStreak: best, doneDays };
  },
};

// ---------- Tasbih ----------
interface TasbihSession { id: number; presetId: number; dhikrName: string; count: number; target: number; startedAt: string; updatedAt: string; endedAt: string; completed: boolean; active: boolean }
const tbPresets = tasbihPresets.map((p) => ({ ...p, createdAt: nowISO() }));
const tbSessions: TasbihSession[] = [];
let nextTbPreset = 100;
let nextTbSession = 1;

function tbOut(s: TasbihSession): TasbihSession {
  return { ...s, completed: s.count >= s.target, active: s.endedAt === "" };
}

function tbActive(): TasbihSession | null {
  const s = [...tbSessions].reverse().find((x) => x.endedAt === "");
  return s ? tbOut(s) : null;
}

function tbGet(id: number): TasbihSession {
  const s = tbSessions.find((x) => x.id === id);
  if (!s) throw new Error("tasbih: session not found");
  return s;
}

function tbStart(presetId: number, target: number): TasbihSession {
  const preset = tbPresets.find((p) => p.id === presetId);
  if (!preset) throw new Error("tasbih: preset not found");
  const now = nowISO();
  for (const s of tbSessions) if (s.endedAt === "") s.endedAt = now;
  const tgt = target > 0 ? target : preset.target;
  const s: TasbihSession = { id: nextTbSession++, presetId: preset.id, dhikrName: preset.nameBn, count: 0, target: tgt, startedAt: now, updatedAt: now, endedAt: "", completed: false, active: true };
  tbSessions.push(s);
  return tbOut(s);
}

// Seed a couple of finished sessions for history/summary.
{
  const y = nowISO();
  tbSessions.push(
    { id: nextTbSession++, presetId: 1, dhikrName: "সুবহানাল্লাহ", count: 33, target: 33, startedAt: y, updatedAt: y, endedAt: y, completed: true, active: false },
    { id: nextTbSession++, presetId: 4, dhikrName: "লা ইলাহা ইল্লাল্লাহ", count: 100, target: 100, startedAt: addDays(today(), -1) + "T09:00:00Z", updatedAt: addDays(today(), -1) + "T09:10:00Z", endedAt: addDays(today(), -1) + "T09:10:00Z", completed: true, active: false },
  );
}

const tasbihHandlers: Record<string, Handler> = {
  "TasbihService.ListPresets": () => tbPresets,
  "TasbihService.CreatePreset": ([name, target]) => {
    const p = { id: nextTbPreset++, nameBn: String(name), target: Math.max(1, Number(target) || 33), isCustom: true, sortOrder: tbPresets.length + 1, createdAt: nowISO() };
    tbPresets.push(p);
    return p;
  },
  "TasbihService.DeletePreset": ([id]) => {
    const i = tbPresets.findIndex((p) => p.id === Number(id) && p.isCustom);
    if (i >= 0) tbPresets.splice(i, 1);
    return null;
  },
  "TasbihService.ActiveSession": () => tbActive(),
  "TasbihService.StartSession": ([presetId, target]) => tbStart(Number(presetId), Number(target) || 0),
  "TasbihService.Count": ([sessionId]) => {
    let s: TasbihSession;
    if (!Number(sessionId)) {
      const act = tbActive();
      s = act ? tbGet(act.id) : tbStart(1, 0);
    } else {
      s = tbGet(Number(sessionId));
    }
    if (s.count >= s.target) throw new Error("tasbih: session already completed");
    s.count = Math.min(s.target, s.count + 1);
    s.updatedAt = nowISO();
    if (s.count >= s.target) s.endedAt = s.updatedAt;
    return tbOut(s);
  },
  "TasbihService.ResetSession": ([id]) => {
    const s = tbGet(Number(id));
    s.count = 0;
    s.endedAt = "";
    s.updatedAt = nowISO();
    return tbOut(s);
  },
  "TasbihService.EndSession": ([id]) => {
    const s = tbGet(Number(id));
    if (!s.endedAt) s.endedAt = nowISO();
    s.updatedAt = nowISO();
    return tbOut(s);
  },
  "TasbihService.History": ([limit]) => tbSessions.filter((s) => s.endedAt !== "").slice().reverse().slice(0, Number(limit) || 20).map(tbOut),
  "TasbihService.Summary": () => {
    const done = tbSessions.filter((s) => s.endedAt !== "");
    const t = today();
    const byDhikrMap = new Map<string, { dhikrName: string; total: number; sessions: number }>();
    for (const s of done) {
      const cur = byDhikrMap.get(s.dhikrName) ?? { dhikrName: s.dhikrName, total: 0, sessions: 0 };
      cur.total += s.count;
      cur.sessions += 1;
      byDhikrMap.set(s.dhikrName, cur);
    }
    for (const s of tbSessions) if (s.endedAt === "" && s.count > 0) {
      const cur = byDhikrMap.get(s.dhikrName) ?? { dhikrName: s.dhikrName, total: 0, sessions: 0 };
      cur.total += s.count;
      byDhikrMap.set(s.dhikrName, cur);
    }
    return {
      totalCount: tbSessions.reduce((n, s) => n + s.count, 0),
      totalSessions: done.length,
      todayCount: tbSessions.filter((s) => s.startedAt.slice(0, 10) === t || s.updatedAt.slice(0, 10) === t).reduce((n, s) => n + s.count, 0),
      active: tbActive(),
      byDhikr: [...byDhikrMap.values()].sort((a, b) => b.total - a.total),
    };
  },
};

// ---------- Journal ----------
interface JTag { id: number; name: string; color: string; count?: number }
interface JEntry { id: number; title: string; body: string; entryDate: string; createdAt: string; updatedAt: string; tags: JTag[] }
const jEntries: JEntry[] = [
  {
    id: 1, title: "আজকের কৃতজ্ঞতা", entryDate: addDays(today(), -1),
    body: "আলহামদুলিল্লাহ, আজ পরিবারের সাথে সময় কাটাতে পেরেছি।\n\n- ফজরের নামাজ জামাতে পড়েছি\n- সূরাহ **মুলক** তিলাওয়াত করেছি\n- রাতের খাবারে সবাই একসাথে ছিলাম\n\n> নিশ্চয়ই আল্লাহর remembrance-এ অন্তর প্রশান্তি মেলে।",
    createdAt: nowISO(), updatedAt: nowISO(), tags: [{ id: 1, name: "কৃতজ্ঞতা", color: "primary" }, { id: 2, name: "দৈনন্দিন", color: "accent" }],
  },
  {
    id: 2, title: "তিলাওয়াতের লক্ষ্য", entryDate: addDays(today(), -4),
    body: "এই মাসে প্রতিদিন অন্তত **এক পৃষ্ঠা** কুরআন তিলাওয়াতের নিয়ত করলাম।\n\nপ্রতিদিন রাতে ঘুমানোর আগে ১৫ মিনিট সময় রাখব ইনশাআল্লাহ।",
    createdAt: nowISO(), updatedAt: nowISO(), tags: [{ id: 3, name: "লক্ষ্য", color: "success" }],
  },
  {
    id: 3, title: "শুক্রবারের আমল", entryDate: addDays(today(), -7),
    body: "সূরাহ কাহফের প্রথম দশ আয়াত তিলাওয়াত করেছি এবং বেশি বেশি দরুদ পড়েছি। জুমার খুতবায় ধৈর্যের বিষয়ে শুনলাম।",
    createdAt: nowISO(), updatedAt: nowISO(), tags: [{ id: 4, name: "জুমুআ", color: "primary" }],
  },
];
let nextJId = 10;
let nextJTag = 20;

function jTagsFor(names: string[], current: JTag[] = []): JTag[] {
  return names.map((n) => {
    const t = n.trim();
    const existing = current.find((x) => x.name === t) ?? jEntries.flatMap((e) => e.tags).find((x) => x.name === t);
    return existing ? { ...existing } : { id: nextJTag++, name: t, color: "primary" };
  }).filter((t) => t.name);
}

function jOut(e: JEntry) {
  return { ...e, tags: e.tags.map((t) => ({ ...t })) };
}

function jSummary(e: JEntry) {
  const plain = e.body.replace(/[#>*_`~\-\[\]()!]/g, " ").replace(/\s+/g, " ").trim();
  return { id: e.id, title: e.title, excerpt: plain.slice(0, 140), entryDate: e.entryDate, updatedAt: e.updatedAt, tags: e.tags.map((t) => ({ ...t })) };
}

function jPage(items: ReturnType<typeof jSummary>[], page: number, pageSize: number) {
  return { items: items.slice((page - 1) * pageSize, page * pageSize), total: items.length, page, pageSize };
}

function jSorted() {
  return [...jEntries].sort((a, b) => (b.entryDate + b.updatedAt).localeCompare(a.entryDate + a.updatedAt));
}

const journalHandlers: Record<string, Handler> = {
  "JournalService.List": ([f]) => {
    const page = Math.max(1, Number(f?.page) || 1);
    const size = Math.max(1, Number(f?.pageSize) || 20);
    const list = jSorted().filter((e) => {
      if (f?.tag && !e.tags.some((t) => t.name === f.tag)) return false;
      if (f?.from && e.entryDate < f.from) return false;
      if (f?.to && e.entryDate > f.to) return false;
      return true;
    });
    return jPage(list.map(jSummary), page, size);
  },
  "JournalService.Get": ([id]) => {
    const e = jEntries.find((x) => x.id === Number(id));
    if (!e) throw new Error("journal: entry not found");
    return jOut(e);
  },
  "JournalService.Create": ([inp]) => {
    const now = nowISO();
    const e: JEntry = {
      id: nextJId++, title: String(inp?.title || "শিরোনামহীন"), body: String(inp?.body || ""),
      entryDate: String(inp?.entryDate || today()), createdAt: now, updatedAt: now,
      tags: jTagsFor(Array.isArray(inp?.tags) ? inp.tags.map(String) : []),
    };
    jEntries.push(e);
    return jOut(e);
  },
  "JournalService.Update": ([id, inp]) => {
    const e = jEntries.find((x) => x.id === Number(id));
    if (!e) throw new Error("journal: entry not found");
    const curTags: JTag[] = [];
    for (const t of e.tags) curTags.push({ ...t });
    e.title = String(inp?.title || e.title);
    e.body = String(inp?.body ?? e.body);
    e.entryDate = String(inp?.entryDate || e.entryDate);
    e.tags = jTagsFor(Array.isArray(inp?.tags) ? inp.tags.map(String) : [], curTags);
    e.updatedAt = nowISO();
    return jOut(e);
  },
  "JournalService.Delete": ([id]) => {
    const i = jEntries.findIndex((x) => x.id === Number(id));
    if (i >= 0) jEntries.splice(i, 1);
    return null;
  },
  "JournalService.ListTags": () => {
    const map = new Map<string, JTag & { count: number }>();
    for (const e of jEntries) for (const t of e.tags) {
      const cur = map.get(t.name) ?? { ...t, count: 0 };
      cur.count++;
      map.set(t.name, cur);
    }
    return [...map.values()].sort((a, b) => b.count - a.count);
  },
  "JournalService.Search": ([q, limit, offset]) => {
    const needle = String(q ?? "").trim().toLowerCase();
    const lim = Number(limit) || 20;
    const off = Number(offset) || 0;
    const found = needle ? jSorted().filter((e) => e.title.toLowerCase().includes(needle) || e.body.toLowerCase().includes(needle)) : [];
    return { items: found.slice(off, off + lim).map(jSummary), total: found.length };
  },
};

export function searchJournalMock(q: string, limit: number) {
  return journalHandlers["JournalService.Search"]([q, limit, 0]);
}

export function worshipSummaryPort(date: string) {
  const dv = dayView(date);
  const q = qazaSummary();
  const active = habits.filter((h) => !h.archivedAt);
  const hp = active.map((h) => habitProgress(h, date));
  return {
    farzDone: dv.farzDone, farzTotal: dv.farzTotal, qazaRemaining: q.totalRemaining,
    habitsDone: hp.filter((p) => p.done).length, habitsTotal: hp.length,
  };
}

export const worshipJournalHandlers: Record<string, Handler> = {
  ...worshipCore,
  ...tasbihHandlers,
  ...journalHandlers,
};
