<script lang="ts">
  import { t } from "../../../lib/i18n";
  import { monthNameBn, toBn } from "../../../lib/i18n/format";
  import type { PeriodStats, TrackerSettings } from "../types";

  interface Props {
    thisMonth: PeriodStats;
    previousMonth: PeriodStats;
    settings: TrackerSettings;
  }

  let { thisMonth, previousMonth, settings }: Props = $props();

  const rows = $derived([
    {
      mode: "reading" as const,
      label: t("quran.trackerReading"),
      count: thisMonth.reading,
      days: thisMonth.readingDays,
      goal: settings.readingMonthlyGoal,
    },
    {
      mode: "listening" as const,
      label: t("quran.trackerListening"),
      count: thisMonth.listening,
      days: thisMonth.listeningDays,
      goal: settings.listeningMonthlyGoal,
    },
  ]);
  const periodLabel = $derived(`${monthNameBn(thisMonth.month)} ${toBn(thisMonth.year)}`);

  function goalPct(count: number, goal: number): number {
    if (goal <= 0) return 0;
    return Math.max(0, Math.min(100, Math.round((count / goal) * 100)));
  }
</script>

<section class="card">
  <div class="card-head">
    <h2 class="card-title">{t("quran.trackerThisMonth")} · {periodLabel}</h2>
    <span class="note-pill">
      {t("quran.trackerPrevMonth")}: {toBn(previousMonth.reading)} {t("quran.trackerReading")} · {toBn(previousMonth.listening)} {t("quran.trackerListening")}
    </span>
  </div>
  <div class="month-modes">
    {#each rows as row (row.mode)}
      <div class="mm-row">
        <div class="mm-top">
          <span class="mm-label"><i class="dot {row.mode}"></i>{row.label}</span>
          <span class="mm-count">{row.goal > 0 ? t("quran.trackerGoalCount", { count: toBn(row.count), goal: toBn(row.goal) }) : toBn(row.count)}</span>
        </div>
        {#if row.goal > 0}
          <div
            class="mm-bar"
            role="progressbar"
            aria-label="{row.label} {t('quran.trackerThisMonth')}"
            aria-valuemin="0"
            aria-valuemax="100"
            aria-valuenow={goalPct(row.count, row.goal)}
          >
            <span class="mm-bar-fill {row.mode}" style="width:{goalPct(row.count, row.goal)}%"></span>
          </div>
        {:else}
          <div class="mm-no-goal">{t("quran.trackerNoGoal")}</div>
        {/if}
        {#if row.days > 0}<span class="mm-days">{t("quran.trackerDaysSpent", { days: toBn(row.days) })}</span>{/if}
      </div>
    {/each}
  </div>
</section>

<style>
  .card-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 10px;
    flex-wrap: wrap;
    margin-bottom: 12px;
  }
  .card-title {
    margin: 0;
    font-size: var(--type-h3);
    font-weight: 600;
  }
  .note-pill {
    padding: 4px 11px;
    border-radius: var(--radius-pill);
    background: var(--surface-muted);
    color: var(--text-muted);
    font-size: var(--type-caption);
  }
  .month-modes {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 14px;
  }
  .mm-row {
    display: flex;
    flex-direction: column;
    gap: 6px;
  }
  .mm-top {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
    flex-wrap: wrap;
  }
  .mm-label {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    font-weight: 600;
    font-size: var(--type-sm);
  }
  .mm-count {
    font-size: var(--type-sm);
    font-weight: 700;
    font-variant-numeric: tabular-nums;
  }
  .mm-bar {
    height: 8px;
    border-radius: var(--radius-pill);
    background: var(--surface-muted);
    overflow: hidden;
  }
  .mm-bar-fill {
    display: block;
    height: 100%;
    border-radius: var(--radius-pill);
    transition: width var(--transition-med);
  }
  .mm-bar-fill.reading {
    background: var(--primary);
  }
  .mm-bar-fill.listening {
    background: var(--accent);
  }
  .mm-no-goal,
  .mm-days {
    font-size: var(--type-caption);
    color: var(--text-muted);
  }
  .dot {
    display: inline-block;
    width: 8px;
    height: 8px;
    border-radius: 50%;
    margin-inline-end: 5px;
  }
  .dot.reading {
    background: var(--primary);
  }
  .dot.listening {
    background: var(--accent);
  }
  @media (max-width: 799px) {
    .month-modes {
      grid-template-columns: minmax(0, 1fr);
    }
  }
</style>
