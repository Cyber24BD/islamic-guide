// Backup and restore view types.

export interface BackupConfig {
  targetFolder: string;
  retention: number;
  autoEnabled: boolean;
  autoTime: string;
}

export interface BackupRun {
  id: number;
  path: string;
  sizeBytes: number;
  trigger: string;
  status: string;
  error?: string;
  createdAt: string;
}

export interface BackupStatus {
  config: BackupConfig;
  backups: number;
  totalBytes: number;
  running: boolean;
  lastRun: BackupRun | null;
  lastBackupAt: string;
  nextAutoAt: string;
}

export interface BackupItem {
  runId: number;
  path: string;
  fileName: string;
  sizeBytes: number;
  trigger: string;
  status: string;
  createdAt: string;
}

export interface BackupManifest {
  format: string;
  formatVersion: number;
  appVersion: string;
  schemaVersion: number;
  createdAt: string;
  packs: { packId: string; version: string; checksum: string }[];
  rowCounts: Record<string, number>;
  migrations: { module: string; version: number }[];
  dbFile: string;
  dbSize: number;
  dbSha256: string;
}

export interface BackupValidation {
  ok: boolean;
  path: string;
  fileName: string;
  sizeBytes: number;
  entries: number;
  attachments: number;
  manifest: BackupManifest | null;
  problems: string[];
}

export interface BackupRestoreResult {
  restoredFrom: string;
  safetyBackup: BackupItem | null;
  appliedSettings: number;
  packs: { missing: string[]; added: string[] };
  restoredAt: string;
}
