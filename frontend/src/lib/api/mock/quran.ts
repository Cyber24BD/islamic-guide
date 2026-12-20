// Mock handlers: Quran, Hadith, Duas (incl. daily adhkar) and Daily cards.
import { ayahs, ayahsFor, surahs } from "./data-quran";
import { mockSurahInfo } from "./data-surah-info";
import { books, bukhariHadiths, collections, duaCategories, duas, hadithsForCollection, translations } from "./data-deen";
import type { MockDua, MockHadith } from "./data-deen";
import { addDays, hashString, nowISO, seeded, today } from "./state";

type Handler = (args: any[]) => unknown;

// ---------- persisted mock state ----------
interface QuranBookmark { id: number; surahId: number; ayah: number; surahNameBn: string; textAr: string; textBn: string; note: string; createdAt: string }
interface LastRead { surahId: number; ayah: number; surahNameBn: string; textAr: string; textBn: string; updatedAt: string; exists: boolean }
interface HadithBookmark { id: number; collectionId: string; collectionName: string; hadithNumber: string; bookNumber: number; bookNameBn: string; textAr: string; textBn: string; reference: string; note: string; createdAt: string }
interface DuaBookmark { id: number; duaId: number; titleBn: string; textAr: string; meaningBn: string; createdAt: string }

const quranBookmarks: QuranBookmark[] = [
  { id: 1, surahId: 2, ayah: 255, surahNameBn: "বাকারাহ", textAr: ayahs[2][4].ar, textBn: ayahs[2][4].bn, note: "আয়াতুল কুরসি", createdAt: nowISO() },
];
const lastRead: LastRead = { surahId: 0, ayah: 0, surahNameBn: "", textAr: "", textBn: "", updatedAt: "", exists: false };
const hadithBookmarks: HadithBookmark[] = [];
const duaBookmarks: DuaBookmark[] = [];
const adhkarDone: Record<string, Set<number>> = {};
const dailyState: Record<string, { ayahRead: boolean; hadithRead: boolean; ayahSaved: boolean; hadithSaved: boolean }> = {};
const dailyOffset: Record<string, number> = {};
const dailyDone: Record<string, { ayah: boolean; hadith: boolean }> = {};
const dailyReminder = { enabled: true, time: "08:00" };
let nextId = 100;

function surahName(id: number): string {
  return surahs.find((s) => s.id === id)?.nameBn ?? "";
}

function findAyah(surahId: number, ayah: number) {
  const list = ayahs[surahId];
  if (list) {
    const found = list.find((a) => a.ayah === ayah);
    if (found) return found;
  }
  const gen = ayahsFor(surahId);
  return gen.find((a) => a.ayah === ayah) ?? gen[0];
}

function surahDetail(id: number, translationId = "") {
  const meta = surahs.find((s) => s.id === id);
  if (!meta) throw new Error("quran: surah not found");
  return {
    ...meta,
    translationId: translationId || "bn-default",
    ayahs: ayahsFor(id).map((a) => ({ surahId: id, ayah: a.ayah, textAr: a.ar, textBn: a.bn })),
  };
}

function quranSearch(query: string, limit = 20, offset = 0) {
  const q = query.trim().toLowerCase();
  const hits: Record<string, unknown>[] = [];
  if (q) {
    const ids = Object.keys(ayahs).map(Number);
    for (const sid of ids) {
      for (const a of ayahs[sid]) {
        const inBn = a.bn.toLowerCase().includes(q);
        const inAr = a.ar.includes(query.trim());
        if (!inBn && !inAr) continue;
        hits.push({
          surahId: sid, ayah: a.ayah, surahNameBn: surahName(sid), textAr: a.ar, textBn: a.bn,
          snippet: a.bn, translationId: "bn-default", matched: inAr ? "arabic" : "translation",
        });
      }
    }
    // Also match surah names so users can find e.g. "ইয়াসিন".
    for (const s of surahs) {
      if (s.nameBn.toLowerCase().includes(q) || s.meaningBn.toLowerCase().includes(q)) {
        const first = findAyah(s.id, 1);
        if (!hits.some((h) => h.surahId === s.id)) {
          hits.push({
            surahId: s.id, ayah: 1, surahNameBn: s.nameBn, textAr: first.ar, textBn: first.bn,
            snippet: `${s.nameBn} — ${s.meaningBn}`, translationId: "bn-default", matched: "translation",
          });
        }
      }
    }
  }
  return { hits: hits.slice(offset, offset + limit), total: hits.length };
}

