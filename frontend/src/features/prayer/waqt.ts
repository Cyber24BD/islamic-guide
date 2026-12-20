import { Moon, Sunrise, Sunset } from "lucide-svelte";

export type MainKey = "fajr" | "dhuhr" | "asr" | "maghrib" | "isha";
export type OtherKey = "imsak" | "sunrise" | "sunset" | "midnight";
export type PrayerStatus = "next" | "done" | "upcoming";

export const MAIN: { key: MainKey; labelKey: string; rakatKey: string }[] = [
  { key: "fajr", labelKey: "prayer.fajr", rakatKey: "prayer.rakatFajr" },
  { key: "dhuhr", labelKey: "prayer.dhuhr", rakatKey: "prayer.rakatDhuhr" },
  { key: "asr", labelKey: "prayer.asr", rakatKey: "prayer.rakatAsr" },
  { key: "maghrib", labelKey: "prayer.maghrib", rakatKey: "prayer.rakatMaghrib" },
  { key: "isha", labelKey: "prayer.isha", rakatKey: "prayer.rakatIsha" },
];

export const OTHER: { key: OtherKey; labelKey: string; icon: typeof Moon }[] = [
  { key: "imsak", labelKey: "prayer.imsak", icon: Moon },
  { key: "sunrise", labelKey: "prayer.sunrise", icon: Sunrise },
  { key: "sunset", labelKey: "prayer.sunset", icon: Sunset },
  { key: "midnight", labelKey: "prayer.midnight", icon: Moon },
];
