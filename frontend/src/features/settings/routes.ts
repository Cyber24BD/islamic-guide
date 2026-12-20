import { Settings } from "lucide-svelte";
import type { RouteDef } from "../../lib/routing/types";
import SettingsAboutScreen from "./screens/SettingsAboutScreen.svelte";
import SettingsAppearanceScreen from "./screens/SettingsAppearanceScreen.svelte";
import SettingsHomeScreen from "./screens/SettingsHomeScreen.svelte";
import SettingsProfileScreen from "./screens/SettingsProfileScreen.svelte";

export const routes: RouteDef[] = [
  {
    name: "settings.home",
    titleKey: "nav.titleSettings",
    component: SettingsHomeScreen,
    icon: Settings,
    nav: { group: "system", order: 1, sidebar: true, labelKey: "nav.settings" },
  },
  { name: "settings.appearance", titleKey: "nav.titleAppearance", component: SettingsAppearanceScreen },
  { name: "settings.profile", titleKey: "nav.titleProfile", component: SettingsProfileScreen },
  { name: "settings.about", titleKey: "nav.titleAbout", component: SettingsAboutScreen },
];
