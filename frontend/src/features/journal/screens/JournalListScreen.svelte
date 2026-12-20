<script lang="ts">
  import { onMount } from "svelte";
  import { ChevronRight, NotebookPen, Plus, SearchX, Tag, TriangleAlert } from "lucide-svelte";
  import { journalTags, listJournal, searchJournal } from "../../../lib/api/journal";
  import { errorText } from "../../../lib/api/errors";
  import { t } from "../../../lib/i18n";
  import { toBn, formatDateBn, relativeBn } from "../../../lib/i18n/format";
  import { app } from "../../../lib/stores/app.svelte";
  import Button from "../../../lib/ui/forms/Button.svelte";
  import SearchInput from "../../../lib/ui/forms/SearchInput.svelte";
  import PageHeader from "../../../lib/ui/layout/PageHeader.svelte";
  import Skeleton from "../../../lib/ui/layout/Skeleton.svelte";
  import EmptyState from "../../../lib/ui/layout/EmptyState.svelte";
  import type { JournalPage, JournalSearchResult, JournalSummary, JournalTag } from "../types";

  let page = $state<JournalPage | null>(null);
  let items = $state<JournalSummary[]>([]);
  let total = $state(0);
  let tags = $state<JournalTag[]>([]);
  let activeTag = $state("");
  let query = $state("");
  let loading = $state(true);
  let loadingMore = $state(false);
  let error = $state("");
  let seq = 0;
  let timer: ReturnType<typeof setTimeout> | undefined;

  async function loadFirst(): Promise<void> {
    loading = true;
    error = "";
    const mine = ++seq;
    try {
      if (query.trim().length >= 2) {
        const res = (await searchJournal(query.trim(), 40, 0)) as JournalSearchResult;
        if (mine !== seq) return;
        items = res.items ?? [];
        total = res.total ?? items.length;
        page = null;
      } else {
        const res = (await listJournal({ tag: activeTag, page: 1, pageSize: 20 })) as JournalPage;
        if (mine !== seq) return;
        page = res;
        items = res.items ?? [];
        total = res.total ?? items.length;
      }
    } catch (e) {
      if (mine !== seq) return;
      error = errorText(e);
    } finally {
      if (mine === seq) loading = false;
    }
  }

  async function loadMore(): Promise<void> {
    if (!page || loadingMore) return;
    loadingMore = true;
    try {
      const next = (await listJournal({ tag: activeTag, page: page.page + 1, pageSize: page.pageSize })) as JournalPage;
      page = next;
      items = [...items, ...(next.items ?? [])];
    } catch (e) {
      error = errorText(e);
    } finally {
      loadingMore = false;
    }
  }

  async function loadTags(): Promise<void> {
    try {
      tags = (await journalTags()) as JournalTag[];
    } catch {
      /* tags are optional */
    }
  }

  onMount(() => {
    void loadFirst();
    void loadTags();
    return () => {
      if (timer) clearTimeout(timer);
    };
  });

  $effect(() => {
    const q = query;
    const tg = activeTag;
    if (timer) clearTimeout(timer);
    timer = setTimeout(() => {
      void q;
      void tg;
      void loadFirst();
    }, 260);
  });

  function pickTag(name: string): void {
    activeTag = activeTag === name ? "" : name;
  }

  const hasMore = $derived(!!page && items.length < total);
</script>

