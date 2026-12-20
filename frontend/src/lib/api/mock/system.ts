// Mock handlers: App extras, Content packs, Backup/restore, Home dashboard, Global search.
import { packCatalog } from "./data-deen";
import { banglaParts, hijriParts, todayISO } from "./hijri";
import { computeDayTimes, nextPrayerInfo, qiblaFor } from "./prayer";
import { dailyCard, lastReadPort, searchDuasMock, searchHadithMock, searchQuranMock } from "./quran";
import { clone, emit, emitChanged, newStatus, nowISO, settings, sleep, today } from "./state";
import { searchJournalMock, worshipSummaryPort } from "./worship";

type Handler = (args: any[]) => unknown | Promise<unknown>;

// ---------- App ----------
const appHandlers: Record<string, Handler> = {
  "AppService.GetStatus": () => ({ ...newStatus(), serverRunning: mcpRunning, serverPort: mcpPort, serverUrl: `http://127.0.0.1:${mcpPort}` }),
  "AppService.GetSettings": () => ({ ...settings }),
  "AppService.SetSetting": ([key, value]) => {
    settings[String(key)] = String(value);
    return null;
  },
  "AppService.OpenDataFolder": () => null,
  "AppService.PlatformInfo": () => ({ os: "web", serverSupported: true, openFolder: true }),
};

// ---------- Content packs ----------
interface MockPack {
  id: string; version: string; kind: string; language: string; title: string; description: string;
  source: string; license: string; checksum: string; sizeBytes: number; rowCount: number;
  bundled: boolean; installed: boolean; installedAt?: string;
}

const packs: MockPack[] = packCatalog.map((p) => ({
  ...p, installed: p.bundled, installedAt: p.bundled ? "2026-01-01T00:00:00Z" : undefined,
}));

async function simulateContent(op: string, total: number, ms: number, work: () => void, label: string) {
  emit("content:progress", { operation: op, current: 0, total, percent: 0, message: label, done: false });
  for (let i = 1; i <= total; i++) {
    await sleep(ms);
    emit("content:progress", { operation: op, current: i, total, percent: Math.round((i / total) * 100), message: label, done: i === total });
  }
  work();
}

const contentHandlers: Record<string, Handler> = {
  "ContentService.ListPacks": () => clone(packs),
  "ContentService.InstallPack": async ([packId]) => {
    const p = packs.find((x) => x.id === String(packId));
    if (!p) throw new Error("content: pack not found");
    if (p.installed) return clone(p);
    await simulateContent("install", 12, 70, () => {
      p.installed = true;
      p.installedAt = nowISO();
      settings[`pack_${p.id}`] = "1";
      emitChanged("content", "installed", []);
    }, `${p.title} ইনস্টল হচ্ছে…`);
    emitChanged("content", "installed");
    return clone(p);
  },
  "ContentService.InstallPackArchive": async ([path]) => {
    const s = String(path ?? "").trim();
    if (!s || !/\.(zip|igpack)$/i.test(s)) throw new Error("content: archive not found or invalid archive");
    const p = packs.find((x) => x.id === "hadith-nawawi") ?? packs[0];
    await simulateContent("install_archive", 12, 70, () => {
      p.installed = true;
      p.installedAt = nowISO();
    }, "আর্কাইভ যাচাই ও ইনস্টল হচ্ছে…");
    emitChanged("content", "installed");
    return clone(p);
  },
  "ContentService.RemovePack": ([packId]) => {
    const p = packs.find((x) => x.id === String(packId));
    if (!p) throw new Error("content: pack not found");
    if (p.bundled) throw new Error("content: bundled pack cannot be removed");
    if (!p.installed) return 0;
    p.installed = false;
    p.installedAt = undefined;
    emitChanged("content", "removed");
    return p.sizeBytes;
  },
  "ContentService.StorageStats": () => {
    const installed = packs.filter((p) => p.installed);
    const packsBytes = installed.reduce((n, p) => n + p.sizeBytes, 0);
    const backupsBytes = backups.reduce((n, b) => n + b.sizeBytes, 0);
    const databaseBytes = 12_400_000 + packsBytes;
    return {
      dataDirBytes: databaseBytes + backupsBytes + 2_400_000, databaseBytes, attachmentsBytes: 2_400_000,
      backupsBytes, packsBytes, installedPacks: installed.length,
    };
  },
  "ContentService.CompactDatabase": async () => {
    await simulateContent("compact", 8, 80, () => {}, "ডাটাবেস সংহত হচ্ছে…");
    emitChanged("content", "compacted");
    return [12_400_000, 10_900_000];
  },
};

// ---------- Backup ----------
interface MockBackup {
  runId: number; path: string; fileName: string; sizeBytes: number; trigger: string;
  status: string; createdAt: string;
}

