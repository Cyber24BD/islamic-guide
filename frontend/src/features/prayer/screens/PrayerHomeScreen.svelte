<script lang="ts">
  import { onMount } from "svelte";
  import {
    CalendarDays, ChevronRight, Compass, HandHeart, ListChecks, MapPin, Moon, Navigation, Settings2,
    Sunrise, Sunset, TriangleAlert,
  } from "lucide-svelte";
  import { getNextPrayer, getPrayerSettings, getQibla, getTimes } from "../../../lib/api/prayer";
  import { errorText } from "../../../lib/api/errors";
  import { t } from "../../../lib/i18n";
  import { countdownBn, formatClock, formatLongDateBn, toBn } from "../../../lib/i18n/format";
  import { shiftDate, todayISO } from "../../../lib/utils/time";
  import { app } from "../../../lib/stores/app.svelte";
  import Button from "../../../lib/ui/forms/Button.svelte";
  import PageHeader from "../../../lib/ui/layout/PageHeader.svelte";
  import Skeleton from "../../../lib/ui/layout/Skeleton.svelte";
  import type { DayTimes, NextPrayer, PrayerSettings, Qibla } from "../types";

  type MainKey = "fajr" | "dhuhr" | "asr" | "maghrib" | "isha";
  type OtherKey = "imsak" | "sunrise" | "sunset" | "midnight";

  const MAIN: { key: MainKey; labelKey: string; rakatKey: string }[] = [
    { key: "fajr", labelKey: "prayer.fajr", rakatKey: "prayer.rakatFajr" },
    { key: "dhuhr", labelKey: "prayer.dhuhr", rakatKey: "prayer.rakatDhuhr" },
    { key: "asr", labelKey: "prayer.asr", rakatKey: "prayer.rakatAsr" },
    { key: "maghrib", labelKey: "prayer.maghrib", rakatKey: "prayer.rakatMaghrib" },
    { key: "isha", labelKey: "prayer.isha", rakatKey: "prayer.rakatIsha" },
  ];
  const OTHER: { key: OtherKey; labelKey: string; icon: typeof Moon }[] = [
    { key: "imsak", labelKey: "prayer.imsak", icon: Moon },
    { key: "sunrise", labelKey: "prayer.sunrise", icon: Sunrise },
    { key: "sunset", labelKey: "prayer.sunset", icon: Sunset },
    { key: "midnight", labelKey: "prayer.midnight", icon: Moon },
  ];

  let times = $state<DayTimes | null>(null);
  let next = $state<NextPrayer | null>(null);
  let settings = $state<PrayerSettings | null>(null);
  let qibla = $state<Qibla | null>(null);
  let loading = $state(true);
  let error = $state("");
  let remaining = $state(0);

  function toMin(v: string): number {
    const [h, m] = String(v || "").split(":").map(Number);
    return (h || 0) * 60 + (m || 0);
  }

  async function load(): Promise<void> {
    loading = true;
    error = "";
    try {
      const [tm, nx, st, qb] = await Promise.all([getTimes(todayISO()), getNextPrayer(), getPrayerSettings(), getQibla()]);
      times = tm as DayTimes;
      next = nx as NextPrayer;
      settings = st as PrayerSettings;
      qibla = qb as Qibla;
      remaining = Math.max(0, Math.floor(next.remainingSeconds));
    } catch (e) {
      error = errorText(e);
    } finally {
      loading = false;
    }
  }

  $effect(() => {
    const timer = setInterval(() => {
      if (remaining > 0) {
        remaining -= 1;
        if (remaining === 0) void load();
      }
    }, 1000);
    return () => clearInterval(timer);
  });

  onMount(() => { void load(); });

  function prayerStatus(key: MainKey): "next" | "done" | "upcoming" {
    if (!next) return "upcoming";
    if (next.prayer === key) return next.tomorrow ? "done" : "next";
    if (next.tomorrow) return "done";
    const ni = MAIN.findIndex((r) => r.key === next?.prayer);
    const idx = MAIN.findIndex((r) => r.key === key);
    return idx < ni ? "done" : "upcoming";
  }

  function statusLabel(st: "next" | "done" | "upcoming"): string {
    if (st === "next") return t("prayer.statusNext");
    if (st === "done") return t("prayer.statusDone");
    return t("prayer.statusUpcoming");
  }

  const statuses = $derived.by(() => {
    const map = {} as Record<MainKey, "next" | "done" | "upcoming">;
    for (const row of MAIN) map[row.key] = prayerStatus(row.key);
    return map;
  });

  const progress = $derived.by(() => {
    if (!next || !times) return 0;
    const idx = MAIN.findIndex((r) => r.key === next?.prayer);
    if (idx < 0) return 0;
    const prevKey = MAIN[(idx + 4) % 5].key;
    const endMin = toMin(String(times[next.prayer as keyof DayTimes] ?? next.time)) + (next.tomorrow ? 1440 : 0);
    const startMin = toMin(String(times[prevKey] ?? ""));
    const total = Math.max(1, (endMin - startMin) * 60);
    const elapsed = total - Math.max(0, remaining);
    return Math.max(0, Math.min(100, (elapsed / total) * 100));
  });

  const jumuah = $derived.by(() => {
    if (!times) return null;
    const now = new Date();
    let diff = (5 - now.getDay() + 7) % 7;
    if (diff === 0 && now.getHours() * 60 + now.getMinutes() >= toMin(times.dhuhr)) diff = 7;
    return { date: shiftDate(todayISO(), diff), today: diff === 0 };
  });
