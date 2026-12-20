import { call } from "./client";

export interface EventInput {
  title: string;
  description?: string;
  startDate: string;
  startTime?: string;
  endDate?: string;
  allDay?: boolean;
  basis?: string;
  hijriYear?: number;
  hijriMonth?: number;
  hijriDay?: number;
  reminderMinutes?: number;
  color?: string;
  tag?: string;
}

export function hijriToday(): Promise<any> {
  return call("CalendarService.HijriToday");
}
export function calendarMonthView(hijriYear: number, hijriMonth: number): Promise<any> {
  return call("CalendarService.MonthView", [hijriYear, hijriMonth]);
}
export function gregorianMonthView(year: number, month: number): Promise<any> {
  return call("CalendarService.GregorianMonthView", [year, month]);
}
export function convertDate(date: string, from: string): Promise<any> {
  return call("CalendarService.ConvertDate", [date, from]);
}
export function listObservances(hijriYear: number): Promise<any[]> {
  return call<any[]>("CalendarService.ListObservances", [hijriYear]).then((r) => r ?? []);
}
export function listCalendarEvents(from: string, to: string): Promise<any[]> {
  return call<any[]>("CalendarService.ListEvents", [from, to]).then((r) => r ?? []);
}
export function calendarEventsOn(date: string): Promise<any[]> {
  return call<any[]>("CalendarService.EventsOn", [date]).then((r) => r ?? []);
}
export function upcomingCalendarEvents(limit = 5): Promise<any[]> {
  return call<any[]>("CalendarService.Upcoming", [limit]).then((r) => r ?? []);
}
export function createCalendarEvent(input: EventInput): Promise<any> {
  return call("CalendarService.CreateEvent", [input]);
}
export function updateCalendarEvent(id: number, input: EventInput): Promise<any> {
  return call("CalendarService.UpdateEvent", [id, input]);
}
export function deleteCalendarEvent(id: number): Promise<void> {
  return call<void>("CalendarService.DeleteEvent", [id]);
}
export function setHijriAdjustment(days: number): Promise<void> {
  return call<void>("CalendarService.SetHijriAdjustment", [days]);
}
export function hijriAdjustment(): Promise<number> {
  return call<number>("CalendarService.HijriAdjustment");
}
