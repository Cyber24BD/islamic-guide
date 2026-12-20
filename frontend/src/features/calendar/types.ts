// Calendar view types.
export interface Observance {
  id: number;
  key: string;
  titleBn: string;
  descriptionBn: string;
  hijriMonth: number;
  hijriDay: number;
  kind: string;
  hijriYear?: number;
  gregorianDate?: string;
  weekdayBn?: string;
}

export interface CalEvent {
  id: number;
  title: string;
  description: string;
  startDate: string;
  startTime: string;
  endDate: string;
  allDay: boolean;
  basis: string;
  hijriYear: number;
  hijriMonth: number;
  hijriDay: number;
  reminderMinutes: number;
  color: string;
  tag: string;
  createdAt: string;
  updatedAt: string;
}

export interface HijriDate {
  year: number;
  month: number;
  day: number;
  monthBn: string;
  weekdayBn: string;
  formatted: string;
  gregorian: string;
  banglaDate: string;
}

export interface BanglaDate {
  year: number;
  month: number;
  day: number;
  monthBn: string;
  weekdayBn: string;
  formatted: string;
}

export interface ConvertResult {
  gregorian: string;
  hijri: HijriDate;
  bangla: BanglaDate;
  weekdayBn: string;
  observances: Observance[];
}

export interface HijriMonthDay {
  hijriDay: number;
  gregorian: string;
  weekday: number;
  weekdayBn: string;
  banglaDay: number;
  banglaMonthBn: string;
  banglaDate: string;
  isToday: boolean;
  isFriday: boolean;
  observances: Observance[];
  eventCount: number;
}

export interface HijriMonthView {
  hijriYear: number;
  hijriMonth: number;
  monthBn: string;
  days: HijriMonthDay[];
  prevYear: number;
  prevMonth: number;
  nextYear: number;
  nextMonth: number;
}

export interface GregorianMonthDay {
  date: string;
  day: number;
  weekday: number;
  weekdayBn: string;
  hijriDay: number;
  hijriMonth: number;
  hijriMonthBn: string;
  hijriYear: number;
  hijriLabel: string;
  banglaDate: string;
  isToday: boolean;
  isFriday: boolean;
  observances: Observance[];
  eventCount: number;
}

export interface GregorianMonthView {
  year: number;
  month: number;
  monthBn: string;
  days: GregorianMonthDay[];
}
