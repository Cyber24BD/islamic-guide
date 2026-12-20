<script lang="ts">
  import { onMount } from "svelte";
  import { Check, ChevronLeft, ChevronRight, CircleCheck, Headphones, Pause, TriangleAlert } from "lucide-svelte";
  import { addQuranBookmark, deleteQuranBookmark, getSurah, listQuranBookmarks, setLastRead } from "../../../lib/api/quran";
  import { errorText } from "../../../lib/api/errors";
  import { t } from "../../../lib/i18n";
  import { toBn } from "../../../lib/i18n/format";
  import { app } from "../../../lib/stores/app.svelte";
  import { notify } from "../../../lib/stores/notifications.svelte";
  import { copyText, shareText } from "../../../lib/utils/share";
  import Button from "../../../lib/ui/forms/Button.svelte";
  import Skeleton from "../../../lib/ui/layout/Skeleton.svelte";
  import type { RouteParams } from "../../../lib/routing/types";
  import AyahRow from "../components/AyahRow.svelte";
  import ReaderToolbar from "../components/ReaderToolbar.svelte";
  import ReaderSettingsSheet from "../components/ReaderSettingsSheet.svelte";
  import SurahInfoPreviewCard from "../components/SurahInfoPreviewCard.svelte";
  import { player } from "../state/player.svelte";
  import { reader } from "../state/reader.svelte";
  import { tracker } from "../state/tracker.svelte";
  import type { Bookmark, SurahDetail } from "../types";

  let { params = {} }: { params?: RouteParams } = $props();

  const surahId = $derived(Number(params.surah) || 1);
  const targetAyah = $derived(Number(params.ayah) || 0);

  let surah = $state<SurahDetail | null>(null);
  let bookmarks = $state<Bookmark[]>([]);
  let loading = $state(true);
  let error = $state("");
  let settingsOpen = $state(false);
  let activeAyah = $state(0);
  let jumpValue = $state("");
  let readMarked = $state(false);
  let endSentinel: HTMLElement | undefined = $state();

  const bookmarked = $derived(new Set(bookmarks.filter((b) => b.surahId === surahId).map((b) => b.ayah)));
  const activeThis = $derived(player.track?.reciterId === player.reciterId && player.track?.surahId === surahId);
  const playingThis = $derived(activeThis && player.playing);
  const listenLabel = $derived(playingThis ? t("quran.pause") : activeThis ? t("quran.play") : t("quran.listenSurah"));

  async function load(id: number): Promise<void> {
    loading = true;
    error = "";
    try {
      reader.init();
      void reader.loadTranslations();
      const [detail, bms] = await Promise.all([
        getSurah(id, reader.translationId),
        listQuranBookmarks(),
      ]);
      surah = detail as SurahDetail;
      bookmarks = bms as Bookmark[];
      const target = targetAyah > 0 ? targetAyah : Number(params.ayah) || 0;
      activeAyah = target;
      if (target > 0) {
        void markRead(id, target);
      }
    } catch (e) {
      error = errorText(e);
      surah = null;
    } finally {
      loading = false;
    }
  }

  async function markRead(s: number, a: number): Promise<void> {
    activeAyah = a;
    try {
      await setLastRead(s, a);
    } catch {
      /* non-fatal */
    }
  }

  function scrollToAyah(a: number): void {
    if (typeof document === "undefined") return;
    requestAnimationFrame(() => {
      const el = document.getElementById(`ayah-${a}`);
      el?.scrollIntoView({ behavior: "smooth", block: "start" });
    });
  }

  async function toggleBookmark(a: number): Promise<void> {
    const existing = bookmarks.find((b) => b.surahId === surahId && b.ayah === a);
    try {
      if (existing) {
        await deleteQuranBookmark(existing.id);
        bookmarks = bookmarks.filter((b) => b.id !== existing.id);
        notify.toast(t("quran.bookmarkRemoved"), "info");
      } else {
        const added = (await addQuranBookmark(surahId, a)) as Bookmark;
        bookmarks = [...bookmarks, added];
        notify.toast(t("quran.bookmarkAdded"), "success");
      }
    } catch (e) {
      notify.toast(errorText(e), "danger");
    }
  }

  function copyAyah(a: { ayah: number; textAr: string; textBn: string }): void {
    const text = `${a.textAr}\n\n${a.textBn}\n\n${t("quran.verseRef", { surah: surah?.nameBn ?? "", ayah: toBn(a.ayah) })}`;
    void copyText(text).then((ok) => {
      notify.toast(t("quran.copied"), ok ? "success" : "info");
    });
  }

  function shareAyah(a: { ayah: number; textAr: string; textBn: string }): void {
    const text = `${a.textAr}\n\n${a.textBn}\n\n${t("quran.verseRef", { surah: surah?.nameBn ?? "", ayah: toBn(a.ayah) })}`;
    void shareText(surah?.nameBn ?? t("nav.titleQuran"), text).then((res) => {
      if (res === "copied") notify.toast(t("quran.copied"), "success");
      if (res === "failed") notify.toast(t("errors.generic"), "danger");
    });
  }

  function goSurah(id: number): void {
    if (id < 1 || id > 114) return;
    app.navigate("quran.surah", { surah: id });
  }

  function jump(): void {
    const raw = jumpValue.trim().replace(/[০-৯]/g, (d) => String("০১২৩৪৫৬৭৮৯".indexOf(d)));
    const n = Number(raw);
    if (!surah || !n || n < 1 || n > surah.ayahCount) return;
    jumpValue = "";
    scrollToAyah(n);
    void markRead(surahId, n);
  }

  async function reloadTranslation(): Promise<void> {
    try {
      const detail = (await getSurah(surahId, reader.translationId)) as SurahDetail;
      surah = detail;
    } catch {
      /* keep existing */
    }
  }

  async function listenSurah(): Promise<void> {
    try {
      player.init();
      if (activeThis) await player.toggle();
      else await player.playSurah(surahId);
    } catch (e) {
      notify.toast(errorText(e), "danger");
    }
  }

  async function markReadComplete(): Promise<void> {
    if (readMarked) return;
    readMarked = true;
    const res = await tracker.markSurah("reading", surahId);
    if (!res) readMarked = false;
  }

  onMount(() => {
    player.init();
    void load(surahId);
  });

  $effect(() => {
    if (!loading && surah && targetAyah > 0) scrollToAyah(targetAyah);
  });

  // Reading tracker: mark the surah read once the end of the ayah list has been
  // visible for a moment (prevents accidental counting while just passing by).
  $effect(() => {
    const node = endSentinel;
    if (!node || !surah || readMarked) return;
    if (typeof IntersectionObserver === "undefined") return;
    let timer: ReturnType<typeof setTimeout> | undefined;
    const observer = new IntersectionObserver(
      (entries) => {
        const visible = entries.some((entry) => entry.isIntersecting);
        if (visible) {
          if (!timer && document.visibilityState === "visible") {
            timer = setTimeout(() => {
              timer = undefined;
              void markReadComplete();
            }, 1200);
          }
        } else if (timer) {
          clearTimeout(timer);
          timer = undefined;
        }
      },
      { threshold: 0.5 },
    );
    observer.observe(node);
    return () => {
      observer.disconnect();
      if (timer) clearTimeout(timer);
    };
  });
