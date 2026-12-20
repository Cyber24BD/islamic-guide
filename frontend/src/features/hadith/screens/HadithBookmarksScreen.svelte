<script lang="ts">
  import { onMount } from "svelte";
  import { Bookmark, ChevronRight, StickyNote, Trash2, TriangleAlert } from "lucide-svelte";
  import { deleteHadithBookmark, listHadithBookmarks } from "../../../lib/api/hadith";
  import { errorText } from "../../../lib/api/errors";
  import { t } from "../../../lib/i18n";
  import { toBn, formatDateBn } from "../../../lib/i18n/format";
  import { app } from "../../../lib/stores/app.svelte";
  import { notify } from "../../../lib/stores/notifications.svelte";
  import Button from "../../../lib/ui/forms/Button.svelte";
  import PageHeader from "../../../lib/ui/layout/PageHeader.svelte";
  import Skeleton from "../../../lib/ui/layout/Skeleton.svelte";
  import EmptyState from "../../../lib/ui/layout/EmptyState.svelte";
  import ConfirmDialog from "../../../lib/ui/overlay/ConfirmDialog.svelte";
  import { excerptText, segmentScripts } from "../format";
  import type { Bookmark as HadithBookmark } from "../types";

  let bookmarks = $state<HadithBookmark[]>([]);
  let loading = $state(true);
  let error = $state("");
  let pending = $state<HadithBookmark | null>(null);
  let busy = $state(false);

  async function load(): Promise<void> {
    loading = true;
    error = "";
    try {
      bookmarks = (await listHadithBookmarks()) as HadithBookmark[];
    } catch (e) {
      error = errorText(e);
    } finally {
      loading = false;
    }
  }

  onMount(() => { void load(); });

  function open(b: HadithBookmark): void {
    app.navigate("hadith.reader", { collectionId: b.collectionId, number: b.hadithNumber });
  }

  async function confirmDelete(): Promise<void> {
    if (!pending) return;
    busy = true;
    try {
      await deleteHadithBookmark(pending.id);
      bookmarks = bookmarks.filter((b) => b.id !== pending?.id);
      notify.toast(t("hadith.bookmarkRemove"), "info");
      pending = null;
    } catch (e) {
      notify.toast(errorText(e), "danger");
    } finally {
      busy = false;
    }
  }
</script>