const backupFolder = "C:\\Users\\Demo\\AppData\\Roaming\\IslamicGuide\\backups";
const backupCfg = { targetFolder: backupFolder, retention: 7, autoEnabled: false, autoTime: "02:00" };
let nextRunId = 3;
let backupRunning = false;

function isoDaysAgo(n: number): string {
  return new Date(Date.now() - n * 86400000).toISOString();
}

const backups: MockBackup[] = [
  { runId: 2, path: `${backupFolder}\\islamic-guide-backup-20261214-020000.zip`, fileName: "islamic-guide-backup-20261214-020000.zip", sizeBytes: 21_400_000, trigger: "auto", status: "ok", createdAt: isoDaysAgo(5) },
  { runId: 1, path: `${backupFolder}\\islamic-guide-backup-20261201-021500.zip`, fileName: "islamic-guide-backup-20261201-021500.zip", sizeBytes: 20_100_000, trigger: "manual", status: "ok", createdAt: isoDaysAgo(18) },
];
const runs: { id: number; path: string; sizeBytes: number; trigger: string; status: string; error?: string; createdAt: string }[] = [
  { id: 2, path: backups[0].path, sizeBytes: backups[0].sizeBytes, trigger: "auto", status: "ok", createdAt: backups[0].createdAt },
  { id: 1, path: backups[1].path, sizeBytes: backups[1].sizeBytes, trigger: "manual", status: "ok", createdAt: backups[1].createdAt },
];

function backupStatus() {
  const lastRun = runs[0] ?? null;
  return {
    config: { ...backupCfg }, backups: backups.length, totalBytes: backups.reduce((n, b) => n + b.sizeBytes, 0),
    running: backupRunning, lastRun, lastBackupAt: lastRun?.createdAt ?? "",
    nextAutoAt: backupCfg.autoEnabled ? `${todayISO()}T${backupCfg.autoTime}:00` : "",
  };
}

function backupStamp(d = new Date()): string {
  const p = (n: number) => (n < 10 ? `0${n}` : String(n));
  return `${d.getFullYear()}${p(d.getMonth() + 1)}${p(d.getDate())}-${p(d.getHours())}${p(d.getMinutes())}${p(d.getSeconds())}`;
}

