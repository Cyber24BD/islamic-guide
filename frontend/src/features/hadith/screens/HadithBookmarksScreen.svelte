<script lang="ts">
  import { onMount } from "svelte";
  import { Bookmark, Trash2, TriangleAlert } from "lucide-svelte";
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
          <header class="row-between">
            <button type="button" class="hb-ref" onclick={() => app.navigate("hadith.reader", { collectionId: b.collectionId, number: b.hadithNumber })}>
              {b.collectionName} · {t("hadith.hadithNumber", { number: toBn(b.hadithNumber) })}
            </button>
            <button type="button" class="icon-btn" aria-label={t("hadith.bookmarkRemove")} title={t("hadith.bookmarkRemove")} onclick={() => (pending = b)}>
              <Trash2 size={17} strokeWidth={1.75} />
            </button>
          </header>
          <p class="hb-ar" lang="ar" dir="rtl">{b.textAr}</p>
          <p class="hb-bn clamp-2">{b.textBn}</p>
          {#if b.note}<p class="hb-note">{b.note}</p>{/if}
          <footer class="row-between hb-foot">
            <span class="hint">{formatDateBn(b.createdAt)}</span>
            <button type="button" class="link-btn" onclick={() => app.navigate("hadith.reader", { collectionId: b.collectionId, number: b.hadithNumber })}>
              {t("hadith.readHadith")}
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
    gap: 8px;
  }
  .hb-ref {
    padding: 5px 11px;
    border-radius: var(--radius-pill);
    border: 1px solid var(--border);
    background: var(--accent-soft);
    color: var(--accent-foreground);
    font-size: var(--type-caption);
    font-weight: 600;
  }
  .hb-ref:hover {
    border-color: var(--primary);
  }
  .hb-ar {
    margin: 2px 0 0;
    font-family: var(--font-arabic);
    font-size: 1.3em;
    line-height: 2;
    text-align: right;
    color: var(--text);
  }
  .hb-bn {
    margin: 0;
    font-size: var(--type-sm);
    line-height: 1.85;
    color: var(--text-muted);
  }
  .hb-note {
    margin: 0;
    padding: 8px 11px;
    border-radius: var(--radius-md);
    background: var(--surface-muted);
    font-size: var(--type-caption);
  }
  .hb-foot {
    padding-top: 8px;
    border-top: 1px solid var(--border);
  }
</style>