</script>

<div class="page">
  <PageHeader title={t("nav.prayer")} subtitle={t("prayer.today")}>
    {#snippet actions()}
      <button type="button" class="icon-btn" aria-label={t("prayer.month")} title={t("prayer.month")} onclick={() => app.navigate("prayer.month")}>
        <CalendarDays size={20} strokeWidth={1.75} />
      </button>
      <button type="button" class="icon-btn" aria-label={t("prayer.settings")} title={t("prayer.settings")} onclick={() => app.navigate("prayer.settings")}>
        <Settings2 size={20} strokeWidth={1.75} />
      </button>
    {/snippet}
  </PageHeader>

  {#if loading && !times}
    <div class="stack-lg">
      <div class="card"><Skeleton lines={5} height={18} /></div>
      <div class="card"><Skeleton lines={7} height={18} /></div>
    </div>
  {:else if error && !times}
    <div class="card empty">
      <TriangleAlert size={26} strokeWidth={1.75} />
      <p class="empty-title">{error}</p>
      <Button variant="secondary" onclick={() => void load()}>{t("common.retry")}</Button>
    </div>
  {:else if times}
    <div class="stack-lg">
      <div class="prayer-layout">
        <section class="card next-card">
          <div class="row-between">
            <span class="section-label" style="margin:0">{t("prayer.nextPrayer")}</span>
            {#if settings}
              <span class="chip city-chip"><MapPin size={13} strokeWidth={1.75} />{settings.nameBn}</span>
            {/if}
          </div>
          {#if next}
            <div class="next-main">
              <div>
                <div class="next-name">{next.nameBn}</div>
                <div class="next-time tabular">{formatClock(next.time)}</div>
              </div>
              <div class="next-count">
                <span class="hint">{t("prayer.remaining")}</span>
                <strong class="tabular">{countdownBn(remaining)}</strong>
              </div>
            </div>
            <div class="waqt-progress">
              <div class="row-between">
                <span class="hint">{t("prayer.waqtProgress")}</span>
                <span class="hint tabular">{toBn(Math.round(progress))}%</span>
              </div>
              <div class="progress" role="progressbar" aria-label={t("prayer.waqtProgress")} aria-valuenow={Math.round(progress)} aria-valuemin="0" aria-valuemax="100">
                <span style="width:{progress}%"></span>
              </div>
            </div>
          {/if}
          <p class="hint next-date">{formatLongDateBn(times.date)}</p>
        </section>

        <section class="card today-card">
          <div class="row-between card-head">
            <h2 class="section-title" style="margin:0">{t("prayer.todayPrayers")}</h2>
            {#if settings}<span class="chip">{settings.methodNameBn}</span>{/if}
          </div>
          <div class="waqt-grid">
            {#each MAIN as row (row.key)}
              <div class="waqt-item {statuses[row.key]}">
                <div class="waqt-top">
                  <span class="waqt-name">{t(row.labelKey)}</span>
                  <span class="waqt-badge">{statusLabel(statuses[row.key])}</span>
                </div>
                <div class="waqt-time tabular">{formatClock(String(times[row.key] ?? ""))}</div>
                <div class="waqt-rakat">{t(row.rakatKey)}</div>
              </div>
            {/each}
          </div>
          <div class="sub-times">
            {#each OTHER as o (o.key)}
              <div class="sub-time">
                <span class="sub-label"><o.icon size={14} strokeWidth={1.75} />{t(o.labelKey)}</span>
                <span class="tabular">{formatClock(String(times[o.key] ?? ""))}</span>
              </div>
            {/each}
          </div>
        </section>
      </div>

      <div class="glance-grid">
        <button type="button" class="card card-hover glance-card" onclick={() => app.navigate("prayer.qibla")} aria-label={t("prayer.openQibla")}>
          <span class="glance-icon">
            <Navigation size={22} strokeWidth={1.75} style={qibla ? `transform: rotate(${qibla.bearing}deg)` : ""} />
          </span>
          <span class="glance-body">
            <span class="glance-label">{t("prayer.qiblaDirection")}</span>
            <strong class="glance-value tabular">{qibla ? `${toBn(Math.round(qibla.bearing))}°` : "—"}</strong>
            <span class="hint">{qibla ? `${toBn(qibla.distanceKm)} ${t("prayer.km")} · ${qibla.locationName}` : t("prayer.qiblaCardHint")}</span>
          </span>
          <ChevronRight size={18} strokeWidth={1.75} class="glance-arrow" />
        </button>

        <div class="card glance-card">
          <span class="glance-icon accent"><CalendarDays size={22} strokeWidth={1.75} /></span>
          <span class="glance-body">
            <span class="glance-label">{jumuah?.today ? t("prayer.jumuahToday") : t("prayer.jumuahNext")}</span>
            <strong class="glance-value jumuah-date">{jumuah ? formatLongDateBn(jumuah.date) : "—"}</strong>
            <span class="hint">{t("prayer.jumuahTime", { time: formatClock(String(times.dhuhr ?? "")) })}</span>
          </span>
        </div>
      </div>

      <section class="card guide-card">
        <div class="row guide-head">
          <span class="icon-box"><ListChecks size={18} strokeWidth={1.75} /></span>
          <div>
            <h2 class="section-title" style="margin:0">{t("prayer.sunanGuide")}</h2>
            <p class="hint" style="margin:1px 0 0">{t("prayer.sunanGuideHint")}</p>
          </div>
        </div>
        <ul class="guide-list">
          {#each MAIN as row (row.key)}
            <li class="guide-row">
              <span class="guide-name">{t(row.labelKey)}</span>
              <span class="guide-rakat">{t(row.rakatKey)}</span>
              <span class="guide-time tabular">{formatClock(String(times[row.key] ?? ""))}</span>
            </li>
          {/each}
        </ul>
      </section>

      <section>
        <h2 class="section-title">{t("prayer.quickAccess")}</h2>
        <div class="quick-grid">
          <button type="button" class="card card-hover quick-tile" onclick={() => app.navigate("prayer.month")}>
            <span class="icon-box"><CalendarDays size={18} strokeWidth={1.75} /></span>
            <span class="quick-label">{t("prayer.month")}</span>
          </button>
          <button type="button" class="card card-hover quick-tile" onclick={() => app.navigate("prayer.qibla")}>
            <span class="icon-box"><Compass size={18} strokeWidth={1.75} /></span>
            <span class="quick-label">{t("prayer.compass")}</span>
          </button>
          <button type="button" class="card card-hover quick-tile" onclick={() => app.navigate("worship.today")}>
            <span class="icon-box"><ListChecks size={18} strokeWidth={1.75} /></span>
            <span class="quick-label">{t("prayer.worshipTracker")}</span>
          </button>
          <button type="button" class="card card-hover quick-tile" onclick={() => app.navigate("duas.home")}>
            <span class="icon-box"><HandHeart size={18} strokeWidth={1.75} /></span>
            <span class="quick-label">{t("prayer.duasLink")}</span>
          </button>
        </div>
      </section>
    </div>
  {/if}
</div>

<style>
  .prayer-layout {
    display: grid;
    grid-template-columns: minmax(0, 0.92fr) minmax(0, 1.3fr);
    gap: 16px;
    align-items: start;
  }
  .next-card {
    display: flex;
    flex-direction: column;
    gap: 12px;
    min-width: 0;
  }
  .city-chip {
    align-self: flex-start;
    max-width: 100%;
  }
  .next-main {
    display: flex;
    align-items: flex-end;
    justify-content: space-between;
    gap: 12px;
    flex-wrap: wrap;
  }
  .next-name {
    font-size: var(--type-display);
    font-weight: 700;
    color: var(--primary);
    line-height: 1.3;
  }
  .next-time {
    font-size: var(--type-h3);
    font-weight: 600;
    color: var(--text-muted);
  }
  .next-count {
    display: flex;
    flex-direction: column;
    align-items: flex-end;
    text-align: end;
  }
  .next-count strong {
    font-size: var(--type-h2);
    color: var(--text);
  }
  .waqt-progress {
    display: flex;
    flex-direction: column;
    gap: 6px;
  }
  .next-date {
    margin: 0;
    padding-top: 10px;
    border-top: 1px solid var(--border);
  }
  .today-card {
    min-width: 0;
    display: flex;
    flex-direction: column;
    gap: 12px;
  }
  .card-head {
    gap: 8px;
    flex-wrap: wrap;
  }
  .waqt-grid {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(150px, 1fr));
    gap: 8px;
  }
  .waqt-item {
    display: flex;
    flex-direction: column;
    gap: 2px;
    padding: 10px 11px;
    border-radius: var(--radius-md);
    border: 1px solid var(--border);
    background: var(--surface-muted);
    min-width: 0;
  }
  .waqt-item.next {
    border-color: var(--primary);
    background: var(--primary-soft);
  }
  .waqt-item.done {
    opacity: 0.78;
  }
  .waqt-top {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 6px;
  }
  .waqt-name {
    font-size: var(--type-sm);
    font-weight: 700;
    color: var(--text);
  }
  .waqt-item.next .waqt-name,
  .waqt-item.next .waqt-time {
    color: var(--primary);
  }
  .waqt-badge {
    font-size: var(--type-caption);
    color: var(--text-muted);
    font-weight: 600;
    white-space: nowrap;
  }
  .waqt-item.next .waqt-badge {
    color: var(--primary);
  }
  .waqt-time {
    font-size: var(--type-body);
    font-weight: 700;
    color: var(--text);
  }
  .waqt-rakat {
    font-size: var(--type-caption);
    color: var(--text-muted);
    line-height: 1.6;
  }
  .sub-times {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(150px, 1fr));
    gap: 6px 12px;
    padding-top: 12px;
    border-top: 1px solid var(--border);
  }
  .sub-time {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
    font-size: var(--type-sm);
    color: var(--text);
  }
  .sub-label {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    color: var(--text-muted);
    font-size: var(--type-caption);
    font-weight: 500;
  }
  .glance-grid {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(260px, 1fr));
    gap: 12px;
  }
  .glance-card {
    display: flex;
    align-items: center;
    gap: 12px;
    width: 100%;
    text-align: start;
    color: var(--text);
    padding: 14px 16px;
  }
  .glance-icon {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 44px;
    height: 44px;
    flex-shrink: 0;
    border-radius: var(--radius-md);
    background: var(--primary-soft);
    color: var(--primary);
  }
  .glance-icon.accent {
    background: var(--accent-soft);
    color: var(--accent-foreground);
  }
  .glance-body {
    display: flex;
    flex-direction: column;
    min-width: 0;
    flex: 1;
    gap: 1px;
  }
  .glance-label {
    font-size: var(--type-caption);
    font-weight: 600;
    color: var(--text-muted);
  }
  .glance-value {
    font-size: var(--type-h2);
    font-weight: 700;
    color: var(--text);
    line-height: 1.4;
  }
  .jumuah-date {
    font-size: var(--type-h3);
  }
  .glance-arrow {
    color: var(--text-muted);
    flex-shrink: 0;
  }
  .guide-card {
    display: flex;
    flex-direction: column;
    gap: 12px;
  }
  .guide-head {
    gap: 10px;
    align-items: center;
  }
  .guide-list {
    list-style: none;
    margin: 0;
    padding: 0;
    display: flex;
    flex-direction: column;
  }
  .guide-row {
    display: grid;
    grid-template-columns: minmax(70px, 0.5fr) minmax(0, 1.6fr) auto;
    align-items: center;
    gap: 10px;
    padding: 9px 4px;
    border-bottom: 1px solid var(--border);
  }
  .guide-row:last-child {
    border-bottom: 0;
    padding-bottom: 0;
  }
  .guide-name {
    font-weight: 700;
    color: var(--primary);
  }
  .guide-rakat {
    font-size: var(--type-sm);
    color: var(--text);
  }
  .guide-time {
    font-size: var(--type-sm);
    font-weight: 600;
    color: var(--text-muted);
    white-space: nowrap;
  }
  .quick-grid {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(160px, 1fr));
    gap: 10px;
  }
  .quick-tile {
    display: flex;
    align-items: center;
    gap: 10px;
    padding: 12px 14px;
    text-align: start;
    color: var(--text);
  }
  .quick-label {
    font-size: var(--type-sm);
    font-weight: 600;
    line-height: 1.5;
  }
  @media (max-width: 899px) {
    .prayer-layout {
      grid-template-columns: minmax(0, 1fr);
    }
  }
  @media (max-width: 520px) {
    .guide-row {
      grid-template-columns: minmax(0, 1fr) auto;
    }
    .guide-rakat {
      grid-column: 1 / -1;
      grid-row: 2;
    }
  }
</style>
