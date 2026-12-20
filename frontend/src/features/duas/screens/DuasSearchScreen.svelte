<script lang="ts">
  import { onMount } from "svelte";
  import { ArrowUpRight, SearchX, TriangleAlert } from "lucide-svelte";
  import { searchDuas } from "../../../lib/api/duas";
  import { errorText } from "../../../lib/api/errors";
  import { t } from "../../../lib/i18n";
  import { toBn } from "../../../lib/i18n/format";
  import { app } from "../../../lib/stores/app.svelte";
  import SearchInput from "../../../lib/ui/forms/SearchInput.svelte";
  import Button from "../../../lib/ui/forms/Button.svelte";
  import PageHeader from "../../../lib/ui/layout/PageHeader.svelte";
  import Skeleton from "../../../lib/ui/layout/Skeleton.svelte";
  import EmptyState from "../../../lib/ui/layout/EmptyState.svelte";
  import type { Dua, DuaSearchResult } from "../types";

  let query = $state("");
  let items = $state<Dua[]>([]);
  let total = $state(0);
  let loading = $state(false);
  let error = $state("");
  let seq = 0;
  let timer: ReturnType<typeof setTimeout> | undefined;

  async function run(q: string): Promise<void> {
    const trimmed = q.trim();
    if (trimmed.length < 2) {
      items = [];
      total = 0;
      loading = false;
      return;
    }
    const mine = ++seq;
    loading = true;
    error = "";
    try {
      const res = (await searchDuas(trimmed, 30, 0)) as DuaSearchResult;
      if (mine !== seq) return;
      items = res.items ?? [];
      total = res.total ?? items.length;
    } catch (e) {
      if (mine !== seq) return;
      error = errorText(e);
    } finally {
      if (mine === seq) loading = false;
    }
  }

  $effect(() => {
    const q = query;
    if (timer) clearTimeout(timer);
    timer = setTimeout(() => void run(q), 280);
  });

  onMount(() => () => { if (timer) clearTimeout(timer); });
</script>

<div class="page">
  <PageHeader title={t("duas.search")} subtitle={t("duas.categories")} back={true} onback={() => app.goBack()} />
  <div class="stack">
    <SearchInput bind:value={query} placeholder={t("duas.searchPlaceholder")} ariaLabel={t("duas.search")} autofocus={true} />
    {#if loading && items.length === 0}
      <div class="stack">
        {#each Array(3) as _, i (i)}<div class="card"><Skeleton lines={3} /></div>{/each}
      </div>
    {:else if error}
      <div class="card empty">
        <TriangleAlert size={26} strokeWidth={1.75} />
        <p class="empty-title">{error}</p>
        <Button variant="secondary" onclick={() => void run(query)}>{t("common.retry")}</Button>
      </div>
    {:else if query.trim().length >= 2 && items.length === 0}
      <EmptyState title={t("duas.noResults")} text={t("duas.searchPlaceholder")}><SearchX size={26} strokeWidth={1.5} /></EmptyState>
    {:else if items.length > 0}
      <p class="hint" style="margin:0">{t("duas.results", { count: toBn(total) })}</p>
      <div class="stack">
        {#each items as d (d.id)}
          <button type="button" class="card card-hover res-card" onclick={() => app.navigate("duas.detail", { duaId: d.id })}>
            <div class="row-between" style="width:100%">
              <span class="res-title">{d.titleBn}</span>
              <span class="chip">{d.categoryTitleBn}</span>
            </div>
            <p class="res-ar clamp-2" lang="ar" dir="rtl">{d.textAr}</p>
            <p class="res-bn clamp-2">{d.meaningBn}</p>
            <span class="res-open">{t("duas.meaning")} <ArrowUpRight size={14} strokeWidth={2} /></span>
          </button>
        {/each}
      </div>
    {/if}
  </div>
</div>

<style>
  .res-card {
    display: flex;
    flex-direction: column;
    gap: 6px;
    width: 100%;
    text-align: start;
    color: var(--text);
    min-width: 0;
  }
  .res-title {
    font-weight: 600;
    font-size: var(--type-body);
  }
  .res-ar {
    margin: 0;
    font-family: var(--font-arabic);
    font-size: 1.25em;
    line-height: 2;
    text-align: right;
    color: var(--text);
  }
  .res-bn {
    margin: 0;
    font-size: var(--type-sm);
    line-height: 1.8;
    color: var(--text-muted);
  }
  .res-open {
    display: inline-flex;
    align-items: center;
    gap: 4px;
    font-size: var(--type-caption);
    font-weight: 600;
    color: var(--primary);
  }
</style>
