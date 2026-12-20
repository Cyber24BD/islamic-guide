// Worship tracker view types.
export interface WorshipItem {
  id: number;
  key: string;
  titleBn: string;
  kind: string;
  category: string;
  sortOrder: number;
  status?: string;
}

export interface WorshipDay {
  date: string;
  items: WorshipItem[];
  farzDone: number;
  farzTotal: number;
  doneCount: number;
  totalCount: number;
  percent: number;
}

export interface QazaRow {
  prayer: string;
  prayerBn: string;
  kind: string;
  total: number;
  madeUp: number;
  remaining: number;
}

export interface QazaEntry {
  id: number;
  prayer: string;
  kind: string;
  count: number;
  note: string;
  createdAt: string;
  updatedAt: string;
}

export interface QazaMakeup {
  id: number;
  date: string;
  prayer: string;
  kind: string;
  count: number;
  createdAt: string;
}

export interface QazaSummary {
  rows: QazaRow[];
  entries: QazaEntry[];
  makeups: QazaMakeup[];
  totalRemaining: number;
}

export interface Habit {
  id: number;
  nameBn: string;
  icon: string;
  targetType: "check" | "count" | string;
  targetValue: number;
  schedule: string;
  createdAt: string;
  updatedAt: string;
  archivedAt: string;
}

export interface HabitProgress {
  habit: Habit;
  value: number;
  done: boolean;
  streak: number;
  percent: number;
}

export interface HabitLog {
  id: number;
  habitId: number;
  date: string;
  value: number;
  note: string;
  createdAt: string;
}

export interface HabitHistory {
  habit: Habit;
  logs: HabitLog[];
  streak: number;
  bestStreak: number;
  doneDays: number;
}

export interface WorshipSummary {
  date: string;
  farzDone: number;
  farzTotal: number;
  doneCount: number;
  totalCount: number;
  percent: number;
  qazaRemaining: number;
  habits: HabitProgress[];
  habitsDone: number;
  habitsTotal: number;
}
