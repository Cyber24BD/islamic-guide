import { call, type Status } from "./client";

export type { Status };

export function getStatus(): Promise<Status> {
  return call<Status>("AppService.GetStatus");
}

export function getSettings(): Promise<Record<string, string>> {
  return call<Record<string, string>>("AppService.GetSettings");
}

export function setSetting(key: string, value: string): Promise<void> {
  return call<void>("AppService.SetSetting", [key, value]);
}
