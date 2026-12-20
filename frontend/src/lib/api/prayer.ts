import { call } from "./client";

export function getPrayerSettings(): Promise<any> {
  return call("PrayerService.GetSettings");
}
export function getTimes(date: string): Promise<any> {
  return call("PrayerService.GetTimes", [date]);
}
export function getMonth(year: number, month: number): Promise<any[]> {
  return call<any[]>("PrayerService.GetMonth", [year, month]).then((r) => r ?? []);
}
export function getNextPrayer(): Promise<any> {
  return call("PrayerService.GetNextPrayer");
}
export function getQibla(): Promise<any> {
  return call("PrayerService.GetQibla");
}
export function qiblaAt(lat: number, lon: number): Promise<any> {
  return call("PrayerService.QiblaAt", [lat, lon]);
}
export function methodList(): Promise<any[]> {
  return call<any[]>("PrayerService.MethodList").then((r) => r ?? []);
}
export function listCities(query: string): Promise<any[]> {
  return call<any[]>("PrayerService.ListCities", [query]).then((r) => r ?? []);
}
export function setLocationCity(cityId: string): Promise<any> {
  return call("PrayerService.SetLocationCity", [cityId]);
}
export function setManualLocation(nameBn: string, lat: number, lon: number, tz: string): Promise<any> {
  return call("PrayerService.SetManualLocation", [nameBn, lat, lon, tz]);
}
export function setMethod(
  method: string,
  madhab: string,
  highLat: string,
  fajrAngle: number | null,
  ishaAngle: number | null,
  ishaMinutes: number | null,
): Promise<any> {
  return call("PrayerService.SetMethod", [method, madhab, highLat, fajrAngle, ishaAngle, ishaMinutes]);
}
export function setPrayerAdjustments(adjustments: Record<string, number>): Promise<any> {
  return call("PrayerService.SetAdjustments", [adjustments]);
}
export function setPrayerReminders(reminders: Record<string, { enabled: boolean; offsetMin: number }>): Promise<any> {
  return call("PrayerService.SetReminders", [reminders]);
}
