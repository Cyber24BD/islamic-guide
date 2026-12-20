<script lang="ts">
  import { t } from "../../../lib/i18n";
  import { formatClock } from "../../../lib/i18n/format";
  import type { DayTimes } from "../types";
  import { MAIN, OTHER, type MainKey, type PrayerStatus } from "../waqt";

  interface Props {
    times: DayTimes;
    statuses: Record<MainKey, PrayerStatus>;
    methodNameBn?: string;
  }

  let { times, statuses, methodNameBn = "" }: Props = $props();

  function statusLabel(st: PrayerStatus): string {
    if (st === "next") return t("prayer.statusNext");
    if (st === "done") return t("prayer.statusDone");
    return t("prayer.statusUpcoming");
  }
</script>

<section class="card today-card">
  <div class="row-between card-head">
    <h2 class="section-title" style="margin:0">{t("prayer.todayPrayers")}</h2>
    {#if methodNameBn}<span class="chip">{methodNameBn}</span>{/if}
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

<style>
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
</style>
