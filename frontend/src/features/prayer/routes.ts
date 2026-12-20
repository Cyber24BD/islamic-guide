import { Clock } from "lucide-svelte";
import type { RouteDef } from "../../lib/routing/types";
import PrayerHomeScreen from "./screens/PrayerHomeScreen.svelte";
import PrayerMonthScreen from "./screens/PrayerMonthScreen.svelte";
import PrayerQiblaScreen from "./screens/PrayerQiblaScreen.svelte";
import PrayerSettingsScreen from "./screens/PrayerSettingsScreen.svelte";

export const routes: RouteDef[] = [
  {
    name: "prayer.home",
    titleKey: "nav.titlePrayer",
    component: PrayerHomeScreen,
    icon: Clock,
    nav: { group: "worship", order: 1, sidebar: true, bottom: 3, labelKey: "nav.prayer" },
  },
  { name: "prayer.month", titleKey: "prayer.month", component: PrayerMonthScreen },
  { name: "prayer.qibla", titleKey: "prayer.qibla", component: PrayerQiblaScreen },
  { name: "prayer.settings", titleKey: "prayer.settings", component: PrayerSettingsScreen },
];
