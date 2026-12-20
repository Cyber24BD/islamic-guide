import { BookOpenText } from "lucide-svelte";
import type { RouteDef } from "../../lib/routing/types";
import QuranHomeScreen from "./screens/QuranHomeScreen.svelte";
import SurahScreen from "./screens/SurahScreen.svelte";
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
  { name: "quran.search", titleKey: "quran.search", component: QuranSearchScreen },
  { name: "quran.bookmarks", titleKey: "quran.bookmarks", component: QuranBookmarksScreen },
];
