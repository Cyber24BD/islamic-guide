import { call } from "./client";

export function listCollections(): Promise<any[]> {
  return call<any[]>("HadithService.ListCollections").then((r) => r ?? []);
}
export function listBooks(collectionId: string): Promise<any[]> {
  return call<any[]>("HadithService.ListBooks", [collectionId]).then((r) => r ?? []);
}
export function listHadiths(collectionId: string, bookNumber: number, page = 1, pageSize = 20): Promise<any> {
  return call("HadithService.ListHadiths", [collectionId, bookNumber, page, pageSize]);
}
export function getHadith(collectionId: string, number: string): Promise<any> {
  return call("HadithService.GetHadith", [collectionId, number]);
}
export function searchHadith(query: string, collectionId = "", limit = 20, offset = 0): Promise<any> {
  return call("HadithService.Search", [query, collectionId, limit, offset]);
}
export function listHadithBookmarks(): Promise<any[]> {
  return call<any[]>("HadithService.ListBookmarks").then((r) => r ?? []);
}
export function addHadithBookmark(collectionId: string, number: string, note = ""): Promise<any> {
  return call("HadithService.AddBookmark", [collectionId, number, note]);
}
export function getAdjacent(collectionId: string, number: string): Promise<any> {
  return call("HadithService.GetAdjacent", [collectionId, number]);
}
export function deleteHadithBookmark(id: number): Promise<void> {
  return call<void>("HadithService.DeleteBookmark", [id]);
}
