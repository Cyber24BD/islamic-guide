<script lang="ts">
  import { onMount } from "svelte";
  import { ArrowUpRight, Bookmark as BookmarkIcon, Trash2, TriangleAlert } from "lucide-svelte";
  import { deleteQuranBookmark, listQuranBookmarks } from "../../../lib/api/quran";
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
  import type { Bookmark } from "../types";

  let bookmarks = $state<Bookmark[]>([]);
  let loading = $state(true);
  let error = $state("");
  let pendingDelete = $state<Bookmark | null>(null);
  let busy = $state(false);

  async function load(): Promise<void> {
    loading = true;
    error = "";
    try {
      bookmarks = (await listQuranBookmarks()) as Bookmark[];
    } catch (e) {
      error = errorText(e);
    } finally {
      loading = false;
    }
  }

  onMount(() => { void load(); });

  async function confirmDelete(): Promise<void> {
    if (!pendingDelete) return;
    busy = true;
    try {
      await deleteQuranBookmark(pendingDelete.id);
      bookmarks = bookmarks.filter((b) => b.id !== pendingDelete?.id);
      notify.toast(t("quran.bookmarkRemoved"), "info");
      pendingDelete = null;
    } catch (e) {
      notify.toast(errorText(e), "danger");
    } finally {
      busy = false;
    }
  }

  function open(b: Bookmark): void {
    app.navigate("quran.surah", { surah: b.surahId, ayah: b.ayah });
  }
</script>

<div class="page">
  <PageHeader title={t("quran.bookmarks")} subtitle={`${toBn(bookmarks.length)} ${t("quran.bookmarks")}`} back={true} onback={() => app.goBack()} />

  {#if loading}
    <div class="stack">
      {#each Array(3) as _, i (i)}<div class="card"><Skeleton lines={3} /></div>{/each}
    </div>
  {:else if error}
    <div class="card empty">
      <TriangleAlert size={26} strokeWidth={1.75} />
      <p class="empty-title">{error}</p>
      <Button variant="secondary" onclick={() => void load()}>{t("common.retry")}</Button>
    </div>
  {:else if bookmarks.length === 0}
    <EmptyState title={t("quran.noBookmarks")} text={t("quran.bookmarks")}>
      <BookmarkIcon size={26} strokeWidth={1.5} />
    </EmptyState>
  {:else}
    <div class="stack">
      {#each bookmarks as b (b.id)}
        <article class="card bm-card">
          <header class="row-between bm-head">
            <button type="button" class="bm-ref" onclick={() => open(b)}>
              <BookmarkIcon size={15} strokeWidth={1.75} />
              {b.surahNameBn} · {t("quran.ayah")} {toBn(b.ayah)}
            </button>
            <button type="button" class="icon-btn" aria-label={t("quran.bookmarkRemove")} title={t("quran.bookmarkRemove")} onclick={() => (pendingDelete = b)}>
              <Trash2 size={17} strokeWidth={1.75} />
            </button>
          </header>
          <p class="bm-ar" lang="ar" dir="rtl">{b.textAr}</p>
          <p class="bm-bn clamp-2">{b.textBn}</p>
          {#if b.note}<p class="bm-note">{b.note}</p>{/if}
          <footer class="row-between bm-foot">
            <span class="hint">{formatDateBn(b.createdAt)}</span>
            <button type="button" class="link-btn" onclick={() => open(b)}>
              {t("quran.gotoVerse")}<ArrowUpRight size={14} strokeWidth={2} />
            </button>
          </footer>
        </article>
      {/each}
    </div>
  {/if}

  <ConfirmDialog
    open={pendingDelete !== null}
    title={t("quran.bookmarkRemove")}
    message={t("quran.removeConfirm")}
    confirmLabel={t("common.delete")}
    cancelLabel={t("common.cancel")}
    danger={true}
    {busy}
    onconfirm={() => void confirmDelete()}
    onclose={() => (pendingDelete = null)}
  />
</div>

<style>
  .bm-card {
    display: flex;
    flex-direction: column;
    gap: 8px;
  }
  .bm-head {
    gap: 8px;
  }
  .bm-ref {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    padding: 5px 11px;
    border-radius: var(--radius-pill);
    border: 1px solid var(--border);
    background: var(--accent-soft);
    color: var(--accent-foreground);
    font-size: var(--type-caption);
    font-weight: 600;
  }
  .bm-ref:hover {
    border-color: var(--primary);
  }
  .bm-ar {
    margin: 2px 0 0;
    font-family: var(--font-arabic);
    font-size: 1.3em;
    line-height: 2;
    text-align: right;
    color: var(--text);
  }
  .bm-bn {
    margin: 0;
    font-size: var(--type-sm);
    line-height: 1.85;
    color: var(--text-muted);
  }
  .bm-note {
    margin: 0;
    padding: 8px 11px;
    border-radius: var(--radius-md);
    background: var(--surface-muted);
    font-size: var(--type-caption);
    color: var(--text);
  }
  .bm-foot {
    padding-top: 8px;
    border-top: 1px solid var(--border);
  }
</style>
