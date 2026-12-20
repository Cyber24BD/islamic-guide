<script lang="ts">
  import { onMount } from "svelte";
  import { Bookmark, ChevronRight, Package, Search, TriangleAlert } from "lucide-svelte";
  import { listCollections } from "../../../lib/api/hadith";
  import { onEvent, type ChangedPayload } from "../../../lib/api/events";
  import { errorText } from "../../../lib/api/errors";
  import { t } from "../../../lib/i18n";
  import { bnInt, toBn } from "../../../lib/i18n/format";
  import { app } from "../../../lib/stores/app.svelte";
  import Button from "../../../lib/ui/forms/Button.svelte";
  import PageHeader from "../../../lib/ui/layout/PageHeader.svelte";
  import Skeleton from "../../../lib/ui/layout/Skeleton.svelte";
  import type { Collection } from "../types";

  let collections = $state<Collection[]>([]);
  let loading = $state(true);
  let error = $state("");

  async function load(silent = false): Promise<void> {
    if (!silent) loading = true;
    error = "";
    try {
      collections = (await listCollections()) as Collection[];
    } catch (e) {
      error = errorText(e);
    } finally {
      loading = false;
    }
  }

  onMount(() => {
    void load();
    const off = onEvent<ChangedPayload>("islamic-guide:changed", (p) => {
      if (!p || p.module === "content" || p.module === "hadith") void load(true);
    });
    return () => off();
  });
</script>

<div class="page">
  <PageHeader title={t("nav.hadith")} subtitle={t("hadith.collections")}>
    {#snippet actions()}
      <button type="button" class="icon-btn" aria-label={t("hadith.search")} title={t("hadith.search")} onclick={() => app.navigate("hadith.search")}>
        <Search size={20} strokeWidth={1.75} />
      </button>
      <button type="button" class="icon-btn" aria-label={t("hadith.bookmarks")} title={t("hadith.bookmarks")} onclick={() => app.navigate("hadith.bookmarks")}>
        <Bookmark size={20} strokeWidth={1.75} />
      </button>
    {/snippet}
  </PageHeader>

  <div class="stack-lg">
    <div class="row-wrap">
      <button type="button" class="chip quick-chip" onclick={() => app.navigate("hadith.search")}>
        <Search size={14} strokeWidth={1.75} />{t("hadith.search")}
      </button>
      <button type="button" class="chip quick-chip" onclick={() => app.navigate("hadith.bookmarks")}>
        <Bookmark size={14} strokeWidth={1.75} />{t("hadith.bookmarks")}
      </button>
    </div>

    {#if loading}
      <div class="grid-2">
        {#each Array(3) as _, i (i)}<div class="card"><Skeleton lines={4} /></div>{/each}
      </div>
    {:else if error}
      <div class="card empty">
        <TriangleAlert size={26} strokeWidth={1.75} />
        <p class="empty-title">{error}</p>
        <Button variant="secondary" onclick={() => void load()}>{t("common.retry")}</Button>
      </div>
    {:else}
      <div class="grid-2">
        {#each collections as c (c.id)}
          <button type="button" class="card card-hover col-card" onclick={() => app.navigate("hadith.books", { collectionId: c.id })}>
            <div class="row-between col-top">
              <span class="col-ar" lang="ar" dir="rtl">{c.nameAr}</span>
              {#if c.bundled}<span class="badge badge-primary">{t("common.installed")}</span>{/if}
            </div>
            <div class="col-body">
              <span class="col-name">{c.nameBn}</span>
              <span class="col-author">{c.authorBn}</span>
              <span class="col-desc">{c.descriptionBn}</span>
            </div>
            <div class="row-between col-foot">
              <span class="hint">{bnInt(c.hadithCount)} {t("hadith.hadith")} · {toBn(c.bookCount)} {t("hadith.books")}</span>
              <span class="col-open"><ChevronRight size={17} strokeWidth={1.75} /></span>
            </div>
          </button>
        {/each}
      </div>

      <button type="button" class="card card-hover manage-card" onclick={() => app.navigate("content.storage")}>
        <span class="icon-box"><Package size={20} strokeWidth={1.75} /></span>
        <span class="grow manage-body">
          <span class="manage-title">{t("hadith.manageCollections")}</span>
          <span class="manage-hint">{t("hadith.manageCollectionsHint")}</span>
        </span>
        <ChevronRight size={17} strokeWidth={1.75} class="manage-arrow" />
      </button>
    {/if}
  </div>
</div>

<style>
  .quick-chip {
    min-height: 36px;
    padding: 0 12px;
    cursor: pointer;
  }
  .quick-chip:hover {
    border-color: var(--primary);
    background: var(--primary-soft);
    color: var(--primary);
  }
  .col-card {
    display: flex;
    flex-direction: column;
    gap: 10px;
    text-align: start;
    color: var(--text);
    min-width: 0;
  }
  .col-top {
    gap: 8px;
  }
  .col-ar {
    font-family: var(--font-arabic);
    font-size: 1.25em;
    color: var(--primary);
    font-weight: 600;
  }
  .col-body {
    display: flex;
    flex-direction: column;
    gap: 3px;
    flex: 1;
  }
  .col-name {
    font-size: var(--type-h3);
    font-weight: 700;
  }
  .col-author {
    font-size: var(--type-caption);
    color: var(--text-muted);
  }
  .col-desc {
    margin-top: 4px;
    font-size: var(--type-sm);
    color: var(--text-muted);
    line-height: 1.8;
  }
  .col-foot {
    padding-top: 9px;
    border-top: 1px solid var(--border);
  }
  .col-open {
    color: var(--primary);
    display: inline-flex;
  }
  .manage-card {
    display: flex;
    align-items: center;
    gap: 12px;
    width: 100%;
    text-align: start;
    color: var(--text);
  }
  .manage-body {
    display: flex;
    flex-direction: column;
    gap: 2px;
    min-width: 0;
  }
  .manage-title {
    font-weight: 700;
    font-size: var(--type-sm);
  }
  .manage-hint {
    font-size: var(--type-caption);
    color: var(--text-muted);
    line-height: 1.7;
  }
  .manage-card :global(.manage-arrow) {
    color: var(--primary);
    flex-shrink: 0;
  }
</style>
