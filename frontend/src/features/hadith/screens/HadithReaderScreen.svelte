<script lang="ts">
  import { onMount } from "svelte";
  import { ChevronLeft, TriangleAlert } from "lucide-svelte";
  import { addHadithBookmark, deleteHadithBookmark, getHadith, listHadithBookmarks } from "../../../lib/api/hadith";
  import { errorText } from "../../../lib/api/errors";
  import { t } from "../../../lib/i18n";
  import { toBn } from "../../../lib/i18n/format";
  import { app } from "../../../lib/stores/app.svelte";
  import { notify } from "../../../lib/stores/notifications.svelte";
  import { copyText, shareText } from "../../../lib/utils/share";
  import Button from "../../../lib/ui/forms/Button.svelte";
  import Skeleton from "../../../lib/ui/layout/Skeleton.svelte";
  import HadithCard from "../components/HadithCard.svelte";
  import type { RouteParams } from "../../../lib/routing/types";
  import type { Bookmark, Hadith } from "../types";

  let { params = {} }: { params?: RouteParams } = $props();
  const collectionId = $derived(String(params.collectionId ?? "bukhari"));
  const number = $derived(String(params.number ?? ""));

  let hadith = $state<Hadith | null>(null);
  let bookmarks = $state<Bookmark[]>([]);
  let loading = $state(true);
  let error = $state("");

  const currentBookmark = $derived(
    bookmarks.find((b) => b.collectionId === collectionId && b.hadithNumber === number) ?? null,
  );

  async function load(): Promise<void> {
    loading = true;
    error = "";
    try {
      const [h, bms] = await Promise.all([getHadith(collectionId, number), listHadithBookmarks()]);
      hadith = h as Hadith;
      bookmarks = bms as Bookmark[];
    } catch (e) {
      error = errorText(e);
    } finally {
      loading = false;
    }
  }

  onMount(() => { void load(); });

  async function toggleBookmark(): Promise<void> {
    if (!hadith) return;
    try {
      if (currentBookmark) {
        await deleteHadithBookmark(currentBookmark.id);
        bookmarks = bookmarks.filter((b) => b.id !== currentBookmark.id);
        notify.toast(t("hadith.bookmarkRemove"), "info");
      } else {
        const added = (await addHadithBookmark(hadith.collectionId, hadith.hadithNumber)) as Bookmark;
        bookmarks = [...bookmarks, added];
        notify.toast(t("hadith.bookmarkAdd"), "success");
      }
    } catch (e) {
      notify.toast(errorText(e), "danger");
    }
  }

  function shareBody(): string {
    if (!hadith) return "";
    return `${hadith.textAr}\n\n${hadith.textBn}\n\n${hadith.reference}`;
  }

  function copy(): void {
    void copyText(shareBody()).then((ok) => notify.toast(t("common.copied"), ok ? "success" : "info"));
  }

  function share(): void {
    void shareText(hadith?.collectionName ?? t("nav.titleHadith"), shareBody()).then((r) => {
      if (r === "copied") notify.toast(t("common.copied"), "success");
      if (r === "failed") notify.toast(t("errors.generic"), "danger");
    });
  }

  function backToBooks(): void {
    app.navigate("hadith.books", { collectionId });
  }
</script>

<div class="page narrow-page">
  <header class="reader-head">
    <button type="button" class="icon-btn" aria-label={t("common.back")} title={t("common.back")} onclick={() => app.goBack()}>
      <ChevronLeft size={22} strokeWidth={1.75} />
    </button>
    <span class="reader-title truncate">{hadith ? `${hadith.collectionName} · ${t("hadith.hadithNumber", { number: toBn(hadith.hadithNumber) })}` : t("common.loading")}</span>
  </header>

  {#if loading && !hadith}
    <div class="card"><Skeleton lines={6} height={16} /></div>
  {:else if error && !hadith}
    <div class="card empty">
      <TriangleAlert size={26} strokeWidth={1.75} />
      <p class="empty-title">{error || t("hadith.notFound")}</p>
      <Button variant="secondary" onclick={() => void load()}>{t("common.retry")}</Button>
    </div>
  {:else if hadith}
    <div class="stack">
      <HadithCard
        hadith={hadith}
        bookmarked={currentBookmark !== null}
        onopen={backToBooks}
        onbookmark={() => void toggleBookmark()}
        oncopy={copy}
        onshare={share}
      />
      <div class="row-between detail-meta">
        <span class="chip">{t("hadith.grade")}: {hadith.grade || t("common.noData")}</span>
        <span class="hint">{hadith.reference}</span>
      </div>
      <div class="meta-block card">
        <div class="meta-row"><span>{t("hadith.inCollection")}</span><strong>{hadith.collectionName}</strong></div>
        <div class="meta-row"><span>{t("hadith.books")}</span><strong>{hadith.bookNameBn}</strong></div>
        <div class="meta-row"><span>{t("hadith.hadith")}</span><strong>{toBn(hadith.hadithNumber)}</strong></div>
      </div>
      <Button variant="secondary" onclick={backToBooks}>
        <ChevronLeft size={16} strokeWidth={2} />{t("hadith.backToBooks")}
      </Button>
    </div>
  {/if}
</div>

<style>
  .narrow-page {
    max-width: 760px;
  }
  .reader-head {
    display: flex;
    align-items: center;
    gap: 8px;
    margin-bottom: 14px;
  }
  .reader-title {
    font-weight: 700;
    font-size: var(--type-h3);
    min-width: 0;
  }
  .detail-meta {
    gap: 8px;
    flex-wrap: wrap;
  }
  .meta-block {
    display: flex;
    flex-direction: column;
    gap: 8px;
  }
  .meta-row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 10px;
    font-size: var(--type-sm);
  }
  .meta-row span {
    color: var(--text-muted);
  }
</style>
