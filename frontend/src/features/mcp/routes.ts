import { Server } from "lucide-svelte";
import type { RouteDef } from "../../lib/routing/types";
import McpSettingsScreen from "./screens/McpSettingsScreen.svelte";

export const routes: RouteDef[] = [
  {
    name: "mcp.settings",
    titleKey: "nav.titleMCPServer",
    component: McpSettingsScreen,
    icon: Server,
    nav: { group: "tools", order: 2, sidebar: true, labelKey: "nav.mcp" },
  },
];
