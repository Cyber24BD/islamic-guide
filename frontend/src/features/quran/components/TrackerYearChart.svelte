<script lang="ts">
  import { ChartColumn } from "lucide-svelte";
  import { t } from "../../../lib/i18n";
  import { monthNameBn, toBn } from "../../../lib/i18n/format";
  import type { MonthStats } from "../types";

  interface Props {
    months: MonthStats[];
    years: number[];
    selectedYear: number;
    selectedMonth: number;
    onselect: (year: number, month: number) => void;
  }

  let { months, years, selectedYear, selectedMonth, onselect }: Props = $props();

  const maxCount = $derived.by(() => {
    let max = 1;
    for (const m of months) max = Math.max(max, m.reading, m.listening);
    return max;
  });

  function barPct(value: number): string {
    if (value <= 0) return "0%";
    return `${Math.max(8, Math.round((value / maxCount) * 100))}%`;
  }
  function onYearChange(e: Event): void {
    onselect(Number((e.currentTarget as HTMLSelectElement).value), selectedMonth);
  }
  function monthAria(m: MonthStats): string {
    return `${monthNameBn(m.month)}: ${t("quran.trackerReading")} ${toBn(m.reading)}, ${t("quran.trackerListening")} ${toBn(m.listening)}`;
  }
</script>

<section class="card">
  <div class="card-head">
    <h2 class="card-title"><ChartColumn size={17} strokeWidth={1.75} />{t("quran.trackerYearView")} · {toBn(selectedYear)}</h2>
    <div class="chart-controls">
      <div class="legend">
        <span><i class="dot reading"></i>{t("quran.trackerReading")}</span>
        <span><i class="dot listening"></i>{t("quran.trackerListening")}</span>
      </div>
      <label class="sr-only" for="trk-year">{t("quran.trackerYearView")}</label>
      <select id="trk-year" class="select year-select" value={selectedYear} onchange={onYearChange}>
        {#each years as y (y)}<option value={y}>{toBn(y)}</option>{/each}
      </select>
    </div>
  </div>

  <div class="year-chart">
    {#each months as m (m.month)}
      <button
        type="button"
        class="month-col {selectedMonth === m.month ? 'selected' : ''}"
        aria-label={monthAria(m)}
        aria-pressed={selectedMonth === m.month}
        onclick={() => onselect(selectedYear, m.month)}
      >
        <span class="bar-total">{m.reading + m.listening > 0 ? toBn(m.reading + m.listening) : ""}</span>
        <span class="bars" aria-hidden="true">
          <span class="bar reading" style="height:{barPct(m.reading)}"></span>
          <span class="bar listening" style="height:{barPct(m.listening)}"></span>
        </span>
        <span class="month-label">{monthNameBn(m.month).slice(0, 3)}</span>
      </button>
    {/each}
  </div>
  <p class="chart-hint">{t("quran.trackerChartHint")}</p>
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
    display: inline-flex;
    align-items: center;
    gap: 7px;
    margin: 0;
    font-size: var(--type-h3);
    font-weight: 600;
  }
  .chart-controls {
    display: flex;
    align-items: center;
    gap: 10px;
    flex-wrap: wrap;
  }
  .legend {
    display: flex;
    align-items: center;
    gap: 10px;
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
  .year-select {
    width: auto;
    min-width: 96px;
    min-height: 36px;
    height: 36px;
    padding: 0 10px;
  }
  .year-chart {
    display: grid;
    grid-template-columns: repeat(12, minmax(0, 1fr));
    gap: 4px;
    align-items: end;
  }
  .month-col {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 4px;
    padding: 6px 2px;
    border: 1px solid transparent;
    border-radius: var(--radius-sm);
    background: transparent;
    color: var(--text-muted);
    transition: background var(--transition-fast), border-color var(--transition-fast);
  }
  .month-col:hover {
    background: var(--surface-muted);
  }
  .month-col.selected {
    background: var(--primary-soft);
    border-color: var(--primary);
    color: var(--primary);
  }
  .bar-total {
    min-height: 16px;
    font-size: 11px;
    font-weight: 700;
    font-variant-numeric: tabular-nums;
  }
  .bars {
    display: flex;
    align-items: flex-end;
    justify-content: center;
    gap: 3px;
    height: 84px;
    width: 100%;
  }
  .bar {
    display: block;
    width: 8px;
    border-radius: 4px 4px 2px 2px;
    transition: height var(--transition-med);
  }
  .bar.reading {
    background: var(--primary);
  }
  .bar.listening {
    background: var(--accent);
  }
  .month-label {
    font-size: 11px;
    font-weight: 600;
    white-space: nowrap;
  }
  .chart-hint {
    margin: 8px 0 0;
    font-size: var(--type-caption);
    color: var(--text-muted);
  }
  @media (max-width: 520px) {
    .year-chart {
      gap: 0;
    }
    .bar {
      width: 5px;
    }
    .month-label {
      font-size: 10px;
    }
  }
</style>
