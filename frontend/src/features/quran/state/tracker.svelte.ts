// Quran khatm tracker shared state: dashboard data, period browsing, goals and events.
import { errorText } from "../../../lib/api/errors";
import { onEvent, type TrackerEventPayload } from "../../../lib/api/events";
import { getTrackerDashboard, markSurahFinished, updateTrackerSettings } from "../../../lib/api/quran";
import { t } from "../../../lib/i18n";
import { notify } from "../../../lib/stores/notifications.svelte";
import type { MarkSurahResult, TrackerMode, TrackerOverview, TrackerSettings } from "../types";

class QuranTrackerState {
  data = $state<TrackerOverview | null>(null);
  loading = $state(false);
  error = $state("");
  saving = $state(false);

  private started = false;
  private year = 0;
  private month = 0;
  private seq = 0;

  init(): void {
    if (this.started) return;
    this.started = true;
    if (typeof window !== "undefined") {
      onEvent<TrackerEventPayload>("quran:tracker-updated", (p) => this.onTrackerEvent(p));
    }
    void this.load(0, 0, false);
  }

  private onTrackerEvent(p: TrackerEventPayload): void {
    if (!p) return;
    if (p.khatmCompleted) {
      notify.toast(t(p.mode === "listening" ? "quran.trackerToastListening" : "quran.trackerToastReading"), "success");
    }
    void this.load(this.year, this.month, true);
  }

  async load(year = this.year, month = this.month, silent = false): Promise<void> {
    if (!silent) this.loading = true;
    this.error = "";
    const mine = ++this.seq;
    try {
      const res = (await getTrackerDashboard(year, month)) as TrackerOverview;
      if (mine !== this.seq) return;
      this.data = res;
      this.year = res.selectedYear;
      this.month = res.selectedMonth;
    } catch (e) {
      if (mine === this.seq) this.error = errorText(e);
    } finally {
      if (mine === this.seq) this.loading = false;
    }
  }

  refresh(): void {
    void this.load(this.year, this.month, true);
  }

  async setPeriod(year: number, month: number): Promise<void> {
    this.year = year;
    this.month = month;
    await this.load(year, month, false);
  }

  async saveSettings(input: TrackerSettings): Promise<void> {
    this.saving = true;
    try {
      await updateTrackerSettings(input);
      await this.load(this.year, this.month, true);
    } finally {
      this.saving = false;
    }
  }

  async markSurah(mode: TrackerMode, surah: number): Promise<MarkSurahResult | null> {
    this.init();
    try {
      return (await markSurahFinished(mode, surah)) as MarkSurahResult;
    } catch {
      return null; // tracking is best-effort and never interrupts reading/listening
    }
  }
}

export const tracker = new QuranTrackerState();
