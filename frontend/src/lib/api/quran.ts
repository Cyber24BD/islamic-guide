import { call } from "./client";

export function listSurahs(): Promise<any[]> {
  return call<any[]>("QuranService.ListSurahs").then((r) => r ?? []);
}
export function listTranslations(): Promise<any[]> {
  return call<any[]>("QuranService.ListTranslations").then((r) => r ?? []);
}
export function getSurah(number: number, translationId = ""): Promise<any> {
  return call("QuranService.GetSurah", [number, translationId]);
}
export function getAyah(surah: number, ayah: number, translationId = ""): Promise<any> {
  return call("QuranService.GetAyah", [surah, ayah, translationId]);
}
export function searchQuran(query: string, translationId: string, limit = 20, offset = 0): Promise<any> {
  return call("QuranService.Search", [query, translationId, limit, offset]);
}
export function getLastRead(): Promise<any> {
  return call("QuranService.GetLastRead");
}
export function setLastRead(surah: number, ayah: number): Promise<any> {
  return call("QuranService.SetLastRead", [surah, ayah]);
}
export function listQuranBookmarks(): Promise<any[]> {
  return call<any[]>("QuranService.ListBookmarks").then((r) => r ?? []);
}
export function addQuranBookmark(surah: number, ayah: number, note = ""): Promise<any> {
  return call("QuranService.AddBookmark", [surah, ayah, note]);
}
export function deleteQuranBookmark(id: number): Promise<void> {
  return call<void>("QuranService.DeleteBookmark", [id]);
}
