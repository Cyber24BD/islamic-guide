import { House } from "lucide-svelte";
import type { RouteDef } from "../../lib/routing/types";
import HomeScreen from "./screens/HomeScreen.svelte";

export const routes: RouteDef[] = [
  {
    name: "home",
    titleKey: "nav.titleHome",
    component: HomeScreen,
    icon: House,
    nav: { group: "study", order: 1, sidebar: true, bottom: 1, labelKey: "nav.home" },
  },
];
