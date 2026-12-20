<script lang="ts">
  import { onMount } from "svelte";
  import { CalendarDays, ChevronLeft, ChevronRight, Clock, Plus, Star, TriangleAlert } from "lucide-svelte";
  import {
    calendarMonthView, gregorianMonthView, hijriAdjustment, hijriToday, setHijriAdjustment, upcomingCalendarEvents,
  } from "../../../lib/api/calendar";
  import { errorText } from "../../../lib/api/errors";
  import { t } from "../../../lib/i18n";
  import { toBn, formatTimeShort, formatDateBn } from "../../../lib/i18n/format";
  import { app } from "../../../lib/stores/app.svelte";
  import { notify } from "../../../lib/stores/notifications.svelte";
  import Button from "../../../lib/ui/forms/Button.svelte";
  import Stepper from "../../../lib/ui/forms/Stepper.svelte";
  import PageHeader from "../../../lib/ui/layout/PageHeader.svelte";
  import Skeleton from "../../../lib/ui/layout/Skeleton.svelte";
  import EventFormModal from "../components/EventFormModal.svelte";
  import type { CalEvent, GregorianMonthView, HijriMonthView, Observance } from "../types";

  let mode = $state<"hijri" | "gregorian">("hijri");
  let hYear = $state(1447);
  let hMonth = $state(1);
  let gYear = $state(new Date().getFullYear());
  let gMonth = $state(new Date().getMonth() + 1);
  let hView = $state<HijriMonthView | null>(null);
  let gView = $state<GregorianMonthView | null>(null);
  let upcoming = $state<CalEvent[]>([]);
  let adjustment = $state(0);
  let loading = $state(true);
  let error = $state("");
  let showEvent = $state(false);
  let defaultDate = $state("");

  async function loadUpcoming(): Promise<void> {
    try {
      upcoming = (await upcomingCalendarEvents(5)) as CalEvent[];
    } catch {
      upcoming = [];
    }
  }

  async function load(): Promise<void> {
    loading = true;
    error = "";
    try {
      if (mode === "hijri") hView = (await calendarMonthView(hYear, hMonth)) as HijriMonthView;
      else gView = (await gregorianMonthView(gYear, gMonth)) as GregorianMonthView;
      await loadUpcoming();
    } catch (e) {
      error = errorText(e);
    } finally {
      loading = false;
    }
  }

  onMount(() => {
    void (async () => {
      try {
        const [today, adj] = await Promise.all([hijriToday(), hijriAdjustment()]);
        const h = today as { year: number; month: number };
        hYear = h.year;
        hMonth = h.month;
        adjustment = Number(adj) || 0;
      } catch {
        /* fall back to defaults */
      }
      await load();
    })();
  });

  function shift(dir: -1 | 1): void {
    if (mode === "hijri" && hView) {
      if (dir < 0) {
        hYear = hView.prevYear;
        hMonth = hView.prevMonth;
      } else {
        hYear = hView.nextYear;
        hMonth = hView.nextMonth;
      }
    } else {
      gMonth += dir;
      if (gMonth < 1) {
        gMonth = 12;
        gYear -= 1;
      } else if (gMonth > 12) {
        gMonth = 1;
        gYear += 1;
      }
    }
    void load();
  }

  async function switchMode(next: "hijri" | "gregorian"): Promise<void> {
    if (mode === next) return;
    mode = next;
    await load();
  }

  async function saveAdjustment(): Promise<void> {
    try {
      await setHijriAdjustment(adjustment);
      notify.toast(t("calendar.savedAdjustment"), "success");
      await load();
    } catch (e) {
      notify.toast(errorText(e), "danger");
    }
  }

  function openEvent(dayDate = ""): void {
    defaultDate = dayDate;
    showEvent = true;
  }

  const weekdays = $derived(t("calendar.dayNames").split(","));
  const heading = $derived(
    mode === "hijri"
      ? hView
        ? t("calendar.monthLabel", { month: hView.monthBn, year: toBn(hView.hijriYear) })
        : ""
      : gView
        ? `${gView.monthBn} ${toBn(gView.year)}`
        : "",
  );
  const lead = $derived.by(() => {
    if (mode === "hijri") return hView?.days[0]?.weekday ?? 0;
    return gView?.days[0]?.weekday ?? 0;
  });
  const monthObservances = $derived.by<Observance[]>(() => {
    if (mode !== "hijri" || !hView) return [];
    const out: Observance[] = [];
    const seen = new Set<number>();
    for (const d of hView.days) {
      for (const o of d.observances ?? []) {
        if (!seen.has(o.id)) {
          seen.add(o.id);
          out.push(o);
        }
      }
    }
    return out;
  });
</script>

