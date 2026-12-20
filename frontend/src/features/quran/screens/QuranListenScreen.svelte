<script lang="ts">
  import { onMount } from "svelte";
  import { CircleCheck, Download, Headphones, TriangleAlert } from "lucide-svelte";
  import { errorText } from "../../../lib/api/errors";
  import { listSurahs } from "../../../lib/api/quran";
  import { t } from "../../../lib/i18n";
  import { formatBytes, toBn } from "../../../lib/i18n/format";
  import { app } from "../../../lib/stores/app.svelte";
  import { notify } from "../../../lib/stores/notifications.svelte";
  import Button from "../../../lib/ui/forms/Button.svelte";
  import SearchInput from "../../../lib/ui/forms/SearchInput.svelte";
  import EmptyState from "../../../lib/ui/layout/EmptyState.svelte";
  import PageHeader from "../../../lib/ui/layout/PageHeader.svelte";
  import Skeleton from "../../../lib/ui/layout/Skeleton.svelte";
  import ConfirmDialog from "../../../lib/ui/overlay/ConfirmDialog.svelte";
  import ReciterSheet from "../components/ReciterSheet.svelte";
  import SurahListenRow from "../components/SurahListenRow.svelte";
  import { downloadKey, player } from "../state/player.svelte";
  import type { Surah } from "../types";

  let surahs = $state<Surah[]>([]);
  let loading = $state(true);
  let error = $state("");
  let filter = $state("");
  let reciterOpen = $state(false);
  let pendingRemove = $state<Surah | null>(null);
  let removing = $state(false);

  const filtered = $derived.by(() => {
    const q = filter.trim().toLowerCase();
    if (!q) return surahs;
    const ascii = q.replace(/[০-৯]/g, (d) => String("০১২৩৪৫৬৭৮৯".indexOf(d)));
    return surahs.filter(
      (s) => s.nameBn.toLowerCase().includes(q) || s.meaningBn.toLowerCase().includes(q) || String(s.id) === q || String(s.id) === ascii,
    );
  });
  const reciter = $derived(player.reciter);
  const styleLabel = $derived(reciter?.style === "mujawwad" ? t("quran.styleMujawwad") : t("quran.styleMurattal"));
  const downloadList = $derived(Object.values(player.downloads));
  const downloadCount = $derived(downloadList.length);
  const downloadBytes = $derived(downloadList.reduce((n, d) => n + (d.sizeBytes || 0), 0));

  async function load(): Promise<void> {
    loading = true;
    error = "";
    try {
      surahs = (await listSurahs()) as Surah[];
    } catch (e) {
      error = errorText(e);
    } finally {
      loading = false;
    }
  }

  onMount(() => {
    player.init();
    void load();
  });

  async function play(s: Surah): Promise<void> {
    try {
      const same = player.track?.reciterId === player.reciterId && player.track?.surahId === s.id;
      if (same) await player.toggle();
      else await player.playSurah(s.id);
    } catch (e) {
      notify.toast(errorText(e), "danger");
    }
  }

  async function download(s: Surah): Promise<void> {
    try {
      await player.downloadSurah(s.id);
      notify.toast(t("quran.downloadDone"), "success");
    } catch (e) {
      notify.toast(errorText(e), "danger");
    }
  }

  async function confirmRemove(): Promise<void> {
    const s = pendingRemove;
    pendingRemove = null;
    if (!s) return;
    removing = true;
    try {
      await player.removeDownload(s.id);
      notify.toast(t("quran.downloadRemoved"), "info");
    } catch (e) {
      notify.toast(errorText(e), "danger");
    } finally {
      removing = false;
    }
  }

  function openReciter(): void {
    player.init();
    reciterOpen = true;
  }
</script>

