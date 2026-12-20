<script lang="ts">
  import { onMount } from "svelte";
  import { ChevronLeft, ChevronRight, TriangleAlert } from "lucide-svelte";
  import { getMonth } from "../../../lib/api/prayer";
  import { errorText } from "../../../lib/api/errors";
  import { t } from "../../../lib/i18n";
  import { BN_MONTHS, monthNameBn, toBn } from "../../../lib/i18n/format";
  import { todayISO } from "../../../lib/utils/time";
  import { app } from "../../../lib/stores/app.svelte";
  import Button from "../../../lib/ui/forms/Button.svelte";
  import PageHeader from "../../../lib/ui/layout/PageHeader.svelte";
  import Skeleton from "../../../lib/ui/layout/Skeleton.svelte";
  import type { DayTimes } from "../types";

  const now = new Date();
  let year = $state(now.getFullYear());
  let month = $state(now.getMonth() + 1);
  let days = $state<DayTimes[]>([]);
  let loading = $state(true);
  let error = $state("");
  const today = todayISO();

  void BN_MONTHS;

  async function load(y: number, m: number): Promise<void> {
    loading = true;
    error = "";
    try {
      days = (await getMonth(y, m)) as DayTimes[];
    } catch (e) {
      error = errorText(e);
      days = [];
    } finally {
      loading = false;
    }
  }

  function shift(delta: number): void {
    let m = month + delta;
    let y = year;
    if (m < 1) { m = 12; y -= 1; }
    if (m > 12) { m = 1; y += 1; }
    year = y;
    month = m;
    void load(y, m);
  }

  function isToday(d: DayTimes): boolean {
    return d.date === today;
  }

  function dayNum(date: string): string {
    return toBn(Number(date.slice(8, 10)));
  }

  function shortTime(hhmm: string): string {
    if (!hhmm) return "";
    return toBn(hhmm);
  }

  onMount(() => { void load(year, month); });
</script>

<div class="page">
  <PageHeader title={t("prayer.month")} subtitle={t("prayer.monthlyTimes", { month: monthNameBn(month), year: toBn(year) })} back={true} onback={() => app.goBack()} />

  <div class="card month-card">
    <div class="month-nav">
      <button type="button" class="icon-btn" aria-label={t("common.back")} onclick={() => shift(-1)}>
        <ChevronRight size={20} strokeWidth={1.75} />
      </button>
      <strong class="month-title">{monthNameBn(month)} {toBn(year)}</strong>
      <button type="button" class="icon-btn" aria-label={t("common.more")} onclick={() => shift(1)}>
        <ChevronLeft size={20} strokeWidth={1.75} />
      </button>
    </div>

    {#if loading}
      <div class="stack-sm">
        {#each Array(8) as _, i (i)}<Skeleton lines={1} height={20} />{/each}
      </div>
    {:else if error}
      <div class="empty">
        <TriangleAlert size={24} strokeWidth={1.75} />
        <p class="empty-title">{error}</p>
        <Button variant="secondary" onclick={() => void load(year, month)}>{t("common.retry")}</Button>
      </div>
    {:else}
      <div class="table-wrap">
        <table class="month-table">
          <thead>
            <tr>
              <th scope="col">{t("calendar.day")}</th>
              <th scope="col">{t("prayer.fajr")}</th>
              <th scope="col">{t("prayer.dhuhr")}</th>
              <th scope="col">{t("prayer.asr")}</th>
              <th scope="col">{t("prayer.maghrib")}</th>
              <th scope="col">{t("prayer.isha")}</th>
            </tr>
          </thead>
          <tbody>
            {#each days as d (d.date)}
              <tr class={isToday(d) ? "today" : ""}>
                <td class="day-cell">{dayNum(d.date)}</td>
                <td class="tabular">{shortTime(d.fajr)}</td>
                <td class="tabular">{shortTime(d.dhuhr)}</td>
                <td class="tabular">{shortTime(d.asr)}</td>
                <td class="tabular">{shortTime(d.maghrib)}</td>
                <td class="tabular">{shortTime(d.isha)}</td>
              </tr>
            {/each}
          </tbody>
        </table>
      </div>
    {/if}
  </div>
</div>

<style>
  .month-card {
    display: flex;
    flex-direction: column;
    gap: 12px;
  }
  .month-nav {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 10px;
  }
  .month-title {
    font-size: var(--type-h3);
    font-weight: 700;
  }
  .table-wrap {
    overflow-x: auto;
    margin: 0 -6px;
  }
  .month-table {
    width: 100%;
    border-collapse: collapse;
    min-width: 440px;
    font-size: var(--type-sm);
  }
  .month-table th {
    text-align: center;
    font-size: var(--type-caption);
    font-weight: 600;
    color: var(--text-muted);
    padding: 7px 6px;
    border-bottom: 1px solid var(--border);
  }
  .month-table td {
    text-align: center;
    padding: 8px 6px;
    border-bottom: 1px solid var(--border);
    color: var(--text);
  }
  .month-table tr:last-child td {
    border-bottom: 0;
  }
  .month-table tr.today td {
    background: var(--primary-soft);
    color: var(--primary);
    font-weight: 700;
  }
  .day-cell {
    font-weight: 700;
    width: 52px;
  }
</style>
