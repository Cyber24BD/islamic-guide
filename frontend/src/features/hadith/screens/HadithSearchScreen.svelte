<script lang="ts">
  import { onMount, untrack } from "svelte";
  import { SearchX, TriangleAlert } from "lucide-svelte";
  import { listCollections, searchHadith } from "../../../lib/api/hadith";
  import { errorText } from "../../../lib/api/errors";
  import { t } from "../../../lib/i18n";
  import { toBn } from "../../../lib/i18n/format";
  import { app } from "../../../lib/stores/app.svelte";
  import SearchInput from "../../../lib/ui/forms/SearchInput.svelte";
  import Button from "../../../lib/ui/forms/Button.svelte";
  import PageHeader from "../../../lib/ui/layout/PageHeader.svelte";
  import Skeleton from "../../../lib/ui/layout/Skeleton.svelte";
  import EmptyState from "../../../lib/ui/layout/EmptyState.svelte";
  import type { RouteParams } from "../../../lib/routing/types";
  import HadithCard from "../components/HadithCard.svelte";
  import type { SearchHit, SearchResult } from "../types";

  let { params = {} }: { params?: RouteParams } = $props();

  let query = $state(untrack(() => (typeof params.q === "string" ? params.q : "")));
  let hits = $state<SearchHit[]>([]);
  let total = $state(0);
  let loading = $state(false);
  let error = $state("");
  let seq = 0;
  let timer: ReturnType<typeof setTimeout> | undefined;

  const scope = $derived(typeof params.collectionId === "string" ? params.collectionId : "");
  let collectionFilter = $state(untrack(() => scope));
  let collections = $state<{ id: string; nameBn: string }[]>([]);

  async function run(q: string, append = false): Promise<void> {
    const trimmed = q.trim();
    if (trimmed.length < 2) {
      hits = [];
      total = 0;
      loading = false;
      return;
    }
    const mine = ++seq;
    loading = true;
    error = "";
    try {
      const res = (await searchHadith(trimmed, collectionFilter, 20, append ? hits.length : 0)) as SearchResult;
      if (mine !== seq) return;
      hits = append ? [...hits, ...(res.hits ?? [])] : (res.hits ?? []);
      total = res.total ?? hits.length;
    } catch (e) {
      if (mine !== seq) return;
      error = errorText(e);
    } finally {
      if (mine === seq) loading = false;
    }
  }

  $effect(() => {
    const q = query;
    const cf = collectionFilter;
    void cf;
    if (timer) clearTimeout(timer);
    timer = setTimeout(() => void run(q), 280);
  });

  onMount(() => {
    void listCollections().then((list) => {
      collections = (list as { id: string; nameBn: string }[]).map((c) => ({ id: c.id, nameBn: c.nameBn }));
    }).catch(() => undefined);
    return () => { if (timer) clearTimeout(timer); };
  });

  function open(h: { collectionId: string; hadithNumber: string }): void {
    app.navigate("hadith.reader", { collectionId: h.collectionId, number: h.hadithNumber });
  }

  const hasMore = $derived(hits.length < total);
</script>

<div class="page">
  <PageHeader title={t("hadith.search")} subtitle={t("hadith.collections")} back={true} onback={() => app.goBack()} />

  <div class="stack">
    <SearchInput bind:value={query} placeholder={t("hadith.searchPlaceholder")} ariaLabel={t("hadith.search")} autofocus={true} />

    <div class="row-wrap">
      <button type="button" class="chip filter-chip {collectionFilter === '' ? 'on' : ''}" onclick={() => (collectionFilter = "")}>{t("common.all")}</button>
      {#each collections as c (c.id)}
        <button type="button" class="chip filter-chip {collectionFilter === c.id ? 'on' : ''}" onclick={() => (collectionFilter = c.id)}>
          {c.nameBn}
        </button>
      {/each}
    </div>

    {#if query.trim().length > 0 && query.trim().length < 2}
      <p class="hint">{t("search.hint")}</p>
    {:else if loading && hits.length === 0}
      <div class="stack">
        {#each Array(3) as _, i (i)}<div class="card"><Skeleton lines={4} /></div>{/each}
      </div>
    {:else if error}
      <div class="card empty">
        <TriangleAlert size={26} strokeWidth={1.75} />
        <p class="empty-title">{error}</p>
        <Button variant="secondary" onclick={() => void run(query)}>{t("common.retry")}</Button>
      </div>
    {:else if query.trim().length >= 2 && hits.length === 0}
      <EmptyState title={t("hadith.noResults")} text={t("hadith.searchPlaceholder")}><SearchX size={26} strokeWidth={1.5} /></EmptyState>
    {:else if hits.length > 0}
      <p class="hint">{toBn(total)} {t("hadith.hadith")}</p>
      <div class="stack">
        {#each hits as h, i (`${h.collectionId}-${h.hadithNumber}-${i}`)}
          <HadithCard hadith={h} compact={true} onopen={() => open(h)} />
        {/each}
      </div>
      {#if hasMore}
        <Button variant="secondary" disabled={loading} onclick={() => void run(query, true)}>
          {loading ? t("common.loading") : t("hadith.loadMore")}
        </Button>
      {/if}
    {/if}
  </div>
</div>

<style>
  .filter-chip {
    min-height: 34px;
    padding: 0 12px;
    cursor: pointer;
  }
  .filter-chip.on {
    background: var(--primary-soft);
    border-color: var(--primary);
    color: var(--primary);
    font-weight: 600;
  }
</style>
