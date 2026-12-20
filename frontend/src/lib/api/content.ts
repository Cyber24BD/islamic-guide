import { call } from "./client";

export function listPacks(): Promise<any[]> {
  return call<any[]>("ContentService.ListPacks").then((r) => r ?? []);
}
export function installPack(packId: string): Promise<any> {
  return call("ContentService.InstallPack", [packId]);
}
export function installPackArchive(path: string): Promise<any> {
  return call("ContentService.InstallPackArchive", [path]);
}
export function removePack(packId: string): Promise<number> {
  return call<number>("ContentService.RemovePack", [packId]).then((r) => r ?? 0);
}
export function storageStats(): Promise<any> {
  return call("ContentService.StorageStats");
}
export function compactDatabase(): Promise<[number, number]> {
  return call<[number, number]>("ContentService.CompactDatabase");
}