<div class="page listen-page">
  <PageHeader title={t("quran.listenTitle")} subtitle={t("quran.listenSubtitle")} back={true} onback={() => app.goBack()}>
    {#snippet actions()}
      <Button variant="secondary" size="sm" onclick={openReciter}>
        <Headphones size={16} strokeWidth={1.75} />{t("quran.changeReciter")}
      </Button>
    {/snippet}
  </PageHeader>

  <div class="stack-lg">
    <section class="card listen-hero">
      <div class="hero-main">
        <span class="icon-box"><Headphones size={22} strokeWidth={1.75} /></span>
        <div class="grow">
          <div class="hero-title">{t("quran.listenPromptTitle")}</div>
          <p class="hero-text">{t("quran.listenPromptText")}</p>
        </div>
      </div>
      <div class="reciter-row">
        <div class="grow">
          <div class="section-label" style="margin:0">{t("quran.reciter")}</div>
          <div class="reciter-name">{reciter?.nameBn ?? t("quran.loadingReciters")}</div>
          <div class="reciter-meta">
            {#if reciter}<span lang="ar" dir="rtl">{reciter.nameAr}</span> · {styleLabel}{/if}
          </div>
        </div>
        <Button variant="secondary" size="sm" onclick={openReciter}>{t("quran.changeReciter")}</Button>
      </div>
      {#if reciter?.noteBn}<p class="hero-note">{reciter.noteBn}</p>{/if}
      {#if downloadCount > 0}
        <div class="offline-summary">
          <CircleCheck size={15} strokeWidth={2} />
          <span>{t("quran.downloadedSummary", { count: toBn(downloadCount), size: formatBytes(downloadBytes) })}</span>
        </div>
      {/if}
    </section>

    <section>
      <h2 class="section-title">{t("quran.surahs")}</h2>
      <SearchInput bind:value={filter} placeholder={t("quran.filterPlaceholder")} ariaLabel={t("quran.filterPlaceholder")} />

      {#if loading}
        <div class="listen-list" style="margin-top:12px">
          {#each Array(6) as _, i (i)}<div class="card"><Skeleton lines={2} height={12} /></div>{/each}
        </div>
      {:else if error}
        <div class="card empty" style="margin-top:12px">
          <TriangleAlert size={26} strokeWidth={1.75} />
          <p class="empty-title">{error}</p>
          <Button variant="secondary" onclick={() => void load()}>{t("common.retry")}</Button>
        </div>
      {:else if filtered.length === 0}
        <EmptyState title={t("search.noResults")} text={t("search.noResultsHint")} />
      {:else}
        <p class="hint count-line">{toBn(filtered.length)} / {toBn(surahs.length)} {t("quran.surahs")}</p>
        <div class="listen-list">
          {#each filtered as s (s.id)}
            <SurahListenRow
              surah={s}
              active={player.track?.reciterId === player.reciterId && player.track?.surahId === s.id}
              playing={player.track?.reciterId === player.reciterId && player.track?.surahId === s.id && player.playing}
              loading={player.track?.reciterId === player.reciterId && player.track?.surahId === s.id && player.loading}
              downloaded={Boolean(player.downloads[downloadKey(player.reciterId, s.id)])}
              downloadPercent={player.downloading[downloadKey(player.reciterId, s.id)] ?? -1}
              onplay={() => void play(s)}
              ondownload={() => void download(s)}
              onremove={() => (pendingRemove = s)}
            />
          {/each}
        </div>
      {/if}
    </section>

    <div class="listen-foot">
      <p class="foot-line"><Download size={14} strokeWidth={1.75} />{t("quran.offlineHint")}</p>
      <p class="foot-line source-note">{t("quran.audioSource")}</p>
    </div>
  </div>
</div>

<ReciterSheet open={reciterOpen} onclose={() => (reciterOpen = false)} />
<ConfirmDialog
  open={pendingRemove !== null}
  title={t("quran.downloadRemove")}
  message={t("quran.downloadRemoveConfirm")}
  confirmLabel={t("quran.downloadRemove")}
  danger={true}
  busy={removing}
  onconfirm={() => void confirmRemove()}
  onclose={() => (pendingRemove = null)}
/>

<style>
  .listen-page {
    max-width: 920px;
  }
  .listen-hero {
    display: flex;
    flex-direction: column;
    gap: 14px;
  }
  .hero-main {
    display: flex;
    align-items: flex-start;
    gap: 12px;
  }
  .hero-title {
    font-weight: 700;
    font-size: var(--type-h3);
    line-height: 1.5;
  }
  .hero-text {
    margin: 4px 0 0;
    font-size: var(--type-sm);
    line-height: 1.8;
    color: var(--text-muted);
  }
  .reciter-row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
    flex-wrap: wrap;
    padding-top: 14px;
    border-top: 1px solid var(--border);
  }
  .reciter-name {
    font-weight: 600;
    font-size: var(--type-body);
    line-height: 1.5;
  }
  .reciter-meta {
    font-size: var(--type-caption);
    color: var(--text-muted);
    line-height: 1.7;
  }
  .reciter-meta :global([lang="ar"]) {
    font-family: var(--font-arabic);
  }
  .hero-note {
    margin: 0;
    font-size: var(--type-caption);
    color: var(--text-muted);
  }
  .offline-summary {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    align-self: flex-start;
    padding: 5px 12px;
    border-radius: var(--radius-pill);
    background: var(--primary-soft);
    color: var(--primary);
    font-size: var(--type-caption);
    font-weight: 600;
  }
  .count-line {
    margin: 10px 0 8px;
  }
  .listen-list {
    display: flex;
    flex-direction: column;
    gap: 8px;
  }
  .listen-foot {
    display: flex;
    flex-direction: column;
    gap: 4px;
    padding-bottom: 6px;
  }
  .foot-line {
    display: flex;
    align-items: center;
    gap: 6px;
    margin: 0;
    font-size: var(--type-caption);
    color: var(--text-muted);
    line-height: 1.7;
  }
  .source-note {
    opacity: 0.85;
  }
  @media (max-width: 599px) {
    .listen-hero {
      padding: 15px;
    }
  }
</style>
