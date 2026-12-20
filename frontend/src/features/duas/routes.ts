import { HandHeart } from "lucide-svelte";
import type { RouteDef } from "../../lib/routing/types";
import DuasHomeScreen from "./screens/DuasHomeScreen.svelte";
import DuasCategoryScreen from "./screens/DuasCategoryScreen.svelte";
import DuaDetailScreen from "./screens/DuaDetailScreen.svelte";
import AdhkarScreen from "./screens/AdhkarScreen.svelte";
import DuasSearchScreen from "./screens/DuasSearchScreen.svelte";
import DuasBookmarksScreen from "./screens/DuasBookmarksScreen.svelte";
import DuaCustomEditorScreen from "./screens/DuaCustomEditorScreen.svelte";

export const routes: RouteDef[] = [
  {
    name: "duas.home",
    titleKey: "nav.titleDuas",
    component: DuasHomeScreen,
    icon: HandHeart,
    nav: { group: "worship", order: 2, sidebar: true, labelKey: "nav.duas" },
  },
  { name: "duas.category", titleKey: "duas.categories", component: DuasCategoryScreen },
  { name: "duas.detail", titleKey: "nav.titleDuas", component: DuaDetailScreen },
  { name: "duas.adhkar", titleKey: "duas.adhkar", component: AdhkarScreen },
  { name: "duas.search", titleKey: "duas.search", component: DuasSearchScreen },
  { name: "duas.bookmarks", titleKey: "duas.bookmarks", component: DuasBookmarksScreen },
  { name: "duas.custom", titleKey: "duas.customTitle", component: DuaCustomEditorScreen },
];
