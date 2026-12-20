import { Package } from "lucide-svelte";
import type { RouteDef } from "../../lib/routing/types";
import ContentStorageScreen from "./screens/ContentStorageScreen.svelte";

export const routes: RouteDef[] = [
  {
    name: "content.storage",
    titleKey: "nav.titleContent",
    component: ContentStorageScreen,
    icon: Package,
    nav: { group: "tools", order: 3, sidebar: true, labelKey: "nav.content" },
  },
];
