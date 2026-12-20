// Prayer & Qibla view types.
export interface NextPrayer {
  prayer: string;
  nameBn: string;
  date: string;
  time: string;
  remainingSeconds: number;
  tomorrow: boolean;
  timezone: string;
}

export interface DayTimes {
  date: string;
  imsak: string;
  fajr: string;
  sunrise: string;
  dhuhr: string;
  asr: string;
  sunset: string;
  maghrib: string;
  isha: string;
  midnight: string;
  firstThird: string;
  lastThird: string;
}

export interface ReminderSetting {
  enabled: boolean;
  offsetMin: number;
}

export interface PrayerSettings {
  locationId: string;
  manual: boolean;
  nameBn: string;
  nameEn: string;
  lat: number;
  lon: number;
  timezone: string;
  method: string;
  methodNameBn: string;
  fajrAngle: number;
  ishaAngle: number;
  ishaMinutes: number;
  imsakOffset: number;
  maghribDelay: number;
  madhab: string;
  highLat: string;
  adjustments: Record<string, number>;
  reminders: Record<string, ReminderSetting>;
  updatedAt: string;
}

export interface Method {
  id: string;
  nameBn: string;
  fajrAngle: number;
  ishaAngle: number;
  ishaMinutes: number;
  madhab: string;
}

export interface City {
  id: string;
  nameBn: string;
  nameEn: string;
  countryBn: string;
  lat: number;
  lon: number;
  timezone: string;
}

export interface Qibla {
  bearing: number;
  distanceKm: number;
  locationName: string;
  lat: number;
  lon: number;
}
