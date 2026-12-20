// Daily ayah & hadith view types.
export interface DailyAyah {
  surah: number;
  ayah: number;
  surahNameBn: string;
  textAr: string;
  textBn: string;
  reference: string;
  read: boolean;
  saved: boolean;
}

export interface DailyHadith {
  collectionId: string;
  collectionName: string;
  hadithNumber: number;
  reference: string;
  textAr: string;
  textBn: string;
  grade: string;
  read: boolean;
  saved: boolean;
}

export interface DailyCard {
  date: string;
  ayah: DailyAyah;
  hadith: DailyHadith;
  bothRead: boolean;
}

export interface DailyHistoryItem {
  date: string;
  kind: string;
  refId: string;
  readAt: string;
  saved: boolean;
}

export interface DailyReminder {
  enabled: boolean;
  time: string;
}
