import { Sparkles } from "lucide-svelte";
import type { RouteDef } from "../../lib/routing/types";
import AIChatScreen from "./screens/AIChatScreen.svelte";
import AISettingsScreen from "./screens/AISettingsScreen.svelte";

export const routes: RouteDef[] = [
  {
    name: "ai.chat",
    titleKey: "nav.titleAI",
    component: AIChatScreen,
    icon: Sparkles,
    nav: { group: "tools", order: 1, sidebar: true, bottom: 4, labelKey: "nav.ai" },
  },
  { name: "ai.settings", titleKey: "nav.aiSettings", component: AISettingsScreen },
];