const quranHandlers: Record<string, Handler> = {
  "QuranService.ListSurahs": () => surahs,
  "QuranService.ListTranslations": () => translations,
  "QuranService.GetSurah": ([id, tid]) => surahDetail(Number(id), tid || ""),
  "QuranService.GetSurahInfo": ([id]) => mockSurahInfo(Number(id)),
  "QuranService.GetAyah": ([sid, ayah]) => {
    const s = Number(sid);
    const a = findAyah(s, Number(ayah));
    return { surahId: s, ayah: a.ayah, textAr: a.ar, textBn: a.bn };
  },
  "QuranService.Search": ([q, _tid, limit, offset]) => quranSearch(String(q ?? ""), Number(limit) || 20, Number(offset) || 0),
  "QuranService.GetLastRead": () => ({ ...lastRead }),
  "QuranService.SetLastRead": ([sid, ayah]) => {
    const s = Number(sid);
    const a = findAyah(s, Number(ayah));
    Object.assign(lastRead, {
      surahId: s, ayah: a.ayah, surahNameBn: surahName(s), textAr: a.ar, textBn: a.bn,
      updatedAt: nowISO(), exists: true,
    });
    return { ...lastRead };
  },
  "QuranService.ListBookmarks": () => [...quranBookmarks].reverse(),
  "QuranService.AddBookmark": ([sid, ayah, note]) => {
    const s = Number(sid);
    const a = findAyah(s, Number(ayah));
    const existing = quranBookmarks.find((b) => b.surahId === s && b.ayah === a.ayah);
    if (existing) {
      existing.note = String(note ?? existing.note);
      return { ...existing };
    }
    const bm: QuranBookmark = {
      id: nextId++, surahId: s, ayah: a.ayah, surahNameBn: surahName(s), textAr: a.ar, textBn: a.bn,
      note: String(note ?? ""), createdAt: nowISO(),
    };
    quranBookmarks.push(bm);
    return { ...bm };
  },
  "QuranService.DeleteBookmark": ([id]) => {
    const i = quranBookmarks.findIndex((b) => b.id === Number(id));
    if (i >= 0) quranBookmarks.splice(i, 1);
    return null;
  },
};

// ---------- Hadith ----------
function allHadiths(): MockHadith[] {
  return collections.flatMap((c) => hadithsForCollection(c.id));
}

function getHadith(collectionId: string, number: string): MockHadith {
  const list = hadithsForCollection(collectionId);
  return list.find((h) => h.hadithNumber === String(number)) ?? list[0] ?? bukhariHadiths[0];
}

const hadithHandlers: Record<string, Handler> = {
  "HadithService.ListCollections": () => collections,
  "HadithService.ListBooks": ([cid]) => books.filter((b) => b.collectionId === String(cid)),
  "HadithService.ListHadiths": ([cid, bookNumber, page, pageSize]) => {
    const p = Math.max(1, Number(page) || 1);
    const size = Math.max(1, Number(pageSize) || 20);
    const list = hadithsForCollection(String(cid)).filter((h) => !Number(bookNumber) || h.bookNumber === Number(bookNumber));
    return { items: list.slice((p - 1) * size, p * size), total: list.length, page: p, pageSize: size };
  },
  "HadithService.GetHadith": ([cid, number]) => getHadith(String(cid), String(number)),
  "HadithService.GetAdjacent": ([cid, number]) => {
    const list = hadithsForCollection(String(cid));
    const idx = list.findIndex((h) => h.hadithNumber === String(number));
    if (idx < 0) throw new Error("hadith: not found");
    return { prev: list[idx - 1]?.hadithNumber ?? "", next: list[idx + 1]?.hadithNumber ?? "" };
  },
  "HadithService.Search": ([q, cid, limit, offset]) => {
    const needle = String(q ?? "").trim().toLowerCase();
    const lim = Number(limit) || 20;
    const off = Number(offset) || 0;
    const found = needle
      ? allHadiths().filter((h) => (!cid || h.collectionId === String(cid)) && (h.textBn.toLowerCase().includes(needle) || h.textAr.includes(String(q).trim()) || h.reference.toLowerCase().includes(needle)))
      : [];
    return {
      hits: found.slice(off, off + lim).map((h) => ({
        collectionId: h.collectionId, collectionName: h.collectionName, hadithNumber: h.hadithNumber,
        bookNumber: h.bookNumber, reference: h.reference, textAr: h.textAr, textBn: h.textBn,
        snippet: h.textBn, grade: h.grade,
      })),
      total: found.length,
    };
  },
  "HadithService.ListBookmarks": () => [...hadithBookmarks].reverse(),
  "HadithService.AddBookmark": ([cid, number, note]) => {
    const h = getHadith(String(cid), String(number));
    const existing = hadithBookmarks.find((b) => b.collectionId === h.collectionId && b.hadithNumber === h.hadithNumber);
    if (existing) {
      existing.note = String(note ?? existing.note);
      return { ...existing };
    }
    const bm: HadithBookmark = {
      id: nextId++, collectionId: h.collectionId, collectionName: h.collectionName, hadithNumber: h.hadithNumber,
      bookNumber: h.bookNumber, bookNameBn: h.bookNameBn, textAr: h.textAr, textBn: h.textBn,
      reference: h.reference, note: String(note ?? ""), createdAt: nowISO(),
    };
    hadithBookmarks.push(bm);
    return { ...bm };
  },
  "HadithService.DeleteBookmark": ([id]) => {
    const i = hadithBookmarks.findIndex((b) => b.id === Number(id));
    if (i >= 0) hadithBookmarks.splice(i, 1);
    return null;
  },
};

