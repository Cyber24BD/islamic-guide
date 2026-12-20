<script lang="ts">
  import { onMount } from "svelte";
  import { ArrowUpRight, Bookmark, Trash2, TriangleAlert } from "lucide-svelte";
  import { deleteDuaBookmark, listDuaBookmarks } from "../../../lib/api/duas";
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
  import type { DuaBookmark } from "../types";

  let bookmarks = $state<DuaBookmark[]>([]);
  let loading = $state(true);
  let error = $state("");
  let pending = $state<DuaBookmark | null>(null);
  let busy = $state(false);

  async function load(): Promise<void> {
    loading = true;
    error = "";
    try {
      bookmarks = (await listDuaBookmarks()) as DuaBookmark[];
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
      await deleteDuaBookmark(pending.id);
      bookmarks = bookmarks.filter((b) => b.id !== pending?.id);
      notify.toast(t("duas.bookmarkRemove"), "info");
      pending = null;
    } catch (e) {
      notify.toast(errorText(e), "danger");
    } finally {
      busy = false;
    }
  }
</script>

<div class="page">
  <PageHeader title={t("duas.bookmarks")} subtitle={t("duas.duasCount", { count: toBn(bookmarks.length) })} back={true} onback={() => app.goBack()} />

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
    <EmptyState title={t("duas.noBookmarks")} text={t("duas.bookmarks")}><Bookmark size={26} strokeWidth={1.5} /></EmptyState>
  {:else}
    <div class="stack">
      {#each bookmarks as b (b.id)}
        <article class="card db-card">
          <header class="row-between">
            <button type="button" class="db-title" onclick={() => app.navigate("duas.detail", { duaId: b.duaId })}>{b.titleBn}</button>
            <button type="button" class="icon-btn" aria-label={t("duas.bookmarkRemove")} title={t("duas.bookmarkRemove")} onclick={() => (pending = b)}>
              <Trash2 size={17} strokeWidth={1.75} />
            </button>
          </header>
          <p class="db-ar clamp-2" lang="ar" dir="rtl">{b.textAr}</p>
          <p class="db-bn clamp-2">{b.meaningBn}</p>
          <footer class="row-between db-foot">
            <span class="hint">{formatDateBn(b.createdAt)}</span>
            <button type="button" class="link-btn" onclick={() => app.navigate("duas.detail", { duaId: b.duaId })}>
              {t("duas.openCategory")}<ArrowUpRight size={14} strokeWidth={2} />
            </button>
          </footer>
        </article>
      {/each}
    </div>
  {/if}

  <ConfirmDialog
    open={pending !== null}
    title={t("duas.bookmarkRemove")}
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
  .db-card {
    display: flex;
    flex-direction: column;
    gap: 8px;
  }
  .db-title {
    font-size: var(--type-body);
    font-weight: 700;
    color: var(--primary);
    text-align: start;
  }
  .db-ar {
    margin: 0;
    font-family: var(--font-arabic);
    font-size: 1.3em;
    line-height: 2;
    text-align: right;
    color: var(--text);
  }
  .db-bn {
    margin: 0;
    font-size: var(--type-sm);
    line-height: 1.85;
    color: var(--text-muted);
  }
  .db-foot {
    padding-top: 8px;
    border-top: 1px solid var(--border);
  }
</style>
