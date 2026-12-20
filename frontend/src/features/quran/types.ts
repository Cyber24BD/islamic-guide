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
