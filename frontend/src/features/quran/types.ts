// Quran view types mirroring the Go models.
export interface Surah {
  id: number;
  nameAr: string;
  nameBn: string;
  meaningBn: string;
  revelation: string;
  ayahCount: number;
}

export interface Ayah {
  surahId: number;
  ayah: number;
  textAr: string;
  textBn: string;
}

export interface SurahDetail extends Surah {
  translationId: string;
  ayahs: Ayah[];
}

export interface SurahHighlight {
  ayah: string;
  titleBn: string;
  noteBn: string;
}

export interface SurahInfo {
  surahId: number;
  nameBn: string;
  nameAr: string;
  meaningBn: string;
  revelation: string;
  ayahCount: number;
  otherNamesBn: string;
  revelationOrder: number;
  pagesBn: string;
  contextBn: string;
  reasonBn: string;
  audienceBn: string;
  centralThemeBn: string;
  topics: string[];
  stories: string[];
  highlights: SurahHighlight[];
  lessons: string[];
  noteBn: string;
  sajdahAyah: number;
}

export interface SearchHit {
  surahId: number;
  ayah: number;
  surahNameBn: string;
  textAr: string;
  textBn: string;
  snippet: string;
  translationId: string;
  matched: string;
}

export interface SearchResult {
  hits: SearchHit[];
  total: number;
}

export interface Bookmark {
  id: number;
  surahId: number;
  ayah: number;
  surahNameBn: string;
  textAr: string;
  textBn: string;
  note: string;
  createdAt: string;
}

export interface LastRead {
  surahId: number;
  ayah: number;
  surahNameBn: string;
  textAr: string;
  textBn: string;
  updatedAt: string;
  exists: boolean;
}

export interface Reciter {
  id: string;
  nameBn: string;
  nameEn: string;
  nameAr: string;
  style: "murattal" | "mujawwad" | string;
  noteBn: string;
  source: string;
  bitrateKbps: number;
}

export interface SurahAudio {
  reciterId: string;
  surahId: number;
  surahNameBn: string;
  surahNameAr: string;
  url: string;
  remoteUrl: string;
  downloaded: boolean;
  sizeBytes: number;
}

export interface AudioDownload {
  reciterId: string;
  surahId: number;
  surahNameBn: string;
  sizeBytes: number;
  downloadedAt: string;
}

export type TrackerMode = "reading" | "listening";

export interface TrackerSettings {
  readingMonthlyGoal: number;
  listeningMonthlyGoal: number;
  khatmTargetDays: number;
}

export interface TrackerCycle {
  mode: TrackerMode | string;
  cycleId: number;
  startedAt: string;
  completedSurahs: number;
  totalSurahs: number;
  percent: number;
  targetDays: number;
}

export interface TrackerCurrent {
  reading: TrackerCycle;
  listening: TrackerCycle;
}

export interface PeriodStats {
  year: number;
  month: number;
  reading: number;
  listening: number;
  total: number;
  readingDays: number;
  listeningDays: number;
}

export interface MonthStats {
  month: number;
  reading: number;
  listening: number;
  readingDays: number;
  listeningDays: number;
}

export interface LifetimeStats {
  reading: number;
  listening: number;
  total: number;
  readingDays: number;
  listeningDays: number;
  firstAt?: string;
  lastAt?: string;
}

export interface KhatmCompletion {
  id: number;
  mode: TrackerMode | string;
  cycleId: number;
  startedAt: string;
  completedAt: string;
  durationDays: number;
}

export interface TrackerOverview {
  today: string;
  settings: TrackerSettings;
  current: TrackerCurrent;
  thisMonth: PeriodStats;
  previousMonth: PeriodStats;
  thisYear: PeriodStats;
  previousYear: PeriodStats;
  lifetime: LifetimeStats;
  selectedYear: number;
  selectedMonth: number;
  selectedStats: PeriodStats;
  months: MonthStats[];
  years: number[];
  recent: KhatmCompletion[];
}

export interface MarkSurahResult {
  mode: TrackerMode | string;
  surahId: number;
  cycleId: number;
  completedSurahs: number;
  khatmCompleted: boolean;
}