// ---------- Duas ----------
const CUSTOM_CATEGORY_ID = 1000;
const CUSTOM_CATEGORY = {
  id: CUSTOM_CATEGORY_ID, slug: "custom", titleBn: "আমার দুআ",
  descriptionBn: "নিজের যোগ করা দুআ, বাংলা উচ্চারণ ও অর্থ", sortOrder: 1000, icon: "custom", duaCount: 0,
};
const customDuas: MockDua[] = [];
let nextCustomDuaId = 2000001;

function allDuas(): MockDua[] {
  return [...customDuas, ...duas];
}

function duaOut(d: MockDua) {
  return { ...d, bookmarked: duaBookmarks.some((b) => b.duaId === d.id) };
}

function cleanCustomDua(args: any, id: number): MockDua {
  const titleBn = String(args.titleBn ?? "").trim();
  const textAr = String(args.textAr ?? "").trim();
  const transliterationBn = String(args.transliterationBn ?? "").trim();
  const meaningBn = String(args.meaningBn ?? "").trim();
  const referenceBn = String(args.referenceBn ?? "").trim();
  if (!titleBn) throw new Error("duas: title is required");
  if (!textAr && !transliterationBn && !meaningBn) throw new Error("duas: add Arabic text, Bangla transliteration or Bangla meaning");
  const rep = Number(args.repeatCount) || 1;
  return {
    id, categoryId: CUSTOM_CATEGORY_ID, categoryTitleBn: CUSTOM_CATEGORY.titleBn, titleBn, textAr,
    transliterationBn, meaningBn, referenceBn, repeatCount: Math.max(1, Math.min(1000, rep)),
    isDaily: false, dailySlot: "", sortOrder: 0,
  };
}

function adhkarDoneSet(date: string): Set<number> {
  if (!adhkarDone[date]) adhkarDone[date] = new Set();
  return adhkarDone[date];
}

