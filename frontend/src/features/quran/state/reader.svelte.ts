// Feature-owned reader preferences (font sizes, translation visibility, translation id).
import { listTranslations } from "../../../lib/api/quran";

export interface TranslationOption {
  id: string;
  nameBn: string;
  author: string;
  language: string;
  source: string;
  license: string;
  isDefault: boolean;
}

export const ARABIC_SIZES = [21, 25, 30, 36];
export const TRANSLATION_SIZES = [14, 15.5, 17.5, 20];
const STORAGE_KEY = "ig.quran.reader";

class ReaderState {
  arabicStep = $state(1);
  translationStep = $state(1);
  showTranslation = $state(true);
  translationId = $state("bn-default");
  translations = $state<TranslationOption[]>([]);
  private loaded = false;
  private translationsLoaded = false;

  init(): void {
    if (this.loaded || typeof localStorage === "undefined") {
      this.loaded = true;
      return;
    }
    this.loaded = true;
    try {
      const raw = localStorage.getItem(STORAGE_KEY);
      if (!raw) return;
      const saved = JSON.parse(raw) as Partial<{
        arabicStep: number;
        translationStep: number;
        showTranslation: boolean;
        translationId: string;
      }>;
      if (typeof saved.arabicStep === "number") this.arabicStep = Math.max(0, Math.min(3, saved.arabicStep));
      if (typeof saved.translationStep === "number") this.translationStep = Math.max(0, Math.min(3, saved.translationStep));
      if (typeof saved.showTranslation === "boolean") this.showTranslation = saved.showTranslation;
      if (typeof saved.translationId === "string" && saved.translationId) this.translationId = saved.translationId;
    } catch {
      /* ignore corrupt prefs */
    }
  }

  private persist(): void {
    try {
      if (typeof localStorage === "undefined") return;
      localStorage.setItem(
        STORAGE_KEY,
        JSON.stringify({
          arabicStep: this.arabicStep,
          translationStep: this.translationStep,
          showTranslation: this.showTranslation,
          translationId: this.translationId,
        }),
      );
    } catch {
      /* storage may be unavailable */
    }
  }

  get arabicPx(): number {
    return ARABIC_SIZES[this.arabicStep] ?? ARABIC_SIZES[1];
  }
  get translationPx(): number {
    return TRANSLATION_SIZES[this.translationStep] ?? TRANSLATION_SIZES[1];
  }

  setArabicStep(step: number): void {
    this.arabicStep = Math.max(0, Math.min(3, step));
    this.persist();
  }
  setTranslationStep(step: number): void {
    this.translationStep = Math.max(0, Math.min(3, step));
    this.persist();
  }
  setShowTranslation(show: boolean): void {
    this.showTranslation = show;
    this.persist();
  }
  setTranslationId(id: string): void {
    if (!id) return;
    this.translationId = id;
    this.persist();
  }

  async loadTranslations(): Promise<void> {
    if (this.translationsLoaded) return;
    try {
      const list = (await listTranslations()) as TranslationOption[];
      this.translations = list;
      if (!list.some((x) => x.id === this.translationId) && list.length > 0) {
        this.translationId = list.find((x) => x.isDefault)?.id ?? list[0].id;
      }
      this.translationsLoaded = true;
    } catch {
      /* keep default id */
    }
  }
}

export const reader = new ReaderState();
