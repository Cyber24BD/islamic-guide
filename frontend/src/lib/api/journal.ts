import { call } from "./client";

export interface JournalFilter {
  tag?: string;
  from?: string;
  to?: string;
  page?: number;
  pageSize?: number;
}

export function listJournal(filter: JournalFilter = {}): Promise<any> {
  const f = { tag: "", from: "", to: "", page: 1, pageSize: 20, ...filter };
  return call("JournalService.List", [f]);
}
export function getJournalEntry(id: number): Promise<any> {
  return call("JournalService.Get", [id]);
}
export function createJournalEntry(input: { title: string; body: string; entryDate: string; tags: string[] }): Promise<any> {
  return call("JournalService.Create", [input]);
}
export function updateJournalEntry(
  id: number,
  input: { title: string; body: string; entryDate: string; tags: string[] },
): Promise<any> {
  return call("JournalService.Update", [id, input]);
}
export function deleteJournalEntry(id: number): Promise<void> {
  return call<void>("JournalService.Delete", [id]);
}
export function journalTags(): Promise<any[]> {
  return call<any[]>("JournalService.ListTags").then((r) => r ?? []);
}
export function searchJournal(query: string, limit = 20, offset = 0): Promise<any> {
  return call("JournalService.Search", [query, limit, offset]);
}
