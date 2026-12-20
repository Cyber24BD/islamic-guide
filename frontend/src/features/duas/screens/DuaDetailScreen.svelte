<script lang="ts">
  import { onMount } from "svelte";
  import { Bookmark, BookmarkCheck, Copy, Pencil, Share2, Trash2, TriangleAlert } from "lucide-svelte";
  import { addDuaBookmark, deleteCustomDua, deleteDuaBookmark, getDua, listDuaBookmarks } from "../../../lib/api/duas";
  import { errorText } from "../../../lib/api/errors";
  import { t } from "../../../lib/i18n";
  import { toBn } from "../../../lib/i18n/format";
  import { app } from "../../../lib/stores/app.svelte";
  import { notify } from "../../../lib/stores/notifications.svelte";
  import { copyText, shareText } from "../../../lib/utils/share";
  import Button from "../../../lib/ui/forms/Button.svelte";
  import PageHeader from "../../../lib/ui/layout/PageHeader.svelte";
  import Skeleton from "../../../lib/ui/layout/Skeleton.svelte";
  import ConfirmDialog from "../../../lib/ui/overlay/ConfirmDialog.svelte";
  import type { RouteParams } from "../../../lib/routing/types";
  import type { Dua, DuaBookmark } from "../types";

  let { params = {} }: { params?: RouteParams } = $props();
  const duaId = $derived(Number(params.duaId) || 0);

  let dua = $state<Dua | null>(null);
  let bookmarks = $state<DuaBookmark[]>([]);
  let loading = $state(true);
  let error = $state("");
  let busy = $state(false);
  let confirmDelete = $state(false);

  const currentBookmark = $derived(bookmarks.find((b) => b.duaId === duaId) ?? null);
  const isCustom = $derived(dua?.categoryId === 1000);

  async function doDelete(): Promise<void> {
    if (!isCustom) return;
    busy = true;
    try {
      await deleteCustomDua(duaId);
      confirmDelete = false;
      notify.toast(t("duas.customDeleted"), "info");
      app.navigate("duas.category", { categoryId: 1000, title: t("duas.customTitle") }, { replace: true });
    } catch (e) {
      notify.toast(errorText(e), "danger");
    } finally {
      busy = false;
    }
  }

  async function load(): Promise<void> {
    loading = true;
    error = "";
    try {
      const [d, bms] = await Promise.all([getDua(duaId), listDuaBookmarks()]);
      dua = d as Dua;
      bookmarks = bms as DuaBookmark[];
    } catch (e) {
      error = errorText(e);
    } finally {
      loading = false;
    }
  }

  onMount(() => { void load(); });

  async function toggleBookmark(): Promise<void> {
    try {
      if (currentBookmark) {
        await deleteDuaBookmark(currentBookmark.id);
        bookmarks = bookmarks.filter((b) => b.id !== currentBookmark.id);
        notify.toast(t("duas.bookmarkRemove"), "info");
      } else {
        const added = (await addDuaBookmark(duaId)) as DuaBookmark;
        bookmarks = [...bookmarks, added];
        notify.toast(t("duas.bookmarkAdd"), "success");
      }
    } catch (e) {
      notify.toast(errorText(e), "danger");
    }
  }

  function body(): string {
    if (!dua) return "";
    return `${dua.textAr}\n\n${dua.transliterationBn}\n\n${dua.meaningBn}\n\n${dua.referenceBn}`;
  }

  function copy(): void {
    void copyText(body()).then((ok) => notify.toast(t("common.copied"), ok ? "success" : "info"));
  }

  function share(): void {
    void shareText(dua?.titleBn ?? t("nav.titleDuas"), body()).then((r) => {
      if (r === "copied") notify.toast(t("common.copied"), "success");
      if (r === "failed") notify.toast(t("errors.generic"), "danger");
    });
  }
</script>

