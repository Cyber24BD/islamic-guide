import type { RouteDef } from "../../lib/routing/types";
import GlyphTasbih from "../../lib/ui/icons/GlyphTasbih.svelte";
import TasbihScreen from "./screens/TasbihScreen.svelte";
import TasbihHistoryScreen from "./screens/TasbihHistoryScreen.svelte";

export const routes: RouteDef[] = [
  {
    name: "tasbih.home",
    titleKey: "nav.titleTasbih",
    component: TasbihScreen,
    icon: GlyphTasbih,
    nav: { group: "worship", order: 3, sidebar: true, labelKey: "nav.tasbih" },
  },
  { name: "tasbih.history", titleKey: "tasbih.history", component: TasbihHistoryScreen },
];
