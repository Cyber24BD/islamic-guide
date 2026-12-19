// In-browser mock backend used when the Wails runtime is absent (Vite preview /
// isolated visual QA). Every method mirrors the Go service facades.

import type { Status } from "./client";

const settings: Record<string, string> = {
  theme: "system",
  timezone: "Asia/Dhaka",
  hijri_adjustment: "0",
  profile_name: "মুসলিম",
};

const status: Status = {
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
  packs: ["quran-text", "quran-translation-bn-default", "hadith-bukhari", "duas-core"],
  serverSupported: true,
  serverRunning: true,
  serverUrl: "http://127.0.0.1:11437",
  serverPort: 11437,
  startedAt: new Date().toISOString(),
  dataDirBytes: 48_000_000,
  tasbihEnabled: true,
  notifications: true,
};

/** Dispatches a mock service call. Unknown methods return null. */
export async function dispatch(method: string, args: unknown[]): Promise<unknown> {
  switch (method) {
    case "AppService.GetStatus":
      return { ...status };
    case "AppService.GetSettings":
      return { ...settings };
    case "AppService.SetSetting": {
      const [key, value] = args as [string, string];
      settings[key] = value;
      return null;
    }
    default:
      return mockFeature(method, args);
  }
}

function mockFeature(_method: string, _args: unknown[]): unknown {
  return null;
}
