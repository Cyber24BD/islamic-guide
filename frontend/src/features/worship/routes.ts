import { ListChecks } from "lucide-svelte";
import type { RouteDef } from "../../lib/routing/types";
import WorshipTodayScreen from "./screens/WorshipTodayScreen.svelte";
import QazaScreen from "./screens/QazaScreen.svelte";
import HabitsScreen from "./screens/HabitsScreen.svelte";
import HabitDetailScreen from "./screens/HabitDetailScreen.svelte";

export const routes: RouteDef[] = [
  {
    name: "worship.today",
    titleKey: "nav.titleWorship",
    component: WorshipTodayScreen,
    icon: ListChecks,
    nav: { group: "worship", order: 4, sidebar: true, labelKey: "nav.worship" },
  },
  { name: "worship.qaza", titleKey: "worship.qaza", component: QazaScreen },
  { name: "worship.habits", titleKey: "worship.habits", component: HabitsScreen },
  { name: "worship.habit", titleKey: "worship.habit", component: HabitDetailScreen },
];
