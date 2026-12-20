import { CalendarDays } from "lucide-svelte";
import type { RouteDef } from "../../lib/routing/types";
import CalendarMonthScreen from "./screens/CalendarMonthScreen.svelte";
import CalendarDayScreen from "./screens/CalendarDayScreen.svelte";

export const routes: RouteDef[] = [
  {
    name: "calendar.month",
    titleKey: "nav.titleCalendar",
    component: CalendarMonthScreen,
    icon: CalendarDays,
    nav: { group: "worship", order: 6, sidebar: true, labelKey: "nav.calendar" },
  },
  { name: "calendar.day", titleKey: "calendar.day", component: CalendarDayScreen },
];
