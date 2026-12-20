import { call } from "./client";

export function listDuaCategories(): Promise<any[]> {
  return call<any[]>("DuasService.ListCategories").then((r) => r ?? []);
}
export function listDuas(categoryId: number): Promise<any[]> {
  return call<any[]>("DuasService.ListDuas", [categoryId]).then((r) => r ?? []);
}
export function getDua(id: number): Promise<any> {
  return call("DuasService.GetDua", [id]);
}
export function searchDuas(query: string, limit = 20, offset = 0): Promise<any> {
  return call("DuasService.Search", [query, limit, offset]);
}
export function getDailyAdhkar(date: string): Promise<any[]> {
  return call<any[]>("DuasService.GetDailyAdhkar", [date]).then((r) => r ?? []);
}
export function getAdhkarProgress(date: string): Promise<any> {
  return call("DuasService.GetAdhkarProgress", [date]);
}
export function toggleAdhkarItem(date: string, duaId: number): Promise<boolean> {
  return call<boolean>("DuasService.ToggleAdhkarItem", [date, duaId]);
}
export function listDuaBookmarks(): Promise<any[]> {
  return call<any[]>("DuasService.ListBookmarks").then((r) => r ?? []);
}
export function addDuaBookmark(duaId: number): Promise<any> {
  return call("DuasService.AddBookmark", [duaId]);
}
export function deleteDuaBookmark(id: number): Promise<void> {
  return call<void>("DuasService.DeleteBookmark", [id]);
}
export function createCustomDua(input: Record<string, unknown>): Promise<any> {
  return call("DuasService.CreateCustomDua", [input]);
}
export function updateCustomDua(id: number, input: Record<string, unknown>): Promise<any> {
  return call("DuasService.UpdateCustomDua", [id, input]);
}
export function deleteCustomDua(id: number): Promise<void> {
  return call<void>("DuasService.DeleteCustomDua", [id]);
}
