import { call } from "./client";

export function backupStatus(): Promise<any> {
  return call("BackupService.Status");
}
export function listBackups(): Promise<any[]> {
  return call<any[]>("BackupService.ListBackups").then((r) => r ?? []);
}
export function validateBackup(path: string): Promise<any> {
  return call("BackupService.ValidateBackup", [path]);
}
export function createBackupNow(): Promise<any> {
  return call("BackupService.BackupNow");
}
export function restoreBackup(path: string, opts: { skipSafetyBackup?: boolean } = {}): Promise<any> {
  return call("BackupService.RestoreBackup", [path, { skipSafetyBackup: Boolean(opts.skipSafetyBackup) }]);
}
export function deleteBackup(path: string): Promise<void> {
  return call<void>("BackupService.DeleteBackup", [path]);
}
export function setBackupRetention(n: number): Promise<any> {
  return call("BackupService.SetRetention", [n]);
}
export function setBackupAuto(enabled: boolean, timeHHMM: string): Promise<any> {
  return call("BackupService.SetAuto", [enabled, timeHHMM]);
}
export function setBackupTargetFolder(dir: string): Promise<any> {
  return call("BackupService.SetTargetFolder", [dir]);
}
