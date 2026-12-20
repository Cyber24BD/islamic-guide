// Hadith reader preferences: Arabic/Bangla text size and section visibility.
export const ARABIC_SIZES = [22, 26, 30, 34];
export const BANGLA_SIZES = [15.5, 17.5, 19.5, 22];
const STORAGE_KEY = "ig.hadith.reader";

class HadithReaderState {
  arabicStep = $state(1);
  banglaStep = $state(1);
  showArabic = $state(true);
  showBangla = $state(true);
  private loaded = false;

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
        banglaStep: number;
        showArabic: boolean;
        showBangla: boolean;
      }>;
      if (typeof saved.arabicStep === "number") this.arabicStep = Math.max(0, Math.min(3, saved.arabicStep));
      if (typeof saved.banglaStep === "number") this.banglaStep = Math.max(0, Math.min(3, saved.banglaStep));
      if (typeof saved.showArabic === "boolean") this.showArabic = saved.showArabic;
      if (typeof saved.showBangla === "boolean") this.showBangla = saved.showBangla;
    } catch {
      /* ignore corrupt prefs */
    }
  }

  private persist(): void {
    if (typeof localStorage === "undefined") return;
    try {
      localStorage.setItem(
        STORAGE_KEY,
        JSON.stringify({
          arabicStep: this.arabicStep,
          banglaStep: this.banglaStep,
          showArabic: this.showArabic,
          showBangla: this.showBangla,
        }),
      );
    } catch {
      /* storage may be unavailable */
    }
  }

  get arabicPx(): number {
    return ARABIC_SIZES[this.arabicStep] ?? ARABIC_SIZES[1];
  }
  get banglaPx(): number {
    return BANGLA_SIZES[this.banglaStep] ?? BANGLA_SIZES[1];
  }

  setArabicStep(step: number): void {
    this.arabicStep = Math.max(0, Math.min(3, step));
    this.persist();
  }
  setBanglaStep(step: number): void {
    this.banglaStep = Math.max(0, Math.min(3, step));
    this.persist();
  }
  setShowArabic(show: boolean): void {
    this.showArabic = show;
    this.persist();
  }
  setShowBangla(show: boolean): void {
    this.showBangla = show;
    this.persist();
  }
}

export const hadithReader = new HadithReaderState();
