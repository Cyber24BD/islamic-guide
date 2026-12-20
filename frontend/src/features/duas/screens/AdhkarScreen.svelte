<script lang="ts">
  import { onMount } from "svelte";
  import { CircleCheck, TriangleAlert } from "lucide-svelte";
  import { getAdhkarProgress, getDailyAdhkar, toggleAdhkarItem } from "../../../lib/api/duas";
  import { errorText } from "../../../lib/api/errors";
  import { t } from "../../../lib/i18n";
  import { toBn } from "../../../lib/i18n/format";
  import { todayISO } from "../../../lib/utils/time";
  import { app } from "../../../lib/stores/app.svelte";
  import { hapticSuccess, hapticTick } from "../../../lib/platform/haptics";
  import Button from "../../../lib/ui/forms/Button.svelte";
  import PageHeader from "../../../lib/ui/layout/PageHeader.svelte";
  import Skeleton from "../../../lib/ui/layout/Skeleton.svelte";
  import ProgressRing from "../../../lib/ui/data/ProgressRing.svelte";
  import type { AdhkarProgress, Dua } from "../types";

  let items = $state<Dua[]>([]);
  let progress = $state<AdhkarProgress>({ date: todayISO(), done: 0, total: 0 });
  let loading = $state(true);
  let error = $state("");
  let pendingId = $state<number | null>(null);
  const date = todayISO();

  async function load(): Promise<void> {
    loading = true;
    error = "";
    try {
      const [list, prog] = await Promise.all([getDailyAdhkar(date), getAdhkarProgress(date)]);
      items = list as Dua[];
      progress = prog as AdhkarProgress;
    } catch (e) {
      error = errorText(e);
    } finally {
      loading = false;
    }
  }

  onMount(() => { void load(); });

  async function toggle(d: Dua): Promise<void> {
    if (pendingId !== null) return;
    pendingId = d.id;
    hapticTick();
    try {
      const completed = await toggleAdhkarItem(date, d.id);
      items = items.map((x) => (x.id === d.id ? { ...x, completed: Boolean(completed) } : x));
      progress = { ...progress, done: items.filter((x) => x.completed).length };
      if (items.every((x) => x.completed)) hapticSuccess();
    } catch (e) {
      error = "";
      void e;
    } finally {
      pendingId = null;
    }
  }

  const percent = $derived(progress.total > 0 ? (progress.done / progress.total) * 100 : 0);
  const allDone = $derived(progress.total > 0 && progress.done >= progress.total);
</script>

<div class="page narrow">
  <PageHeader title={t("duas.adhkar")} subtitle={t("duas.adhkarHint")} back={true} onback={() => app.goBack()} />

  {#if loading}
    <div class="stack">
      <div class="card"><Skeleton lines={3} /></div>
      <div class="card"><Skeleton lines={5} /></div>
    </div>
  {:else if error}
    <div class="card empty">
      <TriangleAlert size={26} strokeWidth={1.75} />
      <p class="empty-title">{error}</p>
      <Button variant="secondary" onclick={() => void load()}>{t("common.retry")}</Button>
    </div>
  {:else}
    <div class="stack-lg">
      <section class="card prog-card">
        <ProgressRing value={percent} size={78} stroke={8} tone={allDone ? "primary" : "accent"}>
          <CircleCheck size={22} strokeWidth={1.75} />
        </ProgressRing>
        <div class="grow">
          <h2 class="prog-title">{t("duas.progress")}</h2>
          <p class="hint" style="margin:2px 0 0">{t("duas.doneOf", { done: toBn(progress.done), total: toBn(progress.total) })}</p>
        </div>
        {#if allDone}<span class="badge badge-primary">{t("duas.adhkarDone")}</span>{/if}
      </section>

      <div class="stack">
        {#each items as d (d.id)}
          <article class="card adhkar-item {d.completed ? 'done' : ''}">
            <div class="row-between">
              <h3 class="ai-title">{d.titleBn}</h3>
              {#if d.repeatCount > 1}<span class="badge badge-accent">{t("duas.repeat", { count: toBn(d.repeatCount) })}</span>{/if}
            </div>
            <p class="ai-ar" lang="ar" dir="rtl">{d.textAr}</p>
            <p class="ai-bn">{d.meaningBn}</p>
            <div class="row-between ai-foot">
              <span class="hint truncate">{d.referenceBn}</span>
              <Button
                variant={d.completed ? "secondary" : "primary"}
                size="sm"
                disabled={pendingId === d.id}
                onclick={() => void toggle(d)}
              >
                <CircleCheck size={15} strokeWidth={1.75} />
                {d.completed ? t("duas.markUndone") : t("duas.markDone")}
              </Button>
            </div>
          </article>
        {/each}
      </div>
    </div>
  {/if}
</div>

<style>
  .narrow {
    max-width: 760px;
  }
  .prog-card {
    display: flex;
    align-items: center;
    gap: 14px;
    flex-wrap: wrap;
  }
  .prog-card :global(svg) {
    color: var(--primary);
  }
  .prog-title {
    margin: 0;
    font-size: var(--type-h3);
    font-weight: 700;
  }
  .adhkar-item {
    display: flex;
    flex-direction: column;
    gap: 8px;
    transition: border-color var(--transition-fast);
  }
  .adhkar-item.done {
    border-color: var(--primary);
  }
  .ai-title {
    margin: 0;
    font-size: var(--type-body);
    font-weight: 700;
  }
  .ai-ar {
    margin: 0;
    font-family: var(--font-arabic);
    font-size: 1.45em;
    line-height: 2.1;
    text-align: right;
    direction: rtl;
    color: var(--text);
  }
  .ai-bn {
    margin: 0;
    font-size: var(--type-sm);
    line-height: 1.9;
    color: var(--text-muted);
  }
  .ai-foot {
    padding-top: 9px;
    border-top: 1px solid var(--border);
    gap: 8px;
  }
  .ai-foot .hint {
    flex: 1;
    min-width: 0;
  }
</style>
