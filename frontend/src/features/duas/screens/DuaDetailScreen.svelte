<script lang="ts">
  import { onMount } from "svelte";
  import { Bookmark, BookmarkCheck, Copy, Share2, TriangleAlert } from "lucide-svelte";
  import { addDuaBookmark, deleteDuaBookmark, getDua, listDuaBookmarks } from "../../../lib/api/duas";
  import { errorText } from "../../../lib/api/errors";
  import { t } from "../../../lib/i18n";
  import { toBn } from "../../../lib/i18n/format";
  import { app } from "../../../lib/stores/app.svelte";
  import { notify } from "../../../lib/stores/notifications.svelte";
  import { copyText, shareText } from "../../../lib/utils/share";
  import Button from "../../../lib/ui/forms/Button.svelte";
  import PageHeader from "../../../lib/ui/layout/PageHeader.svelte";
  import Skeleton from "../../../lib/ui/layout/Skeleton.svelte";
  import type { RouteParams } from "../../../lib/routing/types";
  import type { Dua, DuaBookmark } from "../types";

  let { params = {} }: { params?: RouteParams } = $props();
  const duaId = $derived(Number(params.duaId) || 0);

  let dua = $state<Dua | null>(null);
  let bookmarks = $state<DuaBookmark[]>([]);
  let loading = $state(true);
  let error = $state("");

  const currentBookmark = $derived(bookmarks.find((b) => b.duaId === duaId) ?? null);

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
        <p class="dd-ar" lang="ar" dir="rtl">{dua.textAr}</p>
        {#if dua.transliterationBn}
          <div class="dd-block">
            <h2 class="dd-label">{t("duas.transliteration")}</h2>
            <p class="dd-translit">{dua.transliterationBn}</p>
          </div>
        {/if}
        <div class="dd-block">
          <h2 class="dd-label">{t("duas.meaning")}</h2>
          <p class="dd-meaning">{dua.meaningBn}</p>
        </div>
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
        <Button variant="secondary" onclick={() => app.navigate("duas.category", { categoryId: dua?.categoryId, title: dua?.categoryTitleBn })}>
          {t("duas.categories")}
        </Button>
      </div>
    </div>
  {/if}
</div>

<style>
  .narrow {
    max-width: 760px;
  }
  .icon-btn.on {
    color: var(--accent);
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
