<script lang="ts">
  import { onMount } from "svelte";
  import { ArrowRight, BookOpenText, ChevronLeft, ChevronRight, Library, TriangleAlert } from "lucide-svelte";
  import { addHadithBookmark, deleteHadithBookmark, getAdjacent, getHadith, listHadithBookmarks } from "../../../lib/api/hadith";
  import { errorText } from "../../../lib/api/errors";
  import { t } from "../../../lib/i18n";
  import { toBn } from "../../../lib/i18n/format";
  import { app } from "../../../lib/stores/app.svelte";
  import { notify } from "../../../lib/stores/notifications.svelte";
  import { copyText, shareText } from "../../../lib/utils/share";
  import Button from "../../../lib/ui/forms/Button.svelte";
  import Skeleton from "../../../lib/ui/layout/Skeleton.svelte";
  import type { RouteParams } from "../../../lib/routing/types";
  import HadithReaderArticle from "../components/HadithReaderArticle.svelte";
  import HadithReaderBar from "../components/HadithReaderBar.svelte";
  import HadithReaderSettingsSheet from "../components/HadithReaderSettingsSheet.svelte";
  import { splitParagraphs } from "../format";
  import { hadithReader } from "../state/reader.svelte";
  import type { Adjacent, Bookmark, Hadith } from "../types";

  let { params = {} }: { params?: RouteParams } = $props();
  const collectionId = $derived(String(params.collectionId ?? "bukhari"));
  const number = $derived(String(params.number ?? ""));

  let hadith = $state<Hadith | null>(null);
  let bookmarks = $state<Bookmark[]>([]);
  let adjacent = $state<Adjacent>({ prev: "", next: "" });
  let loading = $state(true);
  let error = $state("");
  let settingsOpen = $state(false);

  const currentBookmark = $derived(
    bookmarks.find((b) => b.collectionId === collectionId && b.hadithNumber === number) ?? null,
  );

  async function load(): Promise<void> {
    loading = true;
    error = "";
    try {
      const [h, bms, adj] = await Promise.all([
        getHadith(collectionId, number),
        listHadithBookmarks(),
        getAdjacent(collectionId, number).catch(() => ({ prev: "", next: "" })),
      ]);
      hadith = h as Hadith;
      bookmarks = bms as Bookmark[];
      adjacent = adj as Adjacent;
    } catch (e) {
      error = errorText(e);
      hadith = null;
    } finally {
      loading = false;
    }
  }

  onMount(() => {
    hadithReader.init();
    void load();
  });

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
    const ar = splitParagraphs(hadith.textAr, "ar").join("\n\n");
    const bn = splitParagraphs(hadith.textBn, "bn").join("\n\n");
    return [ar, bn, hadith.reference].filter((s) => s.trim().length > 0).join("\n\n");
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

  function goNumber(n: string): void {
    if (!n) return;
    app.navigate("hadith.reader", { collectionId, number: n });
  }

  function backToBooks(): void {
    app.navigate("hadith.books", { collectionId });
  }
</script>

<div class="page narrow-page">
  <HadithReaderBar
    title={hadith ? `${hadith.collectionName} · ${t("hadith.hadithNumber", { number: toBn(hadith.hadithNumber) })}` : t("common.loading")}
    subtitle={hadith?.bookNameBn ?? ""}
    bookmarked={currentBookmark !== null}
    onback={() => app.goBack()}
    onbookmark={() => void toggleBookmark()}
    oncopy={copy}
    onshare={share}
    onsettings={() => (settingsOpen = true)}
  />

  {#if loading && !hadith}
    <div class="card"><Skeleton lines={7} height={18} /></div>
  {:else if error && !hadith}
    <div class="card empty">
      <TriangleAlert size={26} strokeWidth={1.75} />
      <p class="empty-title">{error || t("hadith.notFound")}</p>
      <Button variant="secondary" onclick={() => void load()}>{t("common.retry")}</Button>
    </div>
  {:else if hadith}
    <div class="stack-lg reader-stack">
      <HadithReaderArticle {hadith} />

      <section class="card meta-block">
        <div class="meta-row">
          <span><Library size={14} strokeWidth={1.75} />{t("hadith.inCollection")}</span>
          <strong>{hadith.collectionName}</strong>
        </div>
        <div class="meta-row">
          <span><BookOpenText size={14} strokeWidth={1.75} />{t("hadith.books")}</span>
          <strong>{hadith.bookNameBn || t("common.noData")}</strong>
        </div>
        <div class="meta-row">
          <span>{t("hadith.hadith")}</span>
          <strong>{toBn(hadith.hadithNumber)}{hadith.arabicNumber && hadith.arabicNumber !== hadith.hadithNumber ? ` · ${toBn(hadith.arabicNumber)}` : ""}</strong>
        </div>
      </section>

      <nav class="reader-nav" aria-label={t("hadith.hadithNavigation")}>
        <Button variant="secondary" disabled={!adjacent.prev} onclick={() => goNumber(adjacent.prev)}>
          <ChevronLeft size={16} strokeWidth={2} />{t("hadith.prevHadith")}
        </Button>
        <Button variant="secondary" disabled={!adjacent.next} onclick={() => goNumber(adjacent.next)}>
          {t("hadith.nextHadith")}<ChevronRight size={16} strokeWidth={2} />
        </Button>
      </nav>

      <button type="button" class="back-books link-btn" onclick={backToBooks}>
        <ArrowRight size={15} strokeWidth={2} />{t("hadith.backToBooks")}
      </button>
    </div>
  {/if}
</div>

<HadithReaderSettingsSheet open={settingsOpen} onclose={() => (settingsOpen = false)} />

<style>
  .narrow-page {
    max-width: 820px;
  }
  .reader-stack {
    gap: 14px;
  }
  .meta-block {
    display: grid;
    grid-template-columns: repeat(3, minmax(0, 1fr));
    gap: 12px;
    padding: 14px 18px;
  }
  .meta-row {
    display: flex;
    flex-direction: column;
    gap: 3px;
    min-width: 0;
    font-size: var(--type-sm);
  }
  .meta-row span {
    display: inline-flex;
    align-items: center;
    gap: 5px;
    font-size: var(--type-caption);
    color: var(--text-muted);
  }
  .meta-row strong {
    font-weight: 600;
    line-height: 1.6;
    word-break: break-word;
  }
  .reader-nav {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 10px;
  }
  .reader-nav :global(.btn) {
    width: 100%;
    justify-content: center;
  }
  .back-books {
    align-self: flex-start;
    gap: 5px;
  }
  .back-books :global(svg) {
    transform: rotate(180deg);
  }
  @media (max-width: 599px) {
    .meta-block {
      grid-template-columns: minmax(0, 1fr);
      gap: 10px;
      padding: 12px 14px;
    }
  }
</style>
