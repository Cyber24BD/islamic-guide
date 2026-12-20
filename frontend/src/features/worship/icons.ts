// Habit icon registry shared by the habits list and detail screens.
import type { IconLike } from "../../lib/routing/types";
import { BookOpenText, Droplet, Footprints, Heart, Moon, Sparkles, Star, Sun } from "lucide-svelte";

export const HABIT_ICONS: Record<string, IconLike> = {
  star: Star,
  book: BookOpenText,
  sun: Sun,
  droplet: Droplet,
  footprints: Footprints,
  heart: Heart,
  moon: Moon,
  sparkles: Sparkles,
};

export const HABIT_ICON_KEYS = Object.keys(HABIT_ICONS);

export function habitIcon(key: string): IconLike {
  return HABIT_ICONS[key] ?? Star;
}
