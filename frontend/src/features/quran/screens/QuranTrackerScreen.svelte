<script lang="ts">
  import { onMount } from "svelte";
  import { Settings2, TriangleAlert } from "lucide-svelte";
  import { t } from "../../../lib/i18n";
  import { app } from "../../../lib/stores/app.svelte";
  import Button from "../../../lib/ui/forms/Button.svelte";
  import PageHeader from "../../../lib/ui/layout/PageHeader.svelte";
  import Skeleton from "../../../lib/ui/layout/Skeleton.svelte";
  import TrackerCycleCards from "../components/TrackerCycleCards.svelte";
  import TrackerMonthSummary from "../components/TrackerMonthSummary.svelte";
  import TrackerRecentList from "../components/TrackerRecentList.svelte";
  import TrackerSettingsSheet from "../components/TrackerSettingsSheet.svelte";
  import TrackerStatsGrid from "../components/TrackerStatsGrid.svelte";
  import TrackerYearChart from "../components/TrackerYearChart.svelte";
  import { tracker } from "../state/tracker.svelte";

  onMount(() => tracker.init());
  let settingsOpen = $state(false);
  const data = $derived(tracker.data);

  function selectPeriod(year: number, month: number): void {
    void tracker.setPeriod(year, month);
  }
</script>

<div class="page tracker-page">
  <PageHeader title={t("quran.trackerTitle")} subtitle={t("quran.trackerSubtitle")} back={true} onback={() => app.goBack()}>
    {#snippet actions()}
      <Button variant="secondary" size="sm" onclick={() => (settingsOpen = true)}>
        <Settings2 size={16} strokeWidth={1.75} />{t("quran.trackerSettingsOpen")}
      </Button>
    {/snippet}
  </PageHeader>

  {#if !data && tracker.loading}
    <div class="stack-lg">
      <div class="skeleton-grid">
        <div class="card"><Skeleton lines={4} height={16} /></div>
        <div class="card"><Skeleton lines={4} height={16} /></div>
      </div>
      <div class="card"><Skeleton lines={5} height={16} /></div>
    </div>
  {:else if !data && tracker.error}
    <div class="card empty">
      <TriangleAlert size={28} strokeWidth={1.75} />
      <p class="empty-title">{tracker.error}</p>
      <Button variant="secondary" onclick={() => void tracker.load(0, 0)}>{t("common.retry")}</Button>
    </div>
  {:else if data}
    <div class="stack-lg">
      <TrackerCycleCards current={data.current} />
      <TrackerMonthSummary thisMonth={data.thisMonth} previousMonth={data.previousMonth} settings={data.settings} />
      <TrackerStatsGrid
        thisYear={data.thisYear}
        previousYear={data.previousYear}
        selectedStats={data.selectedStats}
        lifetime={data.lifetime}
      />
      <TrackerYearChart
        months={data.months}
        years={data.years}
        selectedYear={data.selectedYear}
        selectedMonth={data.selectedMonth}
        onselect={selectPeriod}
      />
      <TrackerRecentList recent={data.recent} />
    </div>
  {/if}
</div>

<TrackerSettingsSheet open={settingsOpen} onclose={() => (settingsOpen = false)} />

<style>
  .tracker-page {
    max-width: 980px;
  }
  .skeleton-grid {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 12px;
  }
  @media (max-width: 799px) {
    .skeleton-grid {
      grid-template-columns: minmax(0, 1fr);
    }
  }
</style>
