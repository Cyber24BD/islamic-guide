<script lang="ts">
  import { onMount } from "svelte";
  import { TriangleAlert } from "lucide-svelte";
  import { homeDashboard } from "../../../lib/api/home";
  import { onEvent } from "../../../lib/api/events";
  import { errorText } from "../../../lib/api/errors";
  import { t } from "../../../lib/i18n";
  import Button from "../../../lib/ui/forms/Button.svelte";
  import Skeleton from "../../../lib/ui/layout/Skeleton.svelte";
  import GreetingHeader from "../components/GreetingHeader.svelte";
  import PrayerCountdownCard from "../components/PrayerCountdownCard.svelte";
  import AskAIBox from "../components/AskAIBox.svelte";
  import HomeDailyCards from "../components/HomeDailyCards.svelte";
  import ContinueReadingCard from "../components/ContinueReadingCard.svelte";
  import IbadahSummaryCard from "../components/IbadahSummaryCard.svelte";
  import QuickActions from "../components/QuickActions.svelte";
  import type { Dashboard } from "../types";

  let data = $state<Dashboard | null>(null);
  let error = $state("");
  let loading = $state(true);

  async function load(): Promise<void> {
    try {
      data = (await homeDashboard()) as Dashboard;
      error = "";
    } catch (e) {
      error = errorText(e);
    } finally {
      loading = false;
    }
  }

  onMount(() => {
    void load();
    const offs = [
      onEvent("islamic-guide:changed", () => void load()),
      onEvent("reminder:fired", () => void load()),
    ];
    return () => offs.forEach((off) => off());
  });
</script>

<div class="page-wide home">
  {#if loading && !data}
    <div class="stack-lg">
      <Skeleton lines={3} height={20} />
      <div class="card"><Skeleton lines={5} height={16} /></div>
      <div class="grid-2">
        <div class="card"><Skeleton lines={4} /></div>
        <div class="card"><Skeleton lines={4} /></div>
      </div>
    </div>
  {:else if error && !data}
    <div class="card empty">
      <TriangleAlert size={28} strokeWidth={1.75} />
      <p class="empty-title">{error}</p>
      <Button variant="secondary" onclick={() => { loading = true; void load(); }}>{t("common.retry")}</Button>
    </div>
  {:else if data}
    <GreetingHeader {data} />

    {#if data.warnings && data.warnings.length > 0}
      <div class="warn-bar" role="status">
        <TriangleAlert size={17} strokeWidth={1.75} />
        <div class="stack-sm" style="gap:2px">
          <strong>{t("home.warningTitle")}</strong>
          {#each data.warnings as w, i (i)}<span>{w}</span>{/each}
        </div>
      </div>
    {/if}

    <div class="home-grid">
      <div class="home-main stack-lg">
        {#if data.prayer}
          <PrayerCountdownCard prayer={data.prayer} onrefresh={() => void load()} />
        {/if}
        <AskAIBox />
        {#if data.daily}
          <HomeDailyCards daily={data.daily} />
        {/if}
      </div>

      <aside class="home-side stack-lg">
        <ContinueReadingCard lastRead={data.lastRead} />
        <IbadahSummaryCard summary={data.worship} />
        <QuickActions />
      </aside>
    </div>
  {/if}
</div>

<style>
  .home-grid {
    display: grid;
    grid-template-columns: minmax(0, 1.55fr) minmax(0, 1fr);
    gap: 20px;
    align-items: start;
  }
  .home-main,
  .home-side {
    min-width: 0;
  }
  .warn-bar {
    display: flex;
    align-items: flex-start;
    gap: 10px;
    margin-bottom: 16px;
    padding: 12px 14px;
    border-radius: var(--radius-md);
    border: 1px solid var(--border);
    background: var(--accent-soft);
    color: var(--accent-foreground);
    font-size: var(--type-sm);
  }
  .warn-bar :global(svg) {
    flex-shrink: 0;
    margin-top: 3px;
  }
  @media (max-width: 1099px) {
    .home-grid {
      grid-template-columns: minmax(0, 1fr);
    }
  }
</style>
