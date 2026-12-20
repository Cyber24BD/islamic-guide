<script lang="ts">
  import { onMount } from "svelte";
  import { CalendarDays, Compass, MapPin, Settings2, TriangleAlert } from "lucide-svelte";
  import { getNextPrayer, getPrayerSettings, getTimes } from "../../../lib/api/prayer";
  import { errorText } from "../../../lib/api/errors";
  import { t } from "../../../lib/i18n";
  import { countdownBn, formatClock, formatLongDateBn, toBn } from "../../../lib/i18n/format";
  import { todayISO } from "../../../lib/utils/time";
  import { app } from "../../../lib/stores/app.svelte";
  import Button from "../../../lib/ui/forms/Button.svelte";
  import PageHeader from "../../../lib/ui/layout/PageHeader.svelte";
  import Skeleton from "../../../lib/ui/layout/Skeleton.svelte";
  import type { DayTimes, NextPrayer, PrayerSettings } from "../types";

  const ORDER: { key: keyof DayTimes; labelKey: string; main?: boolean }[] = [
    { key: "imsak", labelKey: "prayer.imsak" },
    { key: "fajr", labelKey: "prayer.fajr", main: true },
    { key: "sunrise", labelKey: "prayer.sunrise" },
    { key: "dhuhr", labelKey: "prayer.dhuhr", main: true },
    { key: "asr", labelKey: "prayer.asr", main: true },
    { key: "sunset", labelKey: "prayer.sunset" },
    { key: "maghrib", labelKey: "prayer.maghrib", main: true },
    { key: "isha", labelKey: "prayer.isha", main: true },
    { key: "midnight", labelKey: "prayer.midnight" },
  ];

  let times = $state<DayTimes | null>(null);
  let next = $state<NextPrayer | null>(null);
  let settings = $state<PrayerSettings | null>(null);
  let loading = $state(true);
  let error = $state("");
  let remaining = $state(0);

  async function load(): Promise<void> {
    loading = true;
    error = "";
    try {
      const [tm, nx, st] = await Promise.all([getTimes(todayISO()), getNextPrayer(), getPrayerSettings()]);
      times = tm as DayTimes;
      next = nx as NextPrayer;
      settings = st as PrayerSettings;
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
      <div class="card"><Skeleton lines={4} height={18} /></div>
      <div class="card"><Skeleton lines={8} height={18} /></div>
    </div>
  {:else if error && !times}
    <div class="card empty">
      <TriangleAlert size={26} strokeWidth={1.75} />
      <p class="empty-title">{error}</p>
      <Button variant="secondary" onclick={() => void load()}>{t("common.retry")}</Button>
    </div>
  {:else if times}
    <div class="prayer-layout">
      <section class="card next-card">
        <span class="section-label" style="margin:0">{t("prayer.nextPrayer")}</span>
        {#if settings}
          <span class="chip city-chip"><MapPin size={13} strokeWidth={1.75} />{settings.nameBn}</span>
        {/if}
        {#if next}
          <div class="next-main">
            <div>
              <div class="next-name">{next.nameBn}</div>
              <div class="next-time">{formatClock(next.time)}</div>
            </div>
            <div class="next-count">
              <span class="hint">{t("prayer.remaining")}</span>
              <strong class="tabular">{countdownBn(remaining)}</strong>
            </div>
          </div>
        {/if}
        <p class="hint next-date">{formatLongDateBn(times.date)}</p>
        <div class="next-links">
          <Button variant="secondary" size="sm" onclick={() => app.navigate("prayer.qibla")}>
            <Compass size={16} strokeWidth={1.75} />{t("prayer.qibla")}
          </Button>
          <Button variant="secondary" size="sm" onclick={() => app.navigate("prayer.month")}>
            <CalendarDays size={16} strokeWidth={1.75} />{t("prayer.month")}
          </Button>
          <Button variant="secondary" size="sm" onclick={() => app.navigate("prayer.settings")}>
            <Settings2 size={16} strokeWidth={1.75} />{t("prayer.settings")}
          </Button>
        </div>
      </section>

      <section class="card times-card">
        <h2 class="section-title" style="margin:0 0 4px">{t("prayer.todayTimes")}</h2>
        <ul class="times-list">
          {#each ORDER as row (row.key)}
            <li class="time-row {next && next.prayer === row.key && !next.tomorrow ? 'current' : ''} {row.main ? 'main' : ''}">
              <span class="time-name">{t(row.labelKey)}</span>
              <span class="time-val tabular">{formatClock(String(times[row.key] ?? ""))}</span>
              <span class="time-raw tabular">{toBn(String(times[row.key] ?? ""))}</span>
            </li>
          {/each}
        </ul>
      </section>
    </div>
  {/if}
</div>

<style>
  .prayer-layout {
    display: grid;
    grid-template-columns: minmax(0, 1fr) minmax(0, 1.15fr);
    gap: 16px;
    align-items: start;
  }
  .next-card {
    display: flex;
    flex-direction: column;
    gap: 10px;
  }
  .city-chip {
    align-self: flex-start;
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
  .next-date {
    margin: 0;
  }
  .next-links {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
    padding-top: 10px;
    border-top: 1px solid var(--border);
  }
  .times-card {
    min-width: 0;
  }
  .times-list {
    list-style: none;
    margin: 0;
    padding: 0;
    display: flex;
    flex-direction: column;
  }
  .time-row {
    display: flex;
    align-items: center;
    gap: 10px;
    padding: 9px 10px;
    border-radius: var(--radius-md);
    border-bottom: 1px solid var(--border);
  }
  .time-row:last-child {
    border-bottom: 0;
  }
  .time-row.main .time-name {
    color: var(--text);
    font-weight: 600;
  }
  .time-row.current {
    background: var(--primary-soft);
  }
  .time-row.current .time-name,
  .time-row.current .time-val {
    color: var(--primary);
  }
  .time-name {
    flex: 1;
    font-size: var(--type-sm);
    color: var(--text-muted);
    font-weight: 500;
  }
  .time-val {
    font-size: var(--type-sm);
    font-weight: 600;
  }
  .time-raw {
    width: 48px;
    text-align: end;
    font-size: var(--type-caption);
    color: var(--text-muted);
  }
  @media (max-width: 899px) {
    .prayer-layout {
      grid-template-columns: minmax(0, 1fr);
    }
  }
</style>