</script>

<div class="page reader-page">
  <ReaderToolbar
    title={surah ? surah.nameBn : t("quran.loadingSurah")}
    subtitle={surah ? `${surah.nameAr} · ${surah.meaningBn}` : ""}
    onback={() => app.goBack()}
    onsearch={() => app.navigate("quran.search")}
    onbookmarks={() => app.navigate("quran.bookmarks")}
    onsettings={() => (settingsOpen = true)}
  />

  {#if loading && !surah}
    <div class="stack">
      {#each Array(4) as _, i (i)}<div class="card"><Skeleton lines={4} height={16} /></div>{/each}
    </div>
  {:else if error && !surah}
    <div class="card empty">
      <TriangleAlert size={28} strokeWidth={1.75} />
      <p class="empty-title">{error || t("quran.notFound")}</p>
      <Button variant="secondary" onclick={() => void load(surahId)}>{t("common.retry")}</Button>
    </div>
  {:else if surah}
    <header class="surah-head card">
      <div class="surah-head-top">
        <span class="surah-head-num">{toBn(surah.id)}</span>
        <div class="surah-head-names">
          <h1>{surah.nameBn}</h1>
          <p>{surah.meaningBn}</p>
        </div>
        <span class="surah-head-ar" lang="ar" dir="rtl">{surah.nameAr}</span>
      </div>
      <div class="surah-head-meta">
        <span class="chip">{surah.revelation === "meccan" ? t("quran.meccan") : t("quran.medinan")}</span>
        <span class="chip">{toBn(surah.ayahCount)} {t("quran.ayahs")}</span>
        <Button variant="secondary" size="sm" onclick={() => void listenSurah()}>
          {#if playingThis}<Pause size={15} strokeWidth={2} fill="currentColor" />{:else}<Headphones size={16} strokeWidth={1.75} />{/if}
          {listenLabel}
        </Button>
        <form class="jump-box" onsubmit={(e) => { e.preventDefault(); jump(); }}>
          <label class="sr-only" for="jump-ayah">{t("quran.jumpAyah")}</label>
          <input id="jump-ayah" class="input jump-input" type="text" inputmode="numeric" bind:value={jumpValue} placeholder={t("quran.jumpPlaceholder")} />
          <Button type="submit" size="sm">{t("quran.goToAyah")}</Button>
        </form>
      </div>
      {#if surah.id !== 1 && surah.id !== 9}
        <p class="bismillah" lang="ar" dir="rtl">{t("quran.bismillah")}</p>
      {/if}
    </header>

    <SurahInfoPreviewCard surahId={surah.id} />

    <div class="ayah-list" style="--ar-size:{reader.arabicPx}px; --bn-size:{reader.translationPx}px">
      {#each surah.ayahs as ayah (ayah.ayah)}
        <AyahRow
          {ayah}
          bookmarked={bookmarked.has(ayah.ayah)}
          active={activeAyah === ayah.ayah}
          showTranslation={reader.showTranslation}
          onselect={() => void markRead(surahId, ayah.ayah)}
          onbookmark={() => void toggleBookmark(ayah.ayah)}
          oncopy={() => copyAyah(ayah)}
          onshare={() => shareAyah(ayah)}
        />
      {/each}
    </div>

    <div class="read-complete" bind:this={endSentinel}>
      {#if readMarked}
        <span class="read-mark"><CircleCheck size={16} strokeWidth={2} />{t("quran.trackerReadMarked")}</span>
      {:else}
        <Button variant="secondary" size="sm" onclick={() => void markReadComplete()}>
          <Check size={15} strokeWidth={2} />{t("quran.trackerMarkRead")}
        </Button>
      {/if}
    </div>

    <nav class="surah-nav">
      <button type="button" class="btn btn-secondary surah-nav-btn" disabled={surahId <= 1} onclick={() => goSurah(surahId - 1)}>
        <ChevronRight size={17} strokeWidth={2} />{t("quran.prevSurah")}
      </button>
      <button type="button" class="btn btn-secondary surah-nav-btn" disabled={surahId >= 114} onclick={() => goSurah(surahId + 1)}>
        {t("quran.nextSurah")}<ChevronLeft size={17} strokeWidth={2} />
      </button>
    </nav>
  {/if}

  <ReaderSettingsSheet open={settingsOpen} onclose={() => (settingsOpen = false)} onreload={() => void reloadTranslation()} />
</div>

<style>
  .reader-page {
    max-width: 880px;
  }
  .surah-head {
    display: flex;
    flex-direction: column;
    gap: 12px;
    margin-bottom: 14px;
  }
  .surah-head-top {
    display: flex;
    align-items: center;
    gap: 12px;
  }
  .surah-head-num {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 44px;
    height: 44px;
    flex-shrink: 0;
    border-radius: 13px;
    background: var(--accent-soft);
    color: var(--accent-foreground);
    font-weight: 700;
    font-size: var(--type-h3);
  }
  .surah-head-names {
    flex: 1;
    min-width: 0;
  }
  .surah-head-names h1 {
    margin: 0;
    font-size: var(--type-h1);
    font-weight: 700;
    line-height: 1.3;
  }
  .surah-head-names p {
    margin: 2px 0 0;
    font-size: var(--type-caption);
    color: var(--text-muted);
  }
  .surah-head-ar {
    font-family: var(--font-arabic);
    font-size: 26px;
    font-weight: 600;
    color: var(--primary);
    white-space: nowrap;
  }
  .surah-head-meta {
    display: flex;
    align-items: center;
    gap: 8px;
    flex-wrap: wrap;
  }
  .jump-box {
    display: flex;
    align-items: center;
    gap: 6px;
    margin-inline-start: auto;
  }
  .jump-input {
    width: 96px;
    height: 36px;
    padding: 0 10px;
    text-align: center;
  }
  .bismillah {
    margin: 2px 0 0;
    padding: 10px 12px;
    border-radius: var(--radius-md);
    background: var(--surface-muted);
    font-family: var(--font-arabic);
    font-size: 1.5em;
    line-height: 1.9;
    text-align: center;
    color: var(--text);
  }
  .ayah-list {
    display: flex;
    flex-direction: column;
    gap: 10px;
  }
  .read-complete {
    display: flex;
    justify-content: center;
    margin: 14px 0 2px;
  }
  .read-mark {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    padding: 6px 12px;
    border-radius: var(--radius-pill);
    background: var(--primary-soft);
    color: var(--primary);
    font-size: var(--type-caption);
    font-weight: 600;
  }
  .surah-nav {
    display: flex;
    justify-content: space-between;
    gap: 10px;
    margin-top: 16px;
  }
  .surah-nav-btn {
    flex: 1;
    gap: 6px;
  }
  .surah-nav-btn:disabled {
    opacity: 0.4;
    cursor: not-allowed;
  }
  @media (max-width: 599px) {
    .surah-head-ar {
      font-size: 21px;
    }
    .jump-box {
      margin-inline-start: 0;
    }
  }
</style>