<div class="page narrow">
  <PageHeader title={dua?.titleBn ?? t("nav.duas")} subtitle={dua?.categoryTitleBn ?? ""} back={true} onback={() => app.goBack()}>
    {#snippet actions()}
      {#if dua}
        {#if isCustom}
          <button type="button" class="icon-btn" aria-label={t("duas.editCustom")} title={t("duas.editCustom")} onclick={() => app.navigate("duas.custom", { id: duaId })}>
            <Pencil size={19} strokeWidth={1.75} />
          </button>
          <button type="button" class="icon-btn del" aria-label={t("duas.deleteCustom")} title={t("duas.deleteCustom")} onclick={() => (confirmDelete = true)}>
            <Trash2 size={19} strokeWidth={1.75} />
          </button>
        {/if}
        <button type="button" class="icon-btn {currentBookmark ? 'on' : ''}" aria-label={currentBookmark ? t("duas.bookmarkRemove") : t("duas.bookmarkAdd")} title={currentBookmark ? t("duas.bookmarkRemove") : t("duas.bookmarkAdd")} onclick={() => void toggleBookmark()}>
          {#if currentBookmark}<BookmarkCheck size={20} strokeWidth={1.75} />{:else}<Bookmark size={20} strokeWidth={1.75} />{/if}
        </button>
        <button type="button" class="icon-btn" aria-label={t("common.copy")} title={t("common.copy")} onclick={copy}>
          <Copy size={19} strokeWidth={1.75} />
        </button>
        <button type="button" class="icon-btn" aria-label={t("common.share")} title={t("common.share")} onclick={share}>
          <Share2 size={19} strokeWidth={1.75} />
        </button>
      {/if}
    {/snippet}
  </PageHeader>

  {#if loading && !dua}
    <div class="card"><Skeleton lines={6} height={18} /></div>
  {:else if error && !dua}
    <div class="card empty">
      <TriangleAlert size={26} strokeWidth={1.75} />
      <p class="empty-title">{error}</p>
      <Button variant="secondary" onclick={() => void load()}>{t("common.retry")}</Button>
    </div>
  {:else if dua}
    <div class="stack">
      <article class="card dua-detail">
        {#if dua.repeatCount > 1}
          <span class="badge badge-accent" style="align-self:flex-start">{t("duas.repeat", { count: toBn(dua.repeatCount) })}</span>
        {/if}
        {#if dua.textAr}<p class="dd-ar" lang="ar" dir="rtl">{dua.textAr}</p>{/if}
        {#if dua.transliterationBn}
          <div class="dd-block">
            <h2 class="dd-label">{t("duas.transliteration")}</h2>
            <p class="dd-translit">{dua.transliterationBn}</p>
          </div>
        {/if}
        {#if dua.meaningBn}
          <div class="dd-block">
            <h2 class="dd-label">{t("duas.meaning")}</h2>
            <p class="dd-meaning">{dua.meaningBn}</p>
          </div>
        {/if}
        {#if dua.referenceBn}
          <div class="dd-block">
            <h2 class="dd-label">{t("duas.reference")}</h2>
            <p class="hint" style="margin:0">{dua.referenceBn}</p>
          </div>
        {/if}
      </article>

      <div class="row-wrap">
        <Button variant={currentBookmark ? "secondary" : "primary"} onclick={() => void toggleBookmark()}>
          {#if currentBookmark}<BookmarkCheck size={16} strokeWidth={1.75} />{t("duas.bookmarkRemove")}{:else}<Bookmark size={16} strokeWidth={1.75} />{t("duas.bookmarkAdd")}{/if}
        </Button>
        {#if isCustom}
          <Button variant="secondary" onclick={() => app.navigate("duas.custom", { id: duaId })}>
            <Pencil size={16} strokeWidth={1.75} />{t("duas.editCustom")}
          </Button>
          <Button variant="danger-soft" onclick={() => (confirmDelete = true)}>
            <Trash2 size={16} strokeWidth={1.75} />{t("duas.deleteCustom")}
          </Button>
        {:else}
          <Button variant="secondary" onclick={() => app.navigate("duas.category", { categoryId: dua?.categoryId, title: dua?.categoryTitleBn })}>
            {t("duas.categories")}
          </Button>
        {/if}
      </div>
    </div>
  {/if}

  <ConfirmDialog
    open={confirmDelete}
    title={t("duas.deleteCustom")}
    message={t("duas.confirmDeleteCustom")}
    confirmLabel={t("common.delete")}
    cancelLabel={t("common.cancel")}
    danger={true}
    {busy}
    onconfirm={() => void doDelete()}
    onclose={() => (confirmDelete = false)}
  />
</div>

<style>
  .narrow {
    max-width: 760px;
  }
  .icon-btn.on {
    color: var(--accent);
  }
  .icon-btn.del {
    color: var(--danger);
  }
  .dua-detail {
    display: flex;
    flex-direction: column;
    gap: 14px;
  }
  .dd-ar {
    margin: 0;
    padding: 14px 16px;
    border-radius: var(--radius-lg);
    background: var(--surface-muted);
    font-family: var(--font-arabic);
    font-size: 1.7em;
    line-height: 2.1;
    text-align: right;
    direction: rtl;
    color: var(--text);
    word-break: break-word;
  }
  .dd-block {
    display: flex;
    flex-direction: column;
    gap: 4px;
  }
  .dd-label {
    margin: 0;
    font-size: var(--type-caption);
    font-weight: 700;
    color: var(--primary);
  }
  .dd-translit {
    margin: 0;
    font-size: var(--type-sm);
    line-height: 1.9;
    color: var(--text-muted);
    font-style: italic;
  }
  .dd-meaning {
    margin: 0;
    font-size: var(--type-body);
    line-height: 1.95;
    color: var(--text);
  }
</style>
