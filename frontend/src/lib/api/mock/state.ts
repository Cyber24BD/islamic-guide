// Shared in-memory state for the preview/mock backend.
import type { Status } from "../client";
import { emitMockEvent } from "../events";
import { todayISO, addDays } from "./hijri";
export { addDays };

export const settings: Record<string, string> = {
  theme: "system",
  timezone: "Asia/Dhaka",
  hijri_adjustment: "0",
  profile_name: "মুসলিম",
  mcp_port: "11437",
  mcp_read_only: "0",
  mcp_client_name: "Islamic Guide",
};

export function emit(name: string, payload: unknown): void {
  emitMockEvent(name, payload);
}

export function emitChanged(module: string, action: string, ids?: number[]): void {
  emit("islamic-guide:changed", { module, action, ids });
}

export function nowISO(): string {
  return new Date().toISOString();
}

export function newStatus(): Status {
  return {
    version: "0.1.0",
    appName: "Islamic Guide",
    appNameBn: "ইসলামিক সহায়িকা",
    appId: "com.islamicguide.app",
    dataDir: "/mock/IslamicGuide",
    os: "web",
    schemaVersion: 12,
    ftsSearch: false,
    features: [
      "quran", "hadith", "prayer", "duas", "tasbih", "worship", "daily",
      "journal", "calendar", "ai", "mcp", "backup", "widgets",
    ],
    packs: ["quran-text", "quran-translation-bn-default", "quran-surah-info", "hadith-bukhari", "duas-core"],
    serverSupported: true,
    serverRunning: true,
    serverUrl: "http://127.0.0.1:11437",
    serverPort: 11437,
    startedAt: nowISO(),
    dataDirBytes: 48_000_000,
    tasbihEnabled: true,
    notifications: true,
  };
}

export function hijriAdjustment(): number {
  const n = Number(settings.hijri_adjustment ?? "0");
  return Number.isFinite(n) ? Math.max(-2, Math.min(2, Math.trunc(n))) : 0;
}

export function today(): string {
  return todayISO();
}

/** A small seeded PRNG (mulberry32) for deterministic daily picks. */
export function seeded(seed: number): () => number {
  let a = seed >>> 0;
  return () => {
    a |= 0;
    a = (a + 0x6d2b79f5) | 0;
    let t = Math.imul(a ^ (a >>> 15), 1 | a);
    t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t;
    return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
  };
}

export function hashString(s: string): number {
  let h = 2166136261;
  for (let i = 0; i < s.length; i++) {
    h ^= s.charCodeAt(i);
    h = Math.imul(h, 16777619);
  }
  return h >>> 0;
}

export function sleep(ms: number): Promise<void> {
  return new Promise((resolve) => setTimeout(resolve, ms));
}

export function clone<T>(v: T): T {
  return v === undefined ? v : (JSON.parse(JSON.stringify(v)) as T);
}