const duaHandlers: Record<string, Handler> = {
  "DuasService.ListCategories": () => [
    ...duaCategories.map((c) => ({ ...c, duaCount: duas.filter((d) => d.categoryId === c.id).length })),
    { ...CUSTOM_CATEGORY, duaCount: customDuas.length },
  ],
  "DuasService.ListDuas": ([cid]) => {
    const id = Number(cid) || 0;
    if (id === CUSTOM_CATEGORY_ID) return customDuas.map(duaOut);
    if (!id) return allDuas().map(duaOut);
    return duas.filter((d) => d.categoryId === id).map(duaOut);
  },
  "DuasService.GetDua": ([id]) => {
    const d = allDuas().find((x) => x.id === Number(id));
    if (!d) throw new Error("duas: not found");
    return duaOut(d);
  },
  "DuasService.Search": ([q, limit, offset]) => {
    const needle = String(q ?? "").trim().toLowerCase();
    const lim = Number(limit) || 20;
    const off = Number(offset) || 0;
    const found = needle
      ? allDuas().filter((d) => d.titleBn.toLowerCase().includes(needle) || d.meaningBn.toLowerCase().includes(needle) || d.transliterationBn.toLowerCase().includes(needle) || d.referenceBn.toLowerCase().includes(needle) || d.textAr.toLowerCase().includes(needle))
      : [];
    return { items: found.slice(off, off + lim).map(duaOut), total: found.length };
  },
  "DuasService.CreateCustomDua": ([input]) => {
    const d = cleanCustomDua(input ?? {}, nextCustomDuaId++);
    customDuas.unshift(d);
    return duaOut(d);
  },
  "DuasService.UpdateCustomDua": ([id, input]) => {
    const idx = customDuas.findIndex((x) => x.id === Number(id));
    if (idx < 0) throw new Error("duas: not found");
    const d = cleanCustomDua(input ?? {}, customDuas[idx].id);
    customDuas[idx] = d;
    return duaOut(d);
  },
  "DuasService.DeleteCustomDua": ([id]) => {
    const n = Number(id);
    if (n < 2000000) throw new Error("duas: not found");
    const idx = customDuas.findIndex((x) => x.id === n);
    if (idx < 0) throw new Error("duas: not found");
    customDuas.splice(idx, 1);
    for (let i = duaBookmarks.length - 1; i >= 0; i--) if (duaBookmarks[i].duaId === n) duaBookmarks.splice(i, 1);
    return null;
  },
  "DuasService.GetDailyAdhkar": ([date]) => {
    const day = String(date || today());
    const done = adhkarDoneSet(day);
    return duas.filter((d) => d.isDaily).map((d) => ({ ...duaOut(d), completed: done.has(d.id) }));
  },
  "DuasService.GetAdhkarProgress": ([date]) => {
    const day = String(date || today());
    const daily = duas.filter((d) => d.isDaily);
    return { date: day, done: daily.filter((d) => adhkarDoneSet(day).has(d.id)).length, total: daily.length };
  },
  "DuasService.ToggleAdhkarItem": ([date, duaId]) => {
    const day = String(date || today());
    const set = adhkarDoneSet(day);
    const id = Number(duaId);
    if (set.has(id)) {
      set.delete(id);
      return false;
    }
    set.add(id);
    return true;
  },
  "DuasService.ListBookmarks": () => [...duaBookmarks].reverse(),
  "DuasService.AddBookmark": ([duaId]) => {
    const d = allDuas().find((x) => x.id === Number(duaId));
    if (!d) throw new Error("duas: not found");
    const existing = duaBookmarks.find((b) => b.duaId === d.id);
    if (existing) return { ...existing };
    const bm: DuaBookmark = { id: nextId++, duaId: d.id, titleBn: d.titleBn, textAr: d.textAr, meaningBn: d.meaningBn, createdAt: nowISO() };
    duaBookmarks.push(bm);
    return { ...bm };
  },
  "DuasService.DeleteBookmark": ([id]) => {
    const i = duaBookmarks.findIndex((b) => b.id === Number(id));
    if (i >= 0) duaBookmarks.splice(i, 1);
    return null;
  },
};

// ---------- Daily ----------
const DAILY_AYAH_KEYS: [number, number][] = [
  [1, 1], [2, 255], [2, 286], [103, 1], [103, 3], [108, 1], [109, 6], [110, 3],
  [112, 1], [112, 4], [113, 1], [114, 1], [2, 2], [2, 3], [1, 7],
];

export function dailyCard(date: string) {
  const day = date || today();
  const rnd = seeded(hashString(day));
  const ayahBase = Math.floor(rnd() * DAILY_AYAH_KEYS.length);
  const hadithBase = Math.floor(rnd() * bukhariHadiths.length);
  const ayahOffset = dailyOffset[`${day}:ayah`] ?? 0;
  const hadithOffset = dailyOffset[`${day}:hadith`] ?? 0;
  const [sid, ay] = DAILY_AYAH_KEYS[(ayahBase + ayahOffset) % DAILY_AYAH_KEYS.length];
  const a = findAyah(sid, ay);
  const hd = bukhariHadiths[(hadithBase + hadithOffset) % bukhariHadiths.length];
  const st = dailyState[day] ?? { ayahRead: false, hadithRead: false, ayahSaved: false, hadithSaved: false };
  const done = dailyDone[day] ?? { ayah: false, hadith: false };
  return {
    date: day,
    ayah: {
      surah: sid, ayah: a.ayah, surahNameBn: surahName(sid), textAr: a.ar, textBn: a.bn,
      reference: `${surahName(sid)} ${a.ayah}`, read: st.ayahRead, saved: st.ayahSaved,
    },
    hadith: {
      collectionId: hd.collectionId, collectionName: hd.collectionName, hadithNumber: hd.hadithNumber,
      reference: hd.reference, textAr: hd.textAr, textBn: hd.textBn, grade: hd.grade,
      read: st.hadithRead, saved: st.hadithSaved,
    },
    bothRead: done.ayah && done.hadith,
  };
}

