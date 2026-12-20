import { BookOpenText } from "lucide-svelte";
import type { RouteDef } from "../../lib/routing/types";
import QuranHomeScreen from "./screens/QuranHomeScreen.svelte";
import SurahScreen from "./screens/SurahScreen.svelte";
import QuranListenScreen from "./screens/QuranListenScreen.svelte";
import SurahInfoScreen from "./screens/SurahInfoScreen.svelte";
import QuranTrackerScreen from "./screens/QuranTrackerScreen.svelte";
import QuranSearchScreen from "./screens/QuranSearchScreen.svelte";
import QuranBookmarksScreen from "./screens/QuranBookmarksScreen.svelte";

export const routes: RouteDef[] = [
  {
    name: "quran.home",
    titleKey: "nav.titleQuran",
    component: QuranHomeScreen,
    icon: BookOpenText,
    nav: { group: "study", order: 2, sidebar: true, bottom: 2, labelKey: "nav.quran" },
  },
  { name: "quran.surah", titleKey: "nav.titleQuran", component: SurahScreen },
  { name: "quran.surahInfo", titleKey: "quran.surahInfoTitle", component: SurahInfoScreen },
  { name: "quran.listen", titleKey: "quran.listenTitle", component: QuranListenScreen },
  { name: "quran.tracker", titleKey: "quran.trackerTitle", component: QuranTrackerScreen },
  { name: "quran.search", titleKey: "quran.search", component: QuranSearchScreen },
  { name: "quran.bookmarks", titleKey: "quran.bookmarks", component: QuranBookmarksScreen },
];
