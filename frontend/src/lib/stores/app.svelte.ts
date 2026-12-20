import { getPlatformInfo, getSettings, getStatus, setSetting as apiSetSetting, type Status } from "../api/app";
import type { RouteParams } from "../routing/types";
import { theme } from "./theme.svelte";

export interface ActiveRoute {
  name: string;
  params: RouteParams;
}

const ALIASES: Record<string, string> = {
  "quran.reader": "quran.surah",
  "hadith.book": "hadith.books",
  "duas": "duas.detail",
  "journal": "journal.editor",
};

function mapAlias(name: string, params: RouteParams): ActiveRoute {
  if (name === "quran.reader") return { name: "quran.surah", params: { surah: params.surah, ayah: params.ayah } };
  if (name === "hadith.reader") {
    return { name: "hadith.reader", params: { collectionId: params.collectionId, number: params.number } };
  }
  if (name === "duas") return { name: "duas.detail", params: { duaId: params.duaId, categoryId: params.categoryId } };
  if (name === "journal") return { name: "journal.editor", params: { id: params.entryId } };
  const mapped = ALIASES[name] ?? name;
  return { name: mapped, params };
}

export interface PlatformCaps {
  os: string;
  serverSupported: boolean;
  openFolder: boolean;
}

class AppStore {
  status = $state<Status | null>(null);
  platform = $state<PlatformCaps>({ os: "web", serverSupported: true, openFolder: true });
  settings = $state<Record<string, string>>({});
  route = $state<ActiveRoute>({ name: "home", params: {} });
  stack = $state<ActiveRoute[]>([]);
  ready = $state(false);
  bootError = $state("");
  drawerOpen = $state(false);
  /** Incremented on route change so the main scroller resets to top. */
  navTick = $state(0);

  boot(): Promise<void> {
    theme.init();
    if (this.ready) return Promise.resolve();
    return this.load().then(() => undefined);
  }

  async load(): Promise<void> {
    try {
      const [status, settings, platform] = await Promise.all([getStatus(), getSettings(), getPlatformInfo()]);
      this.status = status;
      this.settings = settings;
      this.platform = platform;
      theme.init();
      theme.set(settings.theme || "system");
      this.bootError = "";
    } catch (e) {
      this.bootError = String(e);
    } finally {
      this.ready = true;
    }
  }

  async refresh(): Promise<void> {
    try {
      const [status, settings] = await Promise.all([getStatus(), getSettings()]);
      this.status = status;
      this.settings = settings;
    } catch {
      /* keep previous snapshot */
    }
  }

  setting(key: string, fallback = ""): string {
    return this.settings[key] ?? fallback;
  }

  async saveSetting(key: string, value: string): Promise<void> {
    this.settings = { ...this.settings, [key]: value };
    if (key === "theme") theme.set(value);
    await apiSetSetting(key, value);
  }

  navigate(name: string, params: RouteParams = {}, opts: { replace?: boolean } = {}): void {
    const target = mapAlias(name, params);
    const same = target.name === this.route.name && JSON.stringify(target.params) === JSON.stringify(this.route.params);
    if (same) {
      this.drawerOpen = false;
      return;
    }
    if (!opts.replace) {
      const top = this.stack[this.stack.length - 1];
      const dup = top && top.name === this.route.name && JSON.stringify(top.params) === JSON.stringify(this.route.params);
      if (!dup) this.stack = [...this.stack, { name: this.route.name, params: { ...this.route.params } }].slice(-40);
    }
    this.route = target;
    this.drawerOpen = false;
    this.navTick++;
  }

  replace(name: string, params: RouteParams = {}): void {
    this.route = mapAlias(name, params);
    this.navTick++;
  }

  goBack(): void {
    if (this.stack.length === 0) {
      if (this.route.name !== "home") {
        this.route = { name: "home", params: {} };
        this.navTick++;
      }
      return;
    }
    const stack = [...this.stack];
    const prev = stack.pop()!;
    this.stack = stack;
    this.route = prev;
    this.navTick++;
  }

  openDrawer(open = true): void {
    this.drawerOpen = open;
  }
}

export const app = new AppStore();