<div class="page">
  <PageHeader title={t("nav.calendar")} subtitle={t("calendar.month")}>
    {#snippet actions()}
      <Button size="sm" onclick={() => openEvent()}><Plus size={15} strokeWidth={2} />{t("calendar.addEvent")}</Button>
    {/snippet}
  </PageHeader>

  <div class="stack-lg">
    <section class="card cal-toolbar">
      <div class="segmented cal-seg">
        <button type="button" class="seg-btn {mode === 'hijri' ? 'on' : ''}" onclick={() => void switchMode("hijri")}>{t("calendar.viewHijri")}</button>
        <button type="button" class="seg-btn {mode === 'gregorian' ? 'on' : ''}" onclick={() => void switchMode("gregorian")}>{t("calendar.viewGregorian")}</button>
      </div>
      <div class="row-between adjust-row">
        <div class="row" style="gap:8px">
          <span class="label" style="margin:0">{t("calendar.adjustLabel")}</span>
          <Stepper value={adjustment} min={-2} max={2} step={1} onchange={(v) => (adjustment = v)} />
        </div>
        <Button variant="secondary" size="sm" onclick={() => void saveAdjustment()}>{t("common.save")}</Button>
      </div>
    </section>

    <section class="card cal-card">
      <header class="row-between cal-head">
        <button type="button" class="icon-btn" aria-label={t("calendar.prevMonth")} title={t("calendar.prevMonth")} onclick={() => shift(-1)}>
          <ChevronLeft size={20} strokeWidth={1.75} />
        </button>
        <h2 class="cal-title">{heading}</h2>
        <button type="button" class="icon-btn" aria-label={t("calendar.nextMonth")} title={t("calendar.nextMonth")} onclick={() => shift(1)}>
          <ChevronRight size={20} strokeWidth={1.75} />
        </button>
      </header>

      {#if loading}
        <Skeleton lines={7} height={34} />
      {:else if error}
        <div class="empty">
          <TriangleAlert size={26} strokeWidth={1.75} />
          <p class="empty-title">{error}</p>
          <Button variant="secondary" onclick={() => void load()}>{t("common.retry")}</Button>
        </div>
      {:else}
        <div class="week-row">
          {#each weekdays as w, i (i)}<span class="week-cell">{w}</span>{/each}
        </div>
        <div class="day-grid">
          {#each Array(lead) as _, i (i)}<span class="day-blank" aria-hidden="true"></span>{/each}
          {#if mode === "hijri" && hView}
            {#each hView.days as d (d.gregorian)}
              <button
                type="button"
                class="day-cell {d.isToday ? 'today' : ''} {d.isFriday ? 'friday' : ''}"
                onclick={() => app.navigate("calendar.day", { date: d.gregorian })}
              >
                <span class="day-main">{toBn(d.hijriDay)}</span>
                <span class="day-sub">{toBn(Number(d.gregorian.slice(8, 10)))}</span>
                <span class="day-dots">
                  {#if d.observances.length > 0}<i class="dot obs"></i>{/if}
                  {#if d.eventCount > 0}<i class="dot ev"></i>{/if}
                </span>
              </button>
            {/each}
          {:else if gView}
            {#each gView.days as d (d.date)}
              <button
                type="button"
                class="day-cell {d.isToday ? 'today' : ''} {d.isFriday ? 'friday' : ''}"
                onclick={() => app.navigate("calendar.day", { date: d.date })}
              >
                <span class="day-main">{toBn(d.day)}</span>
                <span class="day-sub">{toBn(d.hijriDay)} {d.hijriMonthBn.slice(0, 3)}</span>
                <span class="day-dots">
                  {#if d.observances.length > 0}<i class="dot obs"></i>{/if}
                  {#if d.eventCount > 0}<i class="dot ev"></i>{/if}
                </span>
              </button>
            {/each}
          {/if}
        </div>
        <div class="legend">
          <span class="legend-item"><i class="dot obs"></i>{t("calendar.observances")}</span>
          <span class="legend-item"><i class="dot ev"></i>{t("calendar.events")}</span>
          <span class="legend-item"><i class="dot today-dot"></i>{t("common.today")}</span>
        </div>
      {/if}
    </section>

    {#if monthObservances.length > 0}
      <section>
        <h2 class="section-title">{t("calendar.observances")}</h2>
        <div class="obs-grid">
          {#each monthObservances as o (o.id)}
            <article class="card obs-card">
              <span class="icon-box"><Star size={18} strokeWidth={1.75} /></span>
              <div class="grow">
                <h3 class="obs-title">{o.titleBn}</h3>
                <p class="hint" style="margin:2px 0 0">{o.descriptionBn}</p>
              </div>
              {#if o.gregorianDate}<span class="badge badge-accent">{formatDateBn(o.gregorianDate)}</span>{/if}
            </article>
          {/each}
        </div>
      </section>
    {/if}

    <section>
      <h2 class="section-title">{t("calendar.upcoming")}</h2>
      {#if upcoming.length === 0}
        <div class="card empty">
          <CalendarDays size={26} strokeWidth={1.5} />
          <p class="empty-title">{t("calendar.noUpcoming")}</p>
          <Button variant="secondary" size="sm" onclick={() => openEvent()}><Plus size={14} strokeWidth={2} />{t("calendar.addFirstEvent")}</Button>
        </div>
      {:else}
        <div class="stack-sm">
          {#each upcoming as ev (ev.id)}
            <button type="button" class="card card-hover up-row" onclick={() => app.navigate("calendar.day", { date: ev.startDate })}>
              <span class="icon-box"><CalendarDays size={18} strokeWidth={1.75} /></span>
              <span class="grow up-body">
                <span class="up-title">{ev.title}</span>
                <span class="hint up-meta">
                  {formatDateBn(ev.startDate)}
                  {#if !ev.allDay && ev.startTime}· <Clock size={12} strokeWidth={1.75} /> {formatTimeShort(ev.startTime)}{/if}
                  {#if ev.tag}· {ev.tag}{/if}
                </span>
              </span>
              {#if ev.reminderMinutes > 0}<span class="badge badge-primary">{t("calendar.reminderBefore", { minutes: toBn(ev.reminderMinutes) })}</span>{/if}
            </button>
          {/each}
        </div>
      {/if}
    </section>
  </div>

  <EventFormModal
    open={showEvent}
    defaultDate={defaultDate}
    onclose={() => (showEvent = false)}
    onsaved={() => void load()}
  />
</div>

<style>
  .cal-toolbar {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 10px;
    flex-wrap: wrap;
    padding: 10px 12px;
  }
  .cal-seg {
    min-width: 200px;
  }
  .seg-btn {
    flex: 1;
    min-height: 36px;
    border: 0;
    background: transparent;
    color: var(--text-muted);
    font-size: var(--type-sm);
    font-weight: 600;
    border-radius: var(--radius-md);
    padding: 0 10px;
  }
  .seg-btn.on {
    background: var(--surface);
    color: var(--primary);
    box-shadow: var(--shadow-sm);
  }
  .adjust-row {
    gap: 8px;
    flex-wrap: wrap;
  }
  .cal-card {
    padding: 12px;
  }
  .cal-head {
    margin-bottom: 10px;
  }
  .cal-title {
    margin: 0;
    font-size: var(--type-h3);
    font-weight: 700;
    text-align: center;
  }
  .week-row {
    display: grid;
    grid-template-columns: repeat(7, minmax(0, 1fr));
    gap: 4px;
    margin-bottom: 4px;
  }
  .week-cell {
    text-align: center;
    font-size: 11px;
    font-weight: 600;
    color: var(--text-muted);
    padding: 4px 0;
  }
  .day-grid {
    display: grid;
    grid-template-columns: repeat(7, minmax(0, 1fr));
    gap: 4px;
  }
  .day-blank {
    min-height: 58px;
  }
  .day-cell {
    position: relative;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: 1px;
    min-height: 58px;
    padding: 4px 2px 8px;
    border-radius: var(--radius-md);
    border: 1px solid transparent;
    background: var(--surface-muted);
    color: var(--text);
    transition: border-color var(--transition-fast), background var(--transition-fast);
  }
  .day-cell:hover {
    border-color: var(--primary);
  }
  .day-cell.friday .day-main {
    color: var(--accent);
  }
  .day-cell.today {
    border-color: var(--primary);
    background: var(--primary-soft);
  }
  .day-main {
    font-size: var(--type-body);
    font-weight: 700;
    line-height: 1.2;
  }
  .day-sub {
    font-size: 10px;
    color: var(--text-muted);
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
    max-width: 100%;
  }
  .day-dots {
    position: absolute;
    bottom: 4px;
    display: inline-flex;
    gap: 3px;
  }
  .dot {
    display: inline-block;
    width: 6px;
    height: 6px;
    border-radius: 50%;
  }
  .dot.obs {
    background: var(--accent);
  }
  .dot.ev {
    background: var(--primary);
  }
  .dot.today-dot {
    background: var(--primary);
    outline: 2px solid var(--primary-soft);
  }
  .legend {
    display: flex;
    flex-wrap: wrap;
    gap: 14px;
    margin-top: 10px;
    padding-top: 8px;
    border-top: 1px solid var(--border);
  }
  .legend-item {
    display: inline-flex;
    align-items: center;
    gap: 5px;
    font-size: 11px;
    color: var(--text-muted);
  }
  .obs-grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(280px, 1fr));
    gap: 10px;
  }
  .obs-card {
    display: flex;
    align-items: flex-start;
    gap: 11px;
    padding: 12px;
  }
  .obs-title {
    margin: 0;
    font-size: var(--type-sm);
    font-weight: 700;
  }
  .up-row {
    display: flex;
    align-items: center;
    gap: 10px;
    width: 100%;
    text-align: start;
    color: var(--text);
    padding: 10px 12px;
    flex-wrap: wrap;
  }
  .up-body {
    display: flex;
    flex-direction: column;
    gap: 2px;
    min-width: 150px;
  }
  .up-title {
    font-size: var(--type-sm);
    font-weight: 700;
  }
  .up-meta {
    display: inline-flex;
    align-items: center;
    gap: 4px;
    flex-wrap: wrap;
  }
  @media (max-width: 480px) {
    .cal-card {
      padding: 8px;
    }
    .day-cell,
    .day-blank {
      min-height: 50px;
    }
  }
</style>
