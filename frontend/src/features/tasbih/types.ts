// Tasbih view types.
export interface Preset {
  id: number;
  nameBn: string;
  target: number;
  isCustom: boolean;
  sortOrder: number;
  createdAt?: string;
}

export interface Session {
  id: number;
  presetId: number;
  dhikrName: string;
  count: number;
  target: number;
  startedAt: string;
  updatedAt: string;
  endedAt: string;
  completed: boolean;
  active: boolean;
}

export interface DhikrStat {
  dhikrName: string;
  total: number;
  sessions: number;
}

export interface Summary {
  totalCount: number;
  totalSessions: number;
  todayCount: number;
  active: Session | null;
  byDhikr: DhikrStat[];
}
