// Duas & Adhkar view types.
export interface DuaCategory {
  id: number;
  slug: string;
  titleBn: string;
  descriptionBn: string;
  sortOrder: number;
  icon: string;
  duaCount: number;
}

export interface Dua {
  id: number;
  categoryId: number;
  categoryTitleBn: string;
  titleBn: string;
  textAr: string;
  transliterationBn: string;
  meaningBn: string;
  referenceBn: string;
  repeatCount: number;
  isDaily: boolean;
  dailySlot: string;
  sortOrder: number;
  bookmarked: boolean;
  completed?: boolean;
}

export interface AdhkarProgress {
  date: string;
  done: number;
  total: number;
}

export interface DuaSearchResult {
  items: Dua[];
  total: number;
}

export interface DuaBookmark {
  id: number;
  duaId: number;
  titleBn: string;
  textAr: string;
  meaningBn: string;
  createdAt: string;
}