<div class="page">
  <PageHeader title={t("nav.journal")} subtitle={t("journal.count", { count: toBn(total) })}>
    {#snippet actions()}
      <Button size="sm" onclick={() => app.navigate("journal.editor", { id: 0 })}>
        <Plus size={15} strokeWidth={2} />{t("journal.newEntry")}
      </Button>
    {/snippet}
  </PageHeader>

  <div class="stack">
    <SearchInput bind:value={query} placeholder={t("journal.searchPlaceholder")} ariaLabel={t("journal.search")} />
    {#if tags.length > 0}
      <div class="row-wrap tag-row">
        <button type="button" class="chip tag-chip {activeTag === '' ? 'on' : ''}" onclick={() => (activeTag = "")}>
          {t("journal.allTags")}
        </button>
        {#each tags as tg (tg.name)}
          <button type="button" class="chip tag-chip {activeTag === tg.name ? 'on' : ''}" onclick={() => pickTag(tg.name)}>
            <Tag size={12} strokeWidth={1.75} />{tg.name} · {toBn(tg.count ?? 0)}
          </button>
        {/each}
      </div>
    {/if}

    {#if loading}
      <div class="stack">
        {#each Array(3) as _, i (i)}<div class="card"><Skeleton lines={3} /></div>{/each}
      </div>
    {:else if error}
      <div class="card empty">
        <TriangleAlert size={26} strokeWidth={1.75} />
        <p class="empty-title">{error}</p>
        <Button variant="secondary" onclick={() => void loadFirst()}>{t("common.retry")}</Button>
      </div>
    {:else if items.length === 0}
      <EmptyState
        title={query.trim().length >= 2 ? t("journal.noResults") : t("journal.noEntries")}
        text={t("journal.writePlaceholder")}
      >
        {#if query.trim().length >= 2}<SearchX size={26} strokeWidth={1.5} />{:else}<NotebookPen size={26} strokeWidth={1.5} />{/if}
        <Button onclick={() => app.navigate("journal.editor", { id: 0 })}>
          <Plus size={16} strokeWidth={2} />{t("journal.quickNew")}
        </Button>
      </EmptyState>
    {:else}
      <div class="stack-sm">
        {#each items as e (e.id)}
          <button type="button" class="card card-hover j-card" onclick={() => app.navigate("journal.editor", { id: e.id })}>
            <div class="row-between j-head">
              <span class="j-title">{e.title || t("journal.untitled")}</span>
              <ChevronRight size={17} strokeWidth={1.75} class="j-arrow" />
            </div>
            {#if e.excerpt}<p class="j-excerpt clamp-2">{e.excerpt}</p>{/if}
            <div class="row-wrap j-foot">
              <span class="j-date">{formatDateBn(e.entryDate)}</span>
              <span class="hint">· {relativeBn(e.updatedAt)}</span>
              {#each e.tags as tg (tg.id)}
                <span class="badge badge-primary"><Tag size={11} strokeWidth={2} />{tg.name}</span>
              {/each}
            </div>
          </button>
        {/each}
      </div>
      {#if hasMore}
        <div class="row" style="justify-content:center">
          <Button variant="secondary" disabled={loadingMore} onclick={() => void loadMore()}>
            {loadingMore ? t("common.loading") : t("common.seeAll")}
          </Button>
        </div>
      {/if}
    {/if}
  </div>
</div>

<style>
  .tag-row {
    gap: 6px;
  }
  .tag-chip {
    display: inline-flex;
    align-items: center;
    gap: 5px;
    min-height: 34px;
    padding: 0 11px;
    cursor: pointer;
  }
  .tag-chip.on {
    background: var(--primary-soft);
    border-color: var(--primary);
    color: var(--primary);
  }
  .j-card {
    display: flex;
    flex-direction: column;
    gap: 8px;
    width: 100%;
    padding: 16px 18px;
    text-align: start;
    color: var(--text);
    min-width: 0;
  }
  .j-head {
    width: 100%;
    gap: 8px;
    align-items: flex-start;
  }
  .j-title {
    font-size: var(--type-h3);
    font-weight: 700;
    line-height: 1.5;
  }
  :global(.j-arrow) {
    color: var(--text-muted);
    flex-shrink: 0;
  }
  .j-excerpt {
    margin: 0;
    font-size: var(--type-sm);
    line-height: 1.85;
    color: var(--text-muted);
  }
  .j-foot {
    gap: 6px;
    align-items: center;
  }
  .j-date {
    font-size: var(--type-caption);
    font-weight: 600;
    color: var(--primary);
  }
</style>
