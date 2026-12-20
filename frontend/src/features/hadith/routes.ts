import { ScrollText } from "lucide-svelte";
import type { RouteDef } from "../../lib/routing/types";
import HadithHomeScreen from "./screens/HadithHomeScreen.svelte";
import HadithBooksScreen from "./screens/HadithBooksScreen.svelte";
import HadithReaderScreen from "./screens/HadithReaderScreen.svelte";
import HadithSearchScreen from "./screens/HadithSearchScreen.svelte";
import HadithBookmarksScreen from "./screens/HadithBookmarksScreen.svelte";

export const routes: RouteDef[] = [
  {
    name: "hadith.home",
    titleKey: "nav.titleHadith",
    component: HadithHomeScreen,
    icon: ScrollText,
    nav: { group: "study", order: 3, sidebar: true, labelKey: "nav.hadith" },
  },
  { name: "hadith.books", titleKey: "hadith.books", component: HadithBooksScreen },
  { name: "hadith.reader", titleKey: "hadith.reader", component: HadithReaderScreen },
  { name: "hadith.search", titleKey: "hadith.search", component: HadithSearchScreen },
  { name: "hadith.bookmarks", titleKey: "hadith.bookmarks", component: HadithBookmarksScreen },
];
