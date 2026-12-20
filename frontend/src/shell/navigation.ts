// Derives sidebar / bottom navigation from the feature registry.
import { routes } from "../features/registry";
import type { IconLike, RouteDef } from "../lib/routing/types";

export interface NavItem {
  route: RouteDef;
  name: string;
  labelKey: string;
  order: number;
  bottom: number;
}

export interface NavGroup {
  id: string;
  labelKey: string;
  items: NavItem[];
}

const GROUP_ORDER: [string, string][] = [
  ["study", "nav.groupStudy"],
  ["worship", "nav.groupWorship"],
  ["tools", "nav.groupTools"],
  ["system", "nav.groupSettings"],
];

function toItem(r: RouteDef): NavItem {
  return {
    route: r,
    name: r.name,
    labelKey: r.nav?.labelKey ?? `nav.${r.name.split(".")[0]}`,
    order: r.nav?.order ?? 100,
    bottom: r.nav?.bottom ?? 0,
  };
}

/** Sidebar groups sorted by group order then item order. */
export function sidebarGroups(): NavGroup[] {
  const out: NavGroup[] = [];
  for (const [id, labelKey] of GROUP_ORDER) {
    const items = routes
      .filter((r) => r.nav?.sidebar && r.nav.group === id)
      .map(toItem)
      .sort((a, b) => a.order - b.order);
    if (items.length > 0) out.push({ id, labelKey, items });
  }
  return out;
}

/** Bottom navigation items (mobile), sorted by slot. */
export function bottomItems(): NavItem[] {
  return routes
    .filter((r) => r.nav?.bottom && r.nav.bottom > 0)
    .map(toItem)
    .sort((a, b) => a.bottom - b.bottom);
}

/** Whether a nav item is active for the current route name (matches feature prefix). */
export function isActive(item: NavItem, currentName: string): boolean {
  if (item.name === currentName) return true;
  return currentName.split(".")[0] === item.name.split(".")[0];
}

export function routeIcon(route: RouteDef): IconLike | undefined {
  return route.icon;
}
