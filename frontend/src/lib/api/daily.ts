import { call } from "./client";

export function dailyToday(): Promise<any> {
  return call("DailyService.GetToday");
}
export function dailyByDate(date: string): Promise<any> {
  return call("DailyService.GetByDate", [date]);
}
export function dailyMarkRead(date: string, kind: string): Promise<any> {
  return call("DailyService.MarkRead", [date, kind]);
}
export function dailyNext(date: string, kind: string): Promise<any> {
  return call("DailyService.Next", [date, kind]);
}
export function dailyToggleSaved(date: string, kind: string): Promise<any> {
  return call("DailyService.ToggleSaved", [date, kind]);
}
export function dailyHistory(from: string, to: string): Promise<any[]> {
  return call<any[]>("DailyService.History", [from, to]).then((r) => r ?? []);
}
export function dailyReminderSettings(): Promise<any> {
  return call("DailyService.GetReminderSettings");
}
export function setDailyReminderSettings(settings: { enabled: boolean; time: string }): Promise<any> {
  return call("DailyService.SetReminderSettings", [settings]);
}
