// Hadith view types mirroring the Go models.
export interface Collection {
  id: string;
  nameBn: string;
  nameAr: string;
  authorBn: string;
  descriptionBn: string;
  hadithCount: number;
  bookCount: number;
  bundled: boolean;
}

export interface Book {
  collectionId: string;
  bookNumber: number;
  nameBn: string;
  nameEn: string;
  hadithCount: number;
}

export interface Hadith {
  collectionId: string;
  collectionName: string;
  hadithNumber: string;
  arabicNumber: string;
  bookNumber: number;
  bookNameBn: string;
  textAr: string;
  textBn: string;
  grade: string;
  reference: string;
}

export interface HadithPage {
  items: Hadith[];
  total: number;
  page: number;
  pageSize: number;
}

export interface SearchHit {
  collectionId: string;
  collectionName: string;
  hadithNumber: string;
  bookNumber: number;
  reference: string;
  textAr: string;
  textBn: string;
  snippet: string;
  grade: string;
}

export interface SearchResult {
  hits: SearchHit[];
  total: number;
}

export interface Adjacent {
  prev: string;
  next: string;
}

export interface Bookmark {
  id: number;
  collectionId: string;
  collectionName: string;
  hadithNumber: string;
  bookNumber: number;
  bookNameBn: string;
  textAr: string;
  textBn: string;
  reference: string;
  note: string;
  createdAt: string;
}
