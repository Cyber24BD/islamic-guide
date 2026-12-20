import { call } from "./client";

export function worshipItems(): Promise<any[]> {
  return call<any[]>("WorshipService.ListItems").then((r) => r ?? []);
}
export function worshipDay(date: string): Promise<any> {
  return call("WorshipService.GetDay", [date]);
}
export function markWorshipItem(date: string, itemId: number, status: string): Promise<any> {
  return call("WorshipService.MarkItem", [date, itemId, status]);
}
export function worshipSummary(date: string): Promise<any> {
  return call("WorshipService.Summary", [date]);
}
export function qazaSummary(): Promise<any> {
  return call("WorshipService.GetQazaSummary");
}
export function addQaza(prayer: string, kind: string, count: number, note = ""): Promise<any> {
  return call("WorshipService.AddQaza", [prayer, kind, count, note]);
}
export function updateQaza(id: number, count: number, note = ""): Promise<any> {
  return call("WorshipService.UpdateQaza", [id, count, note]);
}
export function deleteQaza(id: number): Promise<void> {
  return call<void>("WorshipService.DeleteQaza", [id]);
}
export function markQazaMadeUp(date: string, prayer: string, kind: string, count: number): Promise<any> {
  return call("WorshipService.MarkQazaMadeUp", [date, prayer, kind, count]);
}
export function listHabits(includeArchived = false): Promise<any[]> {
  return call<any[]>("WorshipService.ListHabits", [includeArchived]).then((r) => r ?? []);
}
export function addHabit(name: string, icon: string, targetType: string, targetValue: number): Promise<any> {
  return call("WorshipService.AddHabit", [name, icon, targetType, targetValue]);
}
export function updateHabit(id: number, name: string, icon: string, targetType: string, targetValue: number): Promise<any> {
  return call("WorshipService.UpdateHabit", [id, name, icon, targetType, targetValue]);
}
export function archiveHabit(id: number): Promise<any> {
  return call("WorshipService.ArchiveHabit", [id]);
}
export function deleteHabit(id: number): Promise<void> {
  return call<void>("WorshipService.DeleteHabit", [id]);
}
export function logHabit(habitId: number, date: string, value: number): Promise<any> {
  return call("WorshipService.LogHabit", [habitId, date, value]);
}
export function habitHistory(habitId: number, from: string, to: string): Promise<any> {
  return call("WorshipService.HabitHistory", [habitId, from, to]);
}
