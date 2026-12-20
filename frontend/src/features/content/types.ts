// Content pack and storage view types.

export interface ContentPack {
  id: string;
  version: string;
  kind: string;
  language: string;
  title: string;
  description: string;
  source: string;
  license: string;
  checksum: string;
  sizeBytes: number;
  rowCount: number;
  bundled: boolean;
  installed: boolean;
  installedAt?: string;
}

export interface StorageStats {
  dataDirBytes: number;
  databaseBytes: number;
  attachmentsBytes: number;
  backupsBytes: number;
  packsBytes: number;
  installedPacks: number;
}
