import { SunMedium } from "lucide-svelte";
import type { RouteDef } from "../../lib/routing/types";
import DailyTodayScreen from "./screens/DailyTodayScreen.svelte";
import DailyArchiveScreen from "./screens/DailyArchiveScreen.svelte";

export const routes: RouteDef[] = [
  {
    name: "daily.today",
    titleKey: "nav.titleDaily",
    component: DailyTodayScreen,
    icon: SunMedium,
    nav: { group: "study", order: 4, sidebar: true, labelKey: "nav.daily" },
  },
  { name: "daily.archive", titleKey: "daily.archive", component: DailyArchiveScreen },
];