function ensureDaily(date: string) {
  if (!dailyState[date]) dailyState[date] = { ayahRead: false, hadithRead: false, ayahSaved: false, hadithSaved: false };
  return dailyState[date];
}

function advanceDaily(date: string, kind: string) {
  const key = `${date}:${kind}`;
  dailyOffset[key] = (dailyOffset[key] ?? 0) + 1;
  const st = ensureDaily(date);
  if (kind === "ayah") { st.ayahRead = false; st.ayahSaved = false; }
  else if (kind === "hadith") { st.hadithRead = false; st.hadithSaved = false; }
}

const dailyHandlers: Record<string, Handler> = {
  "DailyService.GetToday": () => dailyCard(today()),
  "DailyService.GetByDate": ([date]) => dailyCard(String(date || today())),
  "DailyService.MarkRead": ([date, kind]) => {
    const day = String(date || today());
    const st = ensureDaily(day);
    const done = dailyDone[day] ?? (dailyDone[day] = { ayah: false, hadith: false });
    if (kind === "ayah") { st.ayahRead = true; done.ayah = true; }
    else if (kind === "hadith") { st.hadithRead = true; done.hadith = true; }
    advanceDaily(day, String(kind));
    return dailyCard(day);
  },
  "DailyService.Next": ([date, kind]) => {
    const day = String(date || today());
    advanceDaily(day, String(kind));
    return dailyCard(day);
  },
  "DailyService.ToggleSaved": ([date, kind]) => {
    const st = ensureDaily(String(date || today()));
    if (kind === "ayah") st.ayahSaved = !st.ayahSaved;
    else if (kind === "hadith") st.hadithSaved = !st.hadithSaved;
    return dailyCard(String(date || today()));
  },
  "DailyService.History": ([from, to]) => {
    const out: Record<string, unknown>[] = [];
    const start = String(from || addDays(today(), -6));
    const end = String(to || today());
    for (let d = start; d <= end; d = addDays(d, 1)) {
      const done = dailyDone[d];
      const st = dailyState[d];
      if (!done) continue;
      if (done.ayah) out.push({ date: d, kind: "ayah", refId: "", readAt: `${d}T08:00:00Z`, saved: st?.ayahSaved ?? false });
      if (done.hadith) out.push({ date: d, kind: "hadith", refId: "", readAt: `${d}T08:05:00Z`, saved: st?.hadithSaved ?? false });
    }
    return out.reverse();
  },
  "DailyService.GetReminderSettings": () => ({ ...dailyReminder }),
  "DailyService.SetReminderSettings": ([s]) => {
    dailyReminder.enabled = Boolean(s?.enabled);
    dailyReminder.time = String(s?.time || "08:00");
    return { ...dailyReminder };
  },
};

export function lastReadPort() {
  if (!lastRead.exists) return null;
  return { surah: lastRead.surahId, ayah: lastRead.ayah, surahNameBn: lastRead.surahNameBn, textAr: lastRead.textAr, textBn: lastRead.textBn, reference: `${lastRead.surahNameBn} ${lastRead.ayah}` };
}

export function searchQuranMock(q: string, limit: number) {
  return quranSearch(q, limit, 0);
}

export function searchHadithMock(q: string, limit: number) {
  const res = hadithHandlers["HadithService.Search"]([q, "", limit + 1, 0]) as { hits: any[]; total: number };
  return res;
}

export function searchDuasMock(q: string, limit: number) {
  const res = duaHandlers["DuasService.Search"]([q, limit, 0]) as { items: any[]; total: number };
  return res;
}

export const quranStudyHandlers: Record<string, Handler> = {
  ...quranHandlers,
  ...hadithHandlers,
  ...duaHandlers,
  ...dailyHandlers,
};
