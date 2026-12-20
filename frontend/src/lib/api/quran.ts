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
export function getSurahInfo(surah: number): Promise<any> {
  return call("QuranService.GetSurahInfo", [surah]);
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
export function listReciters(): Promise<any[]> {
  return call<any[]>("QuranService.ListReciters").then((r) => r ?? []);
}
export function getSurahAudio(reciterId: string, surah: number): Promise<any> {
  return call("QuranService.GetSurahAudio", [reciterId, surah]);
}
export function listAudioDownloads(): Promise<any[]> {
  return call<any[]>("QuranService.ListAudioDownloads").then((r) => r ?? []);
}
export function downloadAudio(reciterId: string, surah: number): Promise<any> {
  return call("QuranService.DownloadAudio", [reciterId, surah]);
}
export function deleteAudioDownload(reciterId: string, surah: number): Promise<void> {
  return call<void>("QuranService.DeleteAudioDownload", [reciterId, surah]);
}
export function getTrackerDashboard(year = 0, month = 0): Promise<any> {
  return call("QuranService.GetTrackerDashboard", [year, month]);
}
export function updateTrackerSettings(settings: unknown): Promise<any> {
  return call("QuranService.UpdateTrackerSettings", [settings]);
}
export function markSurahFinished(mode: string, surah: number): Promise<any> {
  return call("QuranService.MarkSurahFinished", [mode, surah]);
}
