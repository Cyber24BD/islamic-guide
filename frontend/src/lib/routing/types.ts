import type { Component } from "svelte";

/** Icon components come from lucide (legacy class components) and custom Svelte 5 glyphs. */
// eslint-disable-next-line @typescript-eslint/no-explicit-any
export type IconLike = any;

export type RouteParams = Record<string, string | number | boolean | undefined>;

export interface NavMeta {
  /** Sidebar group key. */
  group?: "study" | "worship" | "tools" | "system";
  /** Order inside the group. */
  order?: number;
  /** Show in the desktop sidebar. */
  sidebar?: boolean;
  /** Bottom navigation slot (1..5), mobile only. */
  bottom?: number;
  /** Override label key for navigation. */
  labelKey?: string;
}

/** RouteDef is one screen registered by a feature. */
export interface RouteDef {
  name: string;
  titleKey: string;
  component: Component<any>;
  // eslint-disable-next-line @typescript-eslint/no-explicit-any
  icon?: IconLike;
  nav?: NavMeta;
}
