// Journal view types.
export interface JournalTag {
  id: number;
  name: string;
  color: string;
  count?: number;
}

export interface JournalEntry {
  id: number;
  title: string;
  body: string;
  entryDate: string;
  createdAt: string;
  updatedAt: string;
  tags: JournalTag[];
}

export interface JournalSummary {
  id: number;
  title: string;
  excerpt: string;
  entryDate: string;
  updatedAt: string;
  tags: JournalTag[];
}

export interface JournalPage {
  items: JournalSummary[];
  total: number;
  page: number;
  pageSize: number;
}

export interface JournalSearchResult {
  items: JournalSummary[];
  total: number;
}
