import { Archive } from "lucide-svelte";
import type { RouteDef } from "../../lib/routing/types";
import BackupScreen from "./screens/BackupScreen.svelte";

export const routes: RouteDef[] = [
  {
    name: "backup.home",
    titleKey: "nav.titleBackup",
    component: BackupScreen,
    icon: Archive,
    nav: { group: "tools", order: 4, sidebar: true, labelKey: "nav.backup" },
  },
];
