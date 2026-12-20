export { routes } from "./routes";
export { reader } from "./state/reader.svelte";
export { player, PLAYBACK_RATES, downloadKey } from "./state/player.svelte";
export { tracker } from "./state/tracker.svelte";
export { default as QuranMiniPlayer } from "./components/QuranMiniPlayer.svelte";
export { default as QuranTrackerCard } from "./components/QuranTrackerCard.svelte";
export type {
  Ayah,
  Bookmark,
  LastRead,
  SearchHit,
  SearchResult,
  Surah,
  SurahDetail,
  SurahHighlight,
  SurahInfo,
  Reciter,
  SurahAudio,
  AudioDownload,
  TrackerMode,
  TrackerSettings,
  TrackerCycle,
  TrackerCurrent,
  PeriodStats,
  MonthStats,
  LifetimeStats,
  KhatmCompletion,
  TrackerOverview,
  MarkSurahResult,
} from "./types";
