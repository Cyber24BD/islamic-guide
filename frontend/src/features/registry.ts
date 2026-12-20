// Feature registry: the single place where the shell collects feature routes.
// Features never import each other; the shell only imports this registry.
import type { RouteDef } from "../lib/routing/types";
import { routes as homeRoutes } from "./home";
import { routes as quranRoutes } from "./quran";
import { routes as hadithRoutes } from "./hadith";
import { routes as dailyRoutes } from "./daily";
import { routes as prayerRoutes } from "./prayer";
import { routes as duasRoutes } from "./duas";
import { routes as tasbihRoutes } from "./tasbih";
import { routes as worshipRoutes } from "./worship";
import { routes as journalRoutes } from "./journal";
import { routes as calendarRoutes } from "./calendar";
import { routes as aiRoutes, aiDrawer } from "./ai";
import { routes as mcpRoutes } from "./mcp";
import { routes as contentRoutes } from "./content";
import { routes as backupRoutes } from "./backup";
import { routes as settingsRoutes } from "./settings";
import { routes as searchRoutes } from "./search";
import { routes as moreRoutes } from "./more";

export const routes: RouteDef[] = [
  ...homeRoutes,
  ...quranRoutes,
  ...hadithRoutes,
  ...dailyRoutes,
  ...prayerRoutes,
  ...duasRoutes,
  ...tasbihRoutes,
  ...worshipRoutes,
  ...journalRoutes,
  ...calendarRoutes,
  ...aiRoutes,
  ...mcpRoutes,
  ...contentRoutes,
  ...backupRoutes,
  ...settingsRoutes,
  ...searchRoutes,
  ...moreRoutes,
];

export { aiDrawer };
export { player as quranPlayer, QuranMiniPlayer } from "./quran";
