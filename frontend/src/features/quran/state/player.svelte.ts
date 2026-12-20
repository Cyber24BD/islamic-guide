// Quran listening player: one HTMLAudio controller shared across all routes so
// playback continues while the user browses other features.
import { errorText } from "../../../lib/api/errors";
import { onEvent, type AudioProgressPayload } from "../../../lib/api/events";
import {
  deleteAudioDownload,
  downloadAudio,
  getSurahAudio,
  listAudioDownloads,
  listReciters,
} from "../../../lib/api/quran";
import { t } from "../../../lib/i18n";
import type { AudioDownload, Reciter, SurahAudio } from "../types";
import { tracker } from "./tracker.svelte";

export const PLAYBACK_RATES = [0.75, 1, 1.25, 1.5];
export type RepeatMode = "off" | "one" | "all";

const STORAGE_KEY = "ig.quran.player";
const DEFAULT_RECITER = "alafasy";

export interface PlayerTrack {
  reciterId: string;
  surahId: number;
  surahNameBn: string;
  surahNameAr: string;
  url: string;
  remoteUrl: string;
  downloaded: boolean;
}

export function downloadKey(reciterId: string, surahId: number): string {
  return `${reciterId}:${surahId}`;
}

class QuranPlayerState {
  reciters = $state<Reciter[]>([]);
  reciterId = $state(DEFAULT_RECITER);
  track = $state<PlayerTrack | null>(null);
  playing = $state(false);
  loading = $state(false);
  error = $state("");
  currentTime = $state(0);
  duration = $state(0);
  rate = $state(1);
  volume = $state(1);
  muted = $state(false);
  repeatMode = $state<RepeatMode>("off");
  downloads = $state<Record<string, AudioDownload>>({});
  downloading = $state<Record<string, number>>({});

  private audio: HTMLAudioElement | null = null;
  private loadSeq = 0;
  private started = false;

  get reciter(): Reciter | undefined {
    return this.reciters.find((r) => r.id === this.reciterId);
  }

  get repeatLabel(): string {
    return this.repeatMode === "one"
      ? t("quran.repeatOne")
      : this.repeatMode === "all"
        ? t("quran.repeatAll")
        : t("quran.repeatOff");
  }

  init(): void {
    if (this.started) return;
    this.started = true;
    this.restore();
    if (typeof window !== "undefined") {
      onEvent<AudioProgressPayload>("quran:audio-progress", (p) => this.onProgress(p));
    }
    void this.refreshCatalog();
  }