const backupHandlers: Record<string, Handler> = {
  "BackupService.Status": () => backupStatus(),
  "BackupService.ListBackups": () => clone(backups).sort((a, b) => b.createdAt.localeCompare(a.createdAt)),
  "BackupService.ValidateBackup": ([path]) => {
    const p = String(path ?? "");
    const found = backups.find((b) => b.path === p || b.fileName === p);
    const fileName = p.split(/[\\/]/).pop() ?? "";
    if (!found && !/\.zip$/i.test(p)) {
      return { ok: false, path: p, fileName, sizeBytes: 0, entries: 0, attachments: 0, manifest: null, problems: ["ফাইল পাওয়া যায়নি বা বৈধ ব্যাকআপ আর্কাইভ নয়।"] };
    }
    const sizeBytes = found?.sizeBytes ?? 19_800_000;
    return {
      ok: true, path: p, fileName, sizeBytes, entries: 14, attachments: 2,
      manifest: {
        format: "islamic-guide-backup", formatVersion: 1, appVersion: "0.1.0", schemaVersion: 12,
        createdAt: found?.createdAt ?? nowISO(),
        packs: packs.filter((x) => x.installed).map((x) => ({ packId: x.id, version: x.version, checksum: x.checksum })),
        rowCounts: { quran_ayahs: 6236, hadiths: 7563, duas: 14, journal_entries: 3, prayer_log: 0 },
        migrations: [{ module: "core", version: 12 }], dbFile: "islamic-guide.db", dbSize: 11_200_000, dbSha256: "mock",
      },
      problems: [],
    };
  },
  "BackupService.BackupNow": async () => {
    if (backupRunning) throw new Error("backup: another backup is already running");
    backupRunning = true;
    const id = nextRunId++;
    const stamp = backupStamp();
    const fileName = `islamic-guide-backup-${stamp}.zip`;
    const path = `${backupCfg.targetFolder}\\${fileName}`;
    const stages: [string, number, string][] = [
      ["prepare", 10, "প্রস্তুতি নেওয়া হচ্ছে…"], ["database", 40, "ডাটাবেস কপি হচ্ছে…"],
      ["attachments", 60, "সংযুক্তি যোগ হচ্ছে…"], ["manifest", 75, "ম্যানিফেস্ট তৈরি হচ্ছে…"],
      ["compress", 90, "কম্প্রেস হচ্ছে…"], ["verify", 100, "যাচাই সম্পন্ন"],
    ];
    try {
      for (const [stage, percent, message] of stages) {
        emit("backup:progress", { runId: id, stage, percent, message });
        await sleep(160);
      }
      const item: MockBackup = { runId: id, path, fileName, sizeBytes: 21_800_000, trigger: "manual", status: "ok", createdAt: nowISO() };
      backups.unshift(item);
      runs.unshift({ id, path, sizeBytes: item.sizeBytes, trigger: "manual", status: "ok", createdAt: item.createdAt });
      // Apply retention to completed backups.
      while (backups.length > backupCfg.retention) {
        const drop = backups.pop();
        if (drop) {
          const ri = runs.findIndex((r) => r.id === drop.runId);
          if (ri >= 0) runs.splice(ri, 1);
        }
      }
      emitChanged("backup", "created");
      return clone(item);
    } finally {
      backupRunning = false;
    }
  },
  "BackupService.RestoreBackup": async ([path, opts]) => {
    const p = String(path ?? "");
    const found = backups.find((b) => b.path === p || b.fileName === p);
    if (!found) throw new Error("backup: file not found");
    for (const [stage, percent] of [["validate", 15], ["safety", 35], ["restore", 70], ["finalize", 100]] as [string, number][]) {
      emit("backup:progress", { runId: found.runId, stage, percent, message: "রিস্টোর হচ্ছে…" });
      await sleep(150);
    }
    let safetyBackup = null;
    if (!opts?.skipSafetyBackup) {
      const id = nextRunId++;
      const fileName = `islamic-guide-backup-before-restore-${backupStamp()}.zip`;
      safetyBackup = { runId: id, path: `${backupCfg.targetFolder}\\${fileName}`, fileName, sizeBytes: 21_700_000, trigger: "safety", status: "ok", createdAt: nowISO() };
      backups.unshift(safetyBackup);
    }
    emitChanged("backup", "restored");
    emitChanged("system", "restored");
    return {
      restoredFrom: found.path, safetyBackup: safetyBackup ? clone(safetyBackup) : null, appliedSettings: 5,
      packs: { missing: [], added: [] }, restoredAt: nowISO(),
    };
  },
  "BackupService.DeleteBackup": ([path]) => {
    const i = backups.findIndex((b) => b.path === String(path) || b.fileName === String(path));
    if (i < 0) throw new Error("backup: file not found");
    const [removed] = backups.splice(i, 1);
    const ri = runs.findIndex((r) => r.id === removed.runId);
    if (ri >= 0) runs.splice(ri, 1);
    emitChanged("backup", "deleted");
    return null;
  },
  "BackupService.SetRetention": ([n]) => {
    backupCfg.retention = Math.max(1, Math.min(50, Math.trunc(Number(n) || 7)));
    emitChanged("backup", "config");
    return { ...backupCfg };
  },
  "BackupService.SetAuto": ([enabled, time]) => {
    const t = String(time ?? "02:00");
    if (!/^([01]\d|2[0-3]):[0-5]\d$/.test(t)) throw new Error("backup: validation time must be HH:MM");
    backupCfg.autoEnabled = Boolean(enabled);
    backupCfg.autoTime = t;
    emitChanged("backup", "config");
    return { ...backupCfg };
  },
  "BackupService.SetTargetFolder": ([dir]) => {
    const d = String(dir ?? "").trim();
    if (!d) throw new Error("backup: target folder is required");
    backupCfg.targetFolder = d;
    emitChanged("backup", "config");
    return { ...backupCfg };
  },
};

// ---------- Home ----------
function greeting() {
  const h = new Date().getHours();
  let textBn = "শুভ সকাল";
  let partOfDay = "morning";
  if (h >= 4 && h < 12) { textBn = "শুভ সকাল"; partOfDay = "morning"; }
  else if (h >= 12 && h < 16) { textBn = "শুভ অপরাহ্ন"; partOfDay = "afternoon"; }
  else if (h >= 16 && h < 18) { textBn = "শুভ বিকেল"; partOfDay = "afternoon"; }
  else if (h >= 18 && h < 20) { textBn = "শুভ সন্ধ্যা"; partOfDay = "evening"; }
  else { textBn = "শুভ রাত্রি"; partOfDay = "night"; }
  return { textBn, name: settings.profile_name ?? "", partOfDay };
}

