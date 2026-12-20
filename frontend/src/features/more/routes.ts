import { LayoutGrid } from "lucide-svelte";
import type { RouteDef } from "../../lib/routing/types";
import MoreScreen from "./screens/MoreScreen.svelte";

export const routes: RouteDef[] = [
  {
    name: "more",
    titleKey: "nav.titleMore",
    component: MoreScreen,
    icon: LayoutGrid,
    nav: { bottom: 5, labelKey: "nav.more" },
  },
];
