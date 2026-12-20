import { call, type Status } from "./client";

export type { Status };

export function getStatus(): Promise<Status> {
  return call<Status>("AppService.GetStatus");
}

export async function getSettings(): Promise<Record<string, string>> {
  const res = await call<Record<string, string | undefined> | null>("AppService.GetSettings");
  const out: Record<string, string> = {};
  if (res) {
    for (const [k, v] of Object.entries(res)) if (typeof v === "string") out[k] = v;
  }
  return out;
}

export function setSetting(key: string, value: string): Promise<void> {
  return call<void>("AppService.SetSetting", [key, value]);
}

export function openDataFolder(): Promise<void> {
  return call<void>("AppService.OpenDataFolder");
}

export function getPlatformInfo(): Promise<{ os: string; serverSupported: boolean; openFolder: boolean }> {
  return call("AppService.PlatformInfo");
}
