<script lang="ts">
  import { onMount } from "svelte";
  import { ChevronRight, Layers, Search, TriangleAlert } from "lucide-svelte";
  import { listBooks, listHadiths } from "../../../lib/api/hadith";
  import { errorText } from "../../../lib/api/errors";
  import { t } from "../../../lib/i18n";
  import { toBn } from "../../../lib/i18n/format";
  import { app } from "../../../lib/stores/app.svelte";
  import Button from "../../../lib/ui/forms/Button.svelte";
  import PageHeader from "../../../lib/ui/layout/PageHeader.svelte";
  import Skeleton from "../../../lib/ui/layout/Skeleton.svelte";
  import EmptyState from "../../../lib/ui/layout/EmptyState.svelte";
  import type { RouteParams } from "../../../lib/routing/types";
  import HadithCard from "../components/HadithCard.svelte";
  import type { Book, Hadith, HadithPage } from "../types";

  let { params = {} }: { params?: RouteParams } = $props();
  const collectionId = $derived(String(params.collectionId ?? "bukhari"));

  let books = $state<Book[]>([]);
  let loading = $state(true);
  let error = $state("");
  let selectedBook = $state(0);
  let hadiths = $state<Hadith[]>([]);
  let total = $state(0);
  let page = $state(1);
  let listLoading = $state(false);
  let listError = $state("");

  async function load(): Promise<void> {
    loading = true;
    error = "";
    try {
      books = (await listBooks(collectionId)) as Book[];
      if (books.length > 0) await selectBook(books[0].bookNumber);
    } catch (e) {
      error = errorText(e);
    } finally {
      loading = false;
    }
  }

  async function selectBook(bookNumber: number): Promise<void> {
    selectedBook = bookNumber;
    page = 1;
    hadiths = [];
    await loadPage(bookNumber, 1, false);
  }

  async function loadPage(bookNumber: number, p: number, append: boolean): Promise<void> {
    listLoading = true;
    listError = "";
    try {
      const res = (await listHadiths(collectionId, bookNumber, p, 10)) as HadithPage;
      hadiths = append ? [...hadiths, ...(res.items ?? [])] : (res.items ?? []);
      total = res.total ?? hadiths.length;
      page = p;
    } catch (e) {
      listError = errorText(e);
    } finally {
      listLoading = false;
    }
  }

  onMount(() => { void load(); });

  function openHadith(h: Hadith): void {
    app.navigate("hadith.reader", { collectionId: h.collectionId, number: h.hadithNumber });
  }

  const hasMore = $derived(hadiths.length < total);
</script>

