<script lang="ts">
  import { Clock, Compass, MapPin } from "lucide-svelte";
  import { t } from "../../../lib/i18n";
  import { countdownBn, formatClock, toBn } from "../../../lib/i18n/format";
  import { app } from "../../../lib/stores/app.svelte";
  import type { HomePrayer } from "../types";

  let { prayer, onrefresh }: { prayer: HomePrayer; onrefresh?: () => void } = $props();

  let remaining = $state(0);
  let fired = false;

  $effect(() => {
    remaining = Math.max(0, Math.floor(prayer.next.remainingSeconds));
    fired = false;
  });

  $effect(() => {
    const timer = setInterval(() => {
      if (remaining > 0) {
        remaining -= 1;
        if (remaining === 0 && !fired) {
          fired = true;
          onrefresh?.();
        }
      }
    }, 1000);
    return () => clearInterval(timer);
  });

  const prayers: { key: string; labelKey: string }[] = [
    { key: "fajr", labelKey: "prayer.fajr" },
    { key: "dhuhr", labelKey: "prayer.dhuhr" },
    { key: "asr", labelKey: "prayer.asr" },
    { key: "maghrib", labelKey: "prayer.maghrib" },
    { key: "isha", labelKey: "prayer.isha" },
  ];
</script>

<section class="card prayer-card">
  <div class="row-between">
    <span class="section-label" style="margin:0">{t("home.nextPrayer")}</span>
    <span class="chip city-chip"><MapPin size={13} strokeWidth={1.75} />{prayer.cityBn}</span>
  </div>

  <div class="prayer-main">
    <div class="prayer-name-wrap">
      <div class="prayer-name">{prayer.next.nameBn}</div>
      <div class="prayer-time">{formatClock(prayer.next.time)}</div>
    </div>
    <div class="prayer-count" aria-live="off">
      <span class="count-label">{t("home.remaining")}</span>
      <span class="count-value tabular">{countdownBn(remaining)}</span>
    </div>
  </div>

  <div class="progress" aria-hidden="true">
    <span style="width:{Math.max(3, Math.min(100, (remaining / 43200) * 100))}%"></span>
  </div>

  <div class="times-row">
    {#each prayers as p (p.key)}
      <button
        type="button"
        class="time-pill"
        class:active={p.key === prayer.next.prayer}
        onclick={() => app.navigate("prayer.home")}
      >
        <span class="time-pill-name">{t(p.labelKey)}</span>
        <span class="time-pill-time tabular">{toBn(prayer.times[p.key] ?? "")}</span>
      </button>
    {/each}
  </div>

  <div class="prayer-foot">
    <button type="button" class="link-btn" onclick={() => app.navigate("prayer.month")}>
      <Clock size={14} strokeWidth={1.75} />{t("prayer.month")}
    </button>
    <button type="button" class="link-btn" onclick={() => app.navigate("prayer.qibla")}>
      <Compass size={14} strokeWidth={1.75} />{t("prayer.qibla")} · {toBn(Math.round(prayer.qiblaBearing))}°
    </button>
  </div>
</section>

<style>
  .prayer-card {
    display: flex;
    flex-direction: column;
    gap: 12px;
    background: var(--surface);
  }
  .city-chip {
    background: var(--surface);
  }
  .prayer-main {
    display: flex;
    align-items: flex-end;
    justify-content: space-between;
    gap: 16px;
    flex-wrap: wrap;
  }
  .prayer-name {
    font-size: var(--type-display);
    font-weight: 700;
    color: var(--primary);
    line-height: 1.25;
  }
  .prayer-time {
    font-size: var(--type-h3);
    color: var(--text-muted);
    font-weight: 600;
  }
  .prayer-count {
    display: flex;
    flex-direction: column;
    align-items: flex-end;
    text-align: end;
  }
  .count-label {
    font-size: var(--type-caption);
    color: var(--text-muted);
  }
  .count-value {
    font-size: var(--type-h2);
    font-weight: 700;
    color: var(--text);
  }
  .times-row {
    display: grid;
    grid-template-columns: repeat(5, minmax(0, 1fr));
    gap: 6px;
  }
  .time-pill {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 1px;
    padding: 8px 4px;
    border-radius: var(--radius-md);
    border: 1px solid var(--border);
    background: var(--surface);
    color: var(--text);
    min-height: 52px;
    transition: border-color var(--transition-fast), background var(--transition-fast);
  }
  .time-pill:hover {
    border-color: var(--primary);
  }
  .time-pill.active {
    background: var(--primary-soft);
    border-color: var(--primary);
    color: var(--primary);
  }
  .time-pill-name {
    font-size: 11px;
    font-weight: 600;
    color: var(--text-muted);
  }
  .time-pill.active .time-pill-name {
    color: var(--primary);
  }
  .time-pill-time {
    font-size: var(--type-sm);
    font-weight: 600;
  }
  .prayer-foot {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
    flex-wrap: wrap;
  }
  @media (max-width: 420px) {
    .times-row {
      gap: 4px;
    }
    .time-pill {
      padding: 7px 2px;
    }
    .time-pill-time {
      font-size: 12px;
    }
  }
</style>