const homeHandlers: Record<string, Handler> = {
  "HomeService.Greeting": () => greeting(),
  "HomeService.Dashboard": () => {
    const d = today();
    const hp = hijriParts(d, Number(settings.hijri_adjustment ?? "0") || 0);
    const bn = banglaParts(d);
    const times = computeDayTimes(d);
    const np = nextPrayerInfo();
    const qibla = qiblaFor(23.8103, 90.4125);
    const card = dailyCard(d);
    const lr = lastReadPort();
    const ws = worshipSummaryPort(d);
    return {
      date: d, timezone: settings.timezone ?? "Asia/Dhaka", greeting: greeting(),
      hijri: { ...hp, banglaDate: bn.formatted },
      prayer: {
        date: d, times: { imsak: times.imsak, fajr: times.fajr, sunrise: times.sunrise, dhuhr: times.dhuhr, asr: times.asr, maghrib: times.maghrib, isha: times.isha },
        next: { prayer: np.prayer, nameBn: np.nameBn, time: np.time, remainingSeconds: np.remainingSeconds, tomorrow: np.tomorrow },
        qiblaBearing: qibla.bearing, cityBn: "ঢাকা",
      },
      daily: {
        date: d, ayahRead: card.ayah.read, hadithRead: card.hadith.read, ayahSaved: card.ayah.saved, hadithSaved: card.hadith.saved,
        ayah: { surah: card.ayah.surah, ayah: card.ayah.ayah, surahNameBn: card.ayah.surahNameBn, textAr: card.ayah.textAr, textBn: card.ayah.textBn, reference: card.ayah.reference },
        hadith: { collectionId: card.hadith.collectionId, collectionName: card.hadith.collectionName, hadithNumber: card.hadith.hadithNumber, reference: card.hadith.reference, textAr: card.hadith.textAr, textBn: card.hadith.textBn, grade: card.hadith.grade },
      },
      lastRead: lr,
      worship: ws,
      warnings: [],
    };
  },
};

// ---------- Global search ----------
const SEARCH_LABELS: Record<string, string> = { quran: "কুরআন", hadith: "হাদিস", duas: "দুআ", journal: "জার্নাল" };

function globalSearch(query: string, limitIn: number) {
  const q = query.trim();
  const limit = Math.max(1, Math.min(20, Number(limitIn) || 5));
  if (!q) return { query: q, limit, groups: [], total: 0, partial: false };
  const groups: { kind: string; label: string; hits: any[]; total: number }[] = [];
  const total = { n: 0 };
  const clamp = (s: unknown) => { const str = String(s ?? ""); return str.length > 140 ? `${str.slice(0, 137)}…` : str; };

  const qRes = searchQuranMock(q, limit);
  if (qRes.total > 0) {
    groups.push({
      kind: "quran", label: SEARCH_LABELS.quran, total: qRes.total,
      hits: qRes.hits.map((h) => ({ kind: "quran", title: `${h.surahNameBn} ${h.ayah}`, snippet: clamp(h.textBn), ref: `${h.surahNameBn} ${h.ayah}`, route: "quran.reader", params: { surah: h.surahId, ayah: h.ayah } })),
    });
    total.n += qRes.total;
  }
  const hRes = searchHadithMock(q, limit);
  if (hRes.total > 0) {
    groups.push({
      kind: "hadith", label: SEARCH_LABELS.hadith, total: hRes.total,
      hits: hRes.hits.slice(0, limit).map((h) => ({ kind: "hadith", title: h.reference, snippet: clamp(h.textBn), ref: h.reference, route: "hadith.reader", params: { collectionId: h.collectionId, number: h.hadithNumber } })),
    });
    total.n += hRes.total;
  }
  const dRes = searchDuasMock(q, limit);
  if (dRes.total > 0) {
    groups.push({
      kind: "duas", label: SEARCH_LABELS.duas, total: dRes.total,
      hits: dRes.items.map((d) => ({ kind: "duas", title: d.titleBn, snippet: clamp(d.meaningBn), ref: d.referenceBn, route: "duas", params: { duaId: d.id, categoryId: d.categoryId } })),
    });
    total.n += dRes.total;
  }
  const jRes = searchJournalMock(q, limit) as { items: any[]; total: number };
  if (jRes.total > 0) {
    groups.push({
      kind: "journal", label: SEARCH_LABELS.journal, total: jRes.total,
      hits: jRes.items.map((e) => ({ kind: "journal", title: e.title, snippet: clamp(e.excerpt), ref: e.entryDate, route: "journal", params: { entryId: e.id } })),
    });
    total.n += jRes.total;
  }
  return { query: q, limit, groups, total: total.n, partial: false };
}

const searchHandlers: Record<string, Handler> = {
  "SearchService.Global": ([q, limit]) => globalSearch(String(q ?? ""), Number(limit) || 5),
};

export const systemHandlers: Record<string, Handler> = {
  ...appHandlers,
  ...contentHandlers,
  ...backupHandlers,
  ...homeHandlers,
  ...searchHandlers,
};

// MCP state shared with AppService.GetStatus (kept here to avoid circular imports).
let mcpRunning = true;
let mcpPort = 11437;
export function setMcpRuntime(running: boolean, port: number): void {
  mcpRunning = running;
  mcpPort = port;
}
export function getMcpRuntime(): { running: boolean; port: number } {
  return { running: mcpRunning, port: mcpPort };
}
export { today };