<div class="page">
  <PageHeader title={t("hadith.books")} subtitle={t("hadith.inCollection")} back={true} onback={() => app.goBack()}>
    {#snippet actions()}
      <button type="button" class="icon-btn" aria-label={t("hadith.searchInCollection")} title={t("hadith.searchInCollection")} onclick={() => app.navigate("hadith.search", { collectionId })}>
        <Search size={20} strokeWidth={1.75} />
      </button>
    {/snippet}
  </PageHeader>

  {#if loading}
    <div class="stack">
      {#each Array(4) as _, i (i)}<div class="card"><Skeleton lines={2} /></div>{/each}
    </div>
  {:else if error}
    <div class="card empty">
      <TriangleAlert size={26} strokeWidth={1.75} />
      <p class="empty-title">{error}</p>
      <Button variant="secondary" onclick={() => void load()}>{t("common.retry")}</Button>
    </div>
  {:else if books.length === 0}
    <EmptyState title={t("hadith.noBooks")} text={t("hadith.collections")}><Layers size={26} strokeWidth={1.5} /></EmptyState>
  {:else}
    <div class="books-layout">
      <aside class="books-side">
        <h2 class="section-title">{t("hadith.books")}</h2>
        <div class="book-list">
          {#each books as b (b.bookNumber)}
            <button type="button" class="book-row {selectedBook === b.bookNumber ? 'active' : ''}" onclick={() => void selectBook(b.bookNumber)}>
              <span class="book-num">{toBn(b.bookNumber)}</span>
              <span class="book-body">
                <span class="book-name">{b.nameBn}</span>
                <span class="book-count">{toBn(b.hadithCount)} {t("hadith.hadith")}</span>
              </span>
              <ChevronRight size={16} strokeWidth={1.75} class="book-arrow" />
            </button>
          {/each}
        </div>
      </aside>

      <section class="books-main">
        {#if listError}
          <div class="card empty">
            <TriangleAlert size={24} strokeWidth={1.75} />
            <p class="empty-title">{listError}</p>
            <Button variant="secondary" onclick={() => void loadPage(selectedBook, 1, false)}>{t("common.retry")}</Button>
          </div>
        {:else if listLoading && hadiths.length === 0}
          <div class="stack">
            {#each Array(3) as _, i (i)}<div class="card"><Skeleton lines={4} /></div>{/each}
          </div>
        {:else if hadiths.length === 0}
          <EmptyState title={t("hadith.noBooks")} text={t("hadith.allBooks")} />
        {:else}
          <p class="hint list-count">{toBn(hadiths.length)} / {toBn(total)} {t("hadith.hadith")}</p>
          <div class="stack">
            {#each hadiths as h (`${h.collectionId}-${h.hadithNumber}`)}
              <HadithCard hadith={h} compact={true} onopen={() => openHadith(h)} />
            {/each}
          </div>
          {#if hasMore}
            <div class="load-more">
              <Button variant="secondary" disabled={listLoading} onclick={() => void loadPage(selectedBook, page + 1, true)}>
                {listLoading ? t("common.loading") : t("hadith.loadMore")}
              </Button>
            </div>
          {/if}
        {/if}
      </section>
    </div>
  {/if}
</div>

<style>
  .books-layout {
    display: grid;
    grid-template-columns: 280px minmax(0, 1fr);
    gap: 20px;
    align-items: start;
  }
  .book-list {
    display: flex;
    flex-direction: column;
    gap: 4px;
  }
  .book-row {
    display: flex;
    align-items: center;
    gap: 9px;
    width: 100%;
    padding: 9px 10px;
    border-radius: var(--radius-md);
    border: 1px solid transparent;
    background: transparent;
    color: var(--text);
    text-align: start;
    transition: background var(--transition-fast), border-color var(--transition-fast);
  }
  .book-row:hover {
    background: var(--surface-muted);
  }
  .book-row.active {
    background: var(--primary-soft);
    border-color: var(--primary);
  }
  .book-num {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 28px;
    height: 28px;
    flex-shrink: 0;
    border-radius: 9px;
    background: var(--accent-soft);
    color: var(--accent-foreground);
    font-size: var(--type-caption);
    font-weight: 700;
  }
  .book-body {
    display: flex;
    flex-direction: column;
    min-width: 0;
    flex: 1;
  }
  .book-name {
    font-size: var(--type-sm);
    font-weight: 600;
    line-height: 1.5;
  }
  .book-count {
    font-size: 11px;
    color: var(--text-muted);
  }
  :global(.book-arrow) {
    color: var(--text-muted);
    flex-shrink: 0;
  }
  .book-row.active :global(.book-arrow) {
    color: var(--primary);
  }
  .list-count {
    margin: 0 0 8px;
  }
  .load-more {
    display: flex;
    justify-content: center;
    margin-top: 12px;
  }
  @media (max-width: 899px) {
    .books-layout {
      grid-template-columns: minmax(0, 1fr);
      gap: 14px;
    }
    .book-list {
      flex-direction: row;
      overflow-x: auto;
      padding-bottom: 4px;
    }
    .book-row {
      flex-shrink: 0;
      width: auto;
      max-width: 220px;
      border-color: var(--border);
      background: var(--surface);
    }
  }
</style>
