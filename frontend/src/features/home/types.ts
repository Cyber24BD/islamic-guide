// Shared view types for the home dashboard.
export interface Greeting {
  textBn: string;
  name: string;
  partOfDay: string;
}

export interface HomeHijri {
  year: number;
  month: number;
  day: number;
  monthBn: string;
  weekdayBn: string;
  formatted: string;
  gregorian: string;
  banglaDate: string;
}

export interface PrayerTimesMap {
  imsak: string;
  fajr: string;
  sunrise: string;
  dhuhr: string;
  asr: string;
  maghrib: string;
  isha: string;
  [key: string]: string;
}

export interface NextPrayer {
  prayer: string;
  nameBn: string;
  time: string;
  remainingSeconds: number;
  tomorrow: boolean;
}

export interface HomePrayer {
  date: string;
  times: PrayerTimesMap;
  next: NextPrayer;
  qiblaBearing: number;
  cityBn: string;
}

export interface DailyAyah {
  surah: number;
  ayah: number;
  surahNameBn: string;
  textAr: string;
  textBn: string;
  reference: string;
}

export interface DailyHadith {
  collectionId: string;
  collectionName: string;
  hadithNumber: string;
  reference: string;
  textAr: string;
  textBn: string;
  grade: string;
}

export interface HomeDaily {
  date: string;
  ayahRead: boolean;
  hadithRead: boolean;
  ayahSaved: boolean;
  hadithSaved: boolean;
  ayah: DailyAyah;
  hadith: DailyHadith;
}

export interface LastRead {
  surah: number;
  ayah: number;
  surahNameBn: string;
  textAr: string;
  textBn: string;
  reference: string;
}

export interface WorshipSummary {
  farzDone: number;
  farzTotal: number;
  qazaRemaining: number;
  habitsDone: number;
  habitsTotal: number;
}

export interface Dashboard {
  date: string;
  timezone: string;
  greeting: Greeting;
  hijri: HomeHijri | null;
  prayer: HomePrayer | null;
  daily: HomeDaily | null;
  lastRead: LastRead | null;
  worship: WorshipSummary | null;
  warnings: string[];
}
