<script lang="ts">
  import { Award, CalendarDays, Target } from "lucide-svelte";
  import { t } from "../../../lib/i18n";
  import { formatDateBn, monthNameBn, toBn } from "../../../lib/i18n/format";
  import type { LifetimeStats, PeriodStats } from "../types";

  interface Props {
    thisYear: PeriodStats;
    previousYear: PeriodStats;
    selectedStats: PeriodStats;
    lifetime: LifetimeStats;
  }

  let { thisYear, previousYear, selectedStats, lifetime }: Props = $props();

  const selectedLabel = $derived(`${monthNameBn(selectedStats.month)} ${toBn(selectedStats.year)}`);
</script>

<div class="stats-3">
  <section class="card stat-card">
    <span class="stat-label"><CalendarDays size={15} strokeWidth={1.75} />{t("quran.trackerThisYear")} · {toBn(thisYear.year)}</span>
    <div class="stat-total">{toBn(thisYear.total)} <small>{t("quran.trackerKhatms")}</small></div>
    <div class="stat-split">
      <span><i class="dot reading"></i>{t("quran.trackerReading")} <strong>{toBn(thisYear.reading)}</strong></span>
      <span><i class="dot listening"></i>{t("quran.trackerListening")} <strong>{toBn(thisYear.listening)}</strong></span>
    </div>
    <div class="stat-note">
      {t("quran.trackerPrevYear")}: {toBn(previousYear.total)} {t("quran.trackerKhatms")}
      ({toBn(previousYear.reading)} {t("quran.trackerReading")} · {toBn(previousYear.listening)} {t("quran.trackerListening")})
    </div>
  </section>

  <section class="card stat-card">
    <span class="stat-label"><Target size={15} strokeWidth={1.75} />{t("quran.trackerSelectedMonth")} · {selectedLabel}</span>
    <div class="stat-total">{toBn(selectedStats.total)} <small>{t("quran.trackerKhatms")}</small></div>
    <div class="selected-line">
      <span><i class="dot reading"></i>{t("quran.trackerReading")}: <strong>{toBn(selectedStats.reading)}</strong></span>
      {#if selectedStats.readingDays > 0}<span class="stat-note">{t("quran.trackerDaysSpent", { days: toBn(selectedStats.readingDays) })}</span>{/if}
    </div>
    <div class="selected-line">
      <span><i class="dot listening"></i>{t("quran.trackerListening")}: <strong>{toBn(selectedStats.listening)}</strong></span>
      {#if selectedStats.listeningDays > 0}<span class="stat-note">{t("quran.trackerDaysSpent", { days: toBn(selectedStats.listeningDays) })}</span>{/if}
    </div>
  </section>

  <section class="card stat-card">
    <span class="stat-label"><Award size={15} strokeWidth={1.75} />{t("quran.trackerLifetime")}</span>
    <div class="stat-total">{toBn(lifetime.total)} <small>{t("quran.trackerKhatms")}</small></div>
    <div class="stat-split">
      <span><i class="dot reading"></i>{t("quran.trackerReading")} <strong>{toBn(lifetime.reading)}</strong></span>
      <span><i class="dot listening"></i>{t("quran.trackerListening")} <strong>{toBn(lifetime.listening)}</strong></span>
    </div>
    {#if lifetime.firstAt}
      <div class="stat-note">
        {t("quran.trackerFirstAt", { date: formatDateBn(lifetime.firstAt.slice(0, 10)) })} · {t("quran.trackerLastAt", { date: formatDateBn(lifetime.lastAt?.slice(0, 10) ?? "") })}
      </div>
    {:else}
      <div class="stat-note">{t("quran.trackerNoDataHint")}</div>
    {/if}
  </section>
</div>

<style>
  .stats-3 {
    display: grid;
    grid-template-columns: repeat(3, minmax(0, 1fr));
    gap: 12px;
  }
  .stat-card {
    display: flex;
    flex-direction: column;
    gap: 8px;
  }
  .stat-label {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    font-size: var(--type-caption);
    font-weight: 600;
    color: var(--text-muted);
  }
  .stat-total {
    font-size: var(--type-h1);
    font-weight: 700;
    line-height: 1.25;
    color: var(--text);
    font-variant-numeric: tabular-nums;
  }
  .stat-total small {
    font-size: var(--type-caption);
    font-weight: 500;
    color: var(--text-muted);
  }
  .stat-split {
    display: flex;
    align-items: center;
    gap: 12px;
    flex-wrap: wrap;
    font-size: var(--type-caption);
    color: var(--text-muted);
  }
  .stat-split strong,
  .selected-line strong {
    color: var(--text);
    font-variant-numeric: tabular-nums;
  }
  .stat-note {
    font-size: var(--type-caption);
    color: var(--text-muted);
    line-height: 1.65;
  }
  .selected-line {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
    flex-wrap: wrap;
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
    .stats-3 {
      grid-template-columns: minmax(0, 1fr);
    }
  }
</style>