<div class="page">
  <PageHeader title={t("hadith.bookmarks")} subtitle={`${toBn(bookmarks.length)} ${t("hadith.hadith")}`} back={true} onback={() => app.goBack()} />

  {#if loading}
    <div class="stack">
      {#each Array(3) as _, i (i)}<div class="card"><Skeleton lines={4} /></div>{/each}
    </div>
  {:else if error}
    <div class="card empty">
      <TriangleAlert size={26} strokeWidth={1.75} />
      <p class="empty-title">{error}</p>
      <Button variant="secondary" onclick={() => void load()}>{t("common.retry")}</Button>
    </div>
  {:else if bookmarks.length === 0}
    <EmptyState title={t("hadith.noBookmarks")} text={t("hadith.bookmarks")}>
      <Bookmark size={26} strokeWidth={1.5} />
    </EmptyState>
  {:else}
    <div class="stack">
      {#each bookmarks as b (b.id)}
        <article class="card hb-card">
          <header class="row-between hb-head">
            <button type="button" class="hb-ref" onclick={() => open(b)}>
              <span class="hb-coll">{b.collectionName}</span>
              <span class="hb-num">{t("hadith.hadithNumber", { number: toBn(b.hadithNumber) })}</span>
            </button>
            <button type="button" class="icon-btn hb-del" aria-label={t("hadith.bookmarkRemove")} title={t("hadith.bookmarkRemove")} onclick={() => (pending = b)}>
              <Trash2 size={17} strokeWidth={1.75} />
            </button>
          </header>
          {#if b.bookNameBn}<span class="hb-book">{b.bookNameBn}</span>{/if}
          <div class="hb-text">
            {#if b.textAr}<p class="hb-ar" lang="ar" dir="rtl">{excerptText(b.textAr, "ar", 190)}</p>{/if}
            {#if b.textBn}
              <p class="hb-bn">
                {#each segmentScripts(excerptText(b.textBn, "bn", 230)) as seg, i (i)}
                  {#if seg.arabic}<span class="hb-inline-ar" lang="ar" dir="rtl">{seg.text}</span>{:else}{seg.text}{/if}
                {/each}
              </p>
            {/if}
          </div>
          {#if b.note}
            <div class="hb-note"><StickyNote size={14} strokeWidth={1.75} /><span>{b.note}</span></div>
          {/if}
          <footer class="hb-foot">
            {#if b.reference}<span class="hb-ref-chip">{b.reference}</span>{/if}
            <span class="hb-date">{formatDateBn(b.createdAt)}</span>
            <button type="button" class="link-btn hb-open" onclick={() => open(b)}>
              {t("hadith.readHadith")}<ChevronRight size={15} strokeWidth={2} />
            </button>
          </footer>
        </article>
      {/each}
    </div>
  {/if}

  <ConfirmDialog
    open={pending !== null}
    title={t("hadith.bookmarkRemove")}
    message={t("common.deleteConfirm")}
    confirmLabel={t("common.delete")}
    cancelLabel={t("common.cancel")}
    danger={true}
    {busy}
    onconfirm={() => void confirmDelete()}
    onclose={() => (pending = null)}
  />
</div>

<style>
  .hb-card {
    display: flex;
    flex-direction: column;
    gap: 9px;
    border-inline-start: 3px solid var(--accent-soft);
  }
  .hb-card:hover {
    border-inline-start-color: var(--primary);
  }
  .hb-head {
    align-items: flex-start;
  }
  .hb-ref {
    display: flex;
    align-items: center;
    gap: 6px;
    flex-wrap: wrap;
    padding: 0;
    border: 0;
    background: transparent;
    text-align: start;
  }
  .hb-coll {
    font-size: var(--type-caption);
    font-weight: 700;
    color: var(--primary);
  }
  .hb-num {
    font-size: var(--type-caption);
    font-weight: 600;
    color: var(--text-muted);
  }
  .hb-del {
    width: 34px;
    height: 34px;
    color: var(--text-muted);
  }
  .hb-del:hover {
    color: var(--danger);
  }
  .hb-book {
    align-self: flex-start;
    padding: 3px 9px;
    border-radius: var(--radius-sm);
    background: var(--surface-muted);
    color: var(--text-muted);
    font-size: 11px;
    font-weight: 600;
    line-height: 1.6;
  }
  .hb-text {
    display: flex;
    flex-direction: column;
    gap: 10px;
    padding: 11px 13px;
    border-radius: var(--radius-md);
    background: linear-gradient(135deg, var(--surface-muted), var(--surface));
    border: 1px solid var(--border);
  }
  .hb-ar {
    margin: 0;
    font-family: var(--font-arabic);
    font-size: 1.36em;
    line-height: 2.1;
    text-align: right;
    direction: rtl;
    color: var(--text);
  }
  .hb-bn {
    margin: 0;
    font-size: var(--type-sm);
    line-height: 1.9;
    color: var(--text-muted);
  }
  .hb-inline-ar {
    font-family: var(--font-arabic);
    font-size: 1.14em;
    line-height: 1.85;
    font-weight: 500;
    color: var(--primary);
    direction: rtl;
    unicode-bidi: isolate;
  }
  .hb-note {
    display: flex;
    align-items: flex-start;
    gap: 7px;
    margin: 0;
    padding: 8px 11px;
    border-radius: var(--radius-md);
    background: var(--accent-soft);
    color: var(--accent-foreground);
    font-size: var(--type-caption);
    line-height: 1.7;
  }
  .hb-note :global(svg) {
    flex-shrink: 0;
    margin-top: 3px;
  }
  .hb-foot {
    display: flex;
    align-items: center;
    gap: 8px;
    flex-wrap: wrap;
    padding-top: 9px;
    border-top: 1px solid var(--border);
  }
  .hb-ref-chip {
    display: inline-flex;
    align-items: center;
    padding: 3px 10px;
    border-radius: var(--radius-pill);
    background: var(--accent-soft);
    color: var(--accent-foreground);
    font-size: var(--type-caption);
    font-weight: 600;
    line-height: 1.6;
  }
  .hb-date {
    font-size: var(--type-caption);
    color: var(--text-muted);
  }
  .hb-open {
    margin-inline-start: auto;
    gap: 2px;
  }
</style>