  private restore(): void {
    if (typeof localStorage === "undefined") return;
    try {
      const raw = localStorage.getItem(STORAGE_KEY);
      if (!raw) return;
      const saved = JSON.parse(raw) as Partial<{
        reciterId: string;
        rate: number;
        repeatMode: RepeatMode;
        volume: number;
        muted: boolean;
      }>;
      if (typeof saved.reciterId === "string" && saved.reciterId) this.reciterId = saved.reciterId;
      if (typeof saved.rate === "number" && PLAYBACK_RATES.includes(saved.rate)) this.rate = saved.rate;
      if (typeof saved.volume === "number" && Number.isFinite(saved.volume)) this.volume = Math.max(0, Math.min(1, saved.volume));
      if (typeof saved.muted === "boolean") this.muted = saved.muted;
      if (saved.repeatMode === "off" || saved.repeatMode === "one" || saved.repeatMode === "all") this.repeatMode = saved.repeatMode;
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
          reciterId: this.reciterId,
          rate: this.rate,
          repeatMode: this.repeatMode,
          volume: this.volume,
          muted: this.muted,
        }),
      );
    } catch {
      /* storage may be unavailable */
    }
  }

  private async refreshCatalog(): Promise<void> {
    try {
      const [reciters, downloads] = await Promise.all([listReciters(), listAudioDownloads()]);
      const list = reciters as Reciter[];
      this.reciters = list;
      if (list.length > 0 && !list.some((r) => r.id === this.reciterId)) {
        this.reciterId = list.some((r) => r.id === DEFAULT_RECITER) ? DEFAULT_RECITER : list[0].id;
      }
      this.applyDownloads(downloads as AudioDownload[]);
    } catch {
      /* keep local defaults; actions surface errors when used */
    }
  }

  private applyDownloads(list: AudioDownload[]): void {
    const map: Record<string, AudioDownload> = {};
    for (const d of list) map[downloadKey(d.reciterId, d.surahId)] = d;
    this.downloads = map;
  }

  private ensureAudio(): HTMLAudioElement | null {
    if (typeof Audio === "undefined") return null;
    if (this.audio) return this.audio;
    const audio = new Audio();
    audio.preload = "metadata";
    audio.volume = this.volume;
    audio.muted = this.muted;
    audio.addEventListener("loadedmetadata", () => {
      this.duration = Number.isFinite(audio.duration) ? audio.duration : 0;
    });
    audio.addEventListener("durationchange", () => {
      if (Number.isFinite(audio.duration)) this.duration = audio.duration;
    });
    audio.addEventListener("timeupdate", () => {
      this.currentTime = audio.currentTime || 0;
    });
    audio.addEventListener("play", () => {
      this.playing = true;
      this.error = "";
    });
    audio.addEventListener("pause", () => {
      this.playing = false;
    });
    audio.addEventListener("playing", () => {
      this.loading = false;
      this.playing = true;
    });
    audio.addEventListener("waiting", () => {
      this.loading = true;
    });
    audio.addEventListener("canplay", () => {
      this.loading = false;
    });
    audio.addEventListener("ended", () => this.handleEnded());
    audio.addEventListener("error", () => {
      this.loading = false;
      this.playing = false;
      if (this.track) this.error = t("quran.audioError");
    });
    this.audio = audio;
    return audio;
  }

  private async tryPlay(audio: HTMLAudioElement): Promise<void> {
    this.error = "";
    this.loading = true;
    try {
      await audio.play();
    } catch (e) {
      this.loading = false;
      if (e instanceof Error && e.name === "AbortError") return;
      this.error = t("quran.audioError");
    }
  }

  /** Loads a surah and plays it; toggles when the same surah is already loaded. */
  async playSurah(surahId: number, opts: { at?: number; autoPlay?: boolean } = {}): Promise<void> {
    this.init();
    const id = Math.max(1, Math.min(114, Math.trunc(surahId)));
    const audio = this.ensureAudio();
    if (!audio) return;
    const same = Boolean(this.track && this.track.reciterId === this.reciterId && this.track.surahId === id);
    if (same && this.track) {
      if (opts.at !== undefined && Number.isFinite(opts.at)) this.seek(opts.at);
      if (opts.autoPlay !== false) await this.tryPlay(audio);
      return;
    }
    const seq = ++this.loadSeq;
    this.error = "";
    this.loading = true;
    try {
      const data = (await getSurahAudio(this.reciterId, id)) as SurahAudio;
      if (seq !== this.loadSeq) return;
      this.currentTime = opts.at ?? 0;
      this.duration = 0;
      this.track = {
        reciterId: data.reciterId,
        surahId: data.surahId,
        surahNameBn: data.surahNameBn,
        surahNameAr: data.surahNameAr,
        url: data.url,
        remoteUrl: data.remoteUrl,
        downloaded: data.downloaded,
      };
      audio.pause();
      audio.src = data.url;
      audio.playbackRate = this.rate;
      audio.load();
      this.attachStartPosition(audio, seq, opts.at ?? 0);
      if (opts.autoPlay !== false) await this.tryPlay(audio);
      else this.loading = false;
    } catch (e) {
      if (seq !== this.loadSeq) return;
      this.loading = false;
      this.error = errorText(e);
    }
  }

  private attachStartPosition(audio: HTMLAudioElement, seq: number, pos: number): void {
    if (pos <= 0) return;
    audio.addEventListener(
      "loadedmetadata",
      () => {
        if (seq !== this.loadSeq) return;
        try {
          audio.currentTime = pos;
          this.currentTime = pos;
        } catch {
          /* ignore seek before the media is seekable */
        }
      },
      { once: true },
    );
  }

  async toggle(): Promise<void> {
    this.init();
    const audio = this.ensureAudio();
    if (!audio || !this.track) return;
    if (audio.paused) await this.tryPlay(audio);
    else audio.pause();
  }

  close(): void {
    const audio = this.audio;
    if (audio) {
      audio.pause();
      audio.removeAttribute("src");
      audio.load();
    }
    this.loadSeq++;
    this.track = null;
    this.playing = false;
    this.loading = false;
    this.currentTime = 0;
    this.duration = 0;
    this.error = "";
  }

  async next(): Promise<void> {
    const cur = this.track;
    if (!cur) return;
    let n = cur.surahId + 1;
    if (n > 114) {
      if (this.repeatMode === "all") n = 1;
      else {
        this.pauseAndHoldEnd();
        return;
      }
    }
    await this.playSurah(n);
  }

  async prev(): Promise<void> {
    const cur = this.track;
    if (!cur) return;
    const audio = this.audio;
    if (audio && audio.currentTime > 4) {
      this.seek(0);
      return;
    }
    let n = cur.surahId - 1;
    if (n < 1) {
      if (this.repeatMode === "all") n = 114;
      else {
        this.seek(0);
        return;
      }
    }
    await this.playSurah(n);
  }

  private pauseAndHoldEnd(): void {
    this.audio?.pause();
    this.playing = false;
    this.currentTime = this.duration;
  }

  private handleEnded(): void {
    this.playing = false;
    const cur = this.track;
    if (!cur) return;
    void tracker.markSurah("listening", cur.surahId);
    if (this.repeatMode === "one") {
      void this.playSurah(cur.surahId, { at: 0 });
      return;
    }
    let n = cur.surahId + 1;
    if (n > 114) {
      if (this.repeatMode === "all") n = 1;
      else {
        this.currentTime = this.duration;
        return;
      }
    }
    void this.playSurah(n);
  }

  seek(seconds: number): void {
    const audio = this.audio;
    const max = this.duration > 0 ? this.duration : audio && Number.isFinite(audio.duration) ? audio.duration : 0;
    const value = Math.max(0, Math.min(Number.isFinite(seconds) ? seconds : 0, max));
    this.currentTime = value;
    if (audio) {
      try {
        audio.currentTime = value;
      } catch {
        /* ignore seek before metadata */
      }
    }
  }

  setRate(rate: number): void {
    if (!PLAYBACK_RATES.includes(rate)) return;
    this.rate = rate;
    if (this.audio) this.audio.playbackRate = rate;
    this.persist();
  }

  setVolume(value: number): void {
    const v = Math.max(0, Math.min(1, Number.isFinite(value) ? value : 1));
    this.volume = v;
    if (v > 0) this.muted = false;
    if (this.audio) {
      this.audio.volume = v;
      this.audio.muted = this.muted;
    }
    this.persist();
  }

  toggleMute(): void {
    this.muted = !this.muted;
    if (!this.muted && this.volume < 0.01) this.volume = 0.8;
    if (this.audio) {
      this.audio.volume = this.volume;
      this.audio.muted = this.muted;
    }
    this.persist();
  }

  cycleRate(): void {
    const idx = PLAYBACK_RATES.findIndex((r) => r === this.rate);
    this.setRate(PLAYBACK_RATES[(idx + 1) % PLAYBACK_RATES.length]);
  }

  cycleRepeat(): void {
    this.repeatMode = this.repeatMode === "off" ? "one" : this.repeatMode === "one" ? "all" : "off";
    this.persist();
  }

  async setReciter(id: string): Promise<void> {
    this.init();
    if (id === this.reciterId) return;
    if (this.reciters.length > 0 && !this.reciters.some((r) => r.id === id)) return;
    this.reciterId = id;
    this.persist();
    const cur = this.track;
    if (!cur) return;
    await this.playSurah(cur.surahId, { at: this.currentTime, autoPlay: this.playing });
  }

  private onProgress(p: AudioProgressPayload): void {
    if (!p) return;
    const key = downloadKey(p.reciterId, p.surahId);
    if (p.done) {
      const next = { ...this.downloading };
      delete next[key];
      this.downloading = next;
      return;
    }
    this.downloading = { ...this.downloading, [key]: Math.max(0, Math.min(100, Math.round(p.percent || 0))) };
  }

  async downloadSurah(surahId: number): Promise<void> {
    this.init();
    const key = downloadKey(this.reciterId, surahId);
    if (this.downloads[key] || this.downloading[key] !== undefined) return;
    this.downloading = { ...this.downloading, [key]: 0 };
    try {
      const result = (await downloadAudio(this.reciterId, surahId)) as SurahAudio;
      const list = (await listAudioDownloads()) as AudioDownload[];
      this.applyDownloads(list);
      const cur = this.track;
      if (cur && cur.reciterId === result.reciterId && cur.surahId === result.surahId && !cur.downloaded && result.downloaded) {
        if (result.url === cur.url) this.track = { ...cur, downloaded: true };
        else this.swapToSource(result.url, { downloaded: true });
      }
    } finally {
      const next = { ...this.downloading };
      delete next[key];
      this.downloading = next;
    }
  }

  private swapToSource(url: string, patch: Partial<PlayerTrack>): void {
    const audio = this.audio;
    const cur = this.track;
    if (!cur) return;
    const pos = this.currentTime;
    const wasPlaying = this.playing;
    this.track = { ...cur, ...patch, url };
    if (!audio) return;
    const seq = ++this.loadSeq;
    audio.src = url;
    audio.playbackRate = this.rate;
    audio.load();
    this.attachStartPosition(audio, seq, pos);
    if (wasPlaying) void this.tryPlay(audio);
  }

  async removeDownload(surahId: number): Promise<void> {
    this.init();
    const key = downloadKey(this.reciterId, surahId);
    if (!this.downloads[key]) return;
    const cur = this.track;
    if (cur && cur.reciterId === this.reciterId && cur.surahId === surahId && cur.downloaded && cur.remoteUrl) {
      // Release the local file handle before deleting it, then continue streaming.
      this.swapToSource(cur.remoteUrl, { downloaded: false });
    }
    await deleteAudioDownload(this.reciterId, surahId);
    const next = { ...this.downloads };
    delete next[key];
    this.downloads = next;
  }
}

export const player = new QuranPlayerState();
