<script lang="ts">
  import { onMount, untrack } from "svelte";
  import { ArrowUpRight, SearchX, TriangleAlert } from "lucide-svelte";
  import { getLastRead, listTranslations, searchQuran } from "../../../lib/api/quran";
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
  import type { LastRead, SearchHit, SearchResult } from "../types";
  import { reader } from "../state/reader.svelte";

  let { params = {} }: { params?: RouteParams } = $props();

  let query = $state(untrack(() => (typeof params.q === "string" ? params.q : "")));
  let hits = $state<SearchHit[]>([]);
  let total = $state(0);
  let loading = $state(false);
  let error = $state("");
  let lastRead = $state<LastRead | null>(null);
  let translationId = $state("");
  let seq = 0;
  let timer: ReturnType<typeof setTimeout> | undefined;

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
      const res = (await searchQuran(trimmed, translationId || reader.translationId, 30, append ? hits.length : 0)) as SearchResult;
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

  function onInput(q: string): void {
    if (timer) clearTimeout(timer);
    timer = setTimeout(() => void run(q), 280);
  }

  $effect(() => {
    onInput(query);
  });

  onMount(() => {
    reader.init();
    void listTranslations().then((list) => {
      const arr = list as { id: string; isDefault: boolean }[];
      if (!translationId && arr.length > 0) translationId = arr.find((x) => x.isDefault)?.id ?? arr[0].id;
    }).catch(() => undefined);
    void getLastRead().then((lr) => {
      if (lr && (lr as LastRead).exists) lastRead = lr as LastRead;
    }).catch(() => undefined);
    return () => { if (timer) clearTimeout(timer); };
  });

  function openHit(h: SearchHit): void {
    app.navigate("quran.surah", { surah: h.surahId, ayah: h.ayah });
  }

  const hasMore = $derived(hits.length < total);
</script>

<div class="page">
  <PageHeader title={t("quran.search")} subtitle={t("quran.searchInQuran")} back={true} onback={() => app.goBack()} />

  <div class="stack">
    <SearchInput bind:value={query} placeholder={t("quran.searchPlaceholder")} ariaLabel={t("quran.search")} autofocus={true} />

    {#if lastRead}
      <button type="button" class="card last-chip" onclick={() => lastRead && app.navigate("quran.surah", { surah: lastRead.surahId, ayah: lastRead.ayah })}>
        <span class="icon-box"><ArrowUpRight size={17} strokeWidth={1.75} /></span>
        <span class="grow">
          <span class="hint">{t("quran.lastRead")}</span>
          <span class="last-title">{lastRead.surahNameBn} · {t("quran.ayah")} {toBn(lastRead.ayah)}</span>
        </span>
      </button>
    {/if}

    {#if query.trim().length > 0 && query.trim().length < 2}
      <p class="hint">{t("search.hint")}</p>
    {:else if loading && hits.length === 0}
      <div class="stack">
        {#each Array(3) as _, i (i)}<div class="card"><Skeleton lines={3} height={14} /></div>{/each}
      </div>
    {:else if error}
      <div class="card empty">
        <TriangleAlert size={26} strokeWidth={1.75} />
        <p class="empty-title">{error}</p>
        <Button variant="secondary" onclick={() => void run(query)}>{t("common.retry")}</Button>
      </div>
    {:else if query.trim().length >= 2 && hits.length === 0}
      <EmptyState title={t("quran.noResults")} text={t("quran.searchPlaceholder")}>
        <SearchX size={0} />
      </EmptyState>
    {:else if hits.length > 0}
      <p class="hint result-count">{t("quran.results", { count: toBn(total) })}</p>
      <div class="stack">
        {#each hits as h, i (`${h.surahId}-${h.ayah}-${i}`)}
          <button type="button" class="card hit" onclick={() => openHit(h)}>
            <span class="row-between hit-head">
              <span class="badge badge-primary">{h.surahNameBn} · {t("quran.ayah")} {toBn(h.ayah)}</span>
            </span>
            <span class="hit-ar" lang="ar" dir="rtl">{h.textAr}</span>
            <span class="hit-bn clamp-3">{h.snippet || h.textBn}</span>
            <span class="hit-open">{t("quran.openTafsir")} <ArrowUpRight size={14} strokeWidth={2} /></span>
          </button>
        {/each}
      </div>
      {#if hasMore}
        <Button variant="secondary" disabled={loading} onclick={() => void run(query, true)}>
          {loading ? t("common.loading") : t("quran.loadMore")}
        </Button>
      {/if}
    {/if}
  </div>
</div>

<style>
  .last-chip {
    display: flex;
    align-items: center;
    gap: 10px;
    width: 100%;
    text-align: start;
    color: var(--text);
    padding: 11px 13px;
  }
  .last-chip:hover {
    border-color: var(--primary);
  }
  .last-title {
    display: block;
    font-weight: 600;
    font-size: var(--type-sm);
  }
  .result-count {
    margin: 0;
  }
  .hit {
    display: flex;
    flex-direction: column;
    gap: 8px;
    width: 100%;
    text-align: start;
    color: var(--text);
    cursor: pointer;
  }
  .hit:hover {
    border-color: var(--primary);
  }
  .hit-head {
    width: 100%;
  }
  .hit-ar {
    font-family: var(--font-arabic);
    font-size: 1.3em;
    line-height: 2;
    text-align: right;
    color: var(--text);
  }
  .hit-bn {
    font-size: var(--type-sm);
    color: var(--text-muted);
    line-height: 1.85;
  }
  .hit-open {
    display: inline-flex;
    align-items: center;
    gap: 4px;
    font-size: var(--type-caption);
    font-weight: 600;
    color: var(--primary);
  }
</style>
