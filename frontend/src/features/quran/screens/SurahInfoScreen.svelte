<script lang="ts">
  import { onMount } from "svelte";
  import { ArrowRight, BookOpen, TriangleAlert } from "lucide-svelte";
  import { getSurahInfo } from "../../../lib/api/quran";
  import { errorText } from "../../../lib/api/errors";
  import { t } from "../../../lib/i18n";
  import { app } from "../../../lib/stores/app.svelte";
  import Button from "../../../lib/ui/forms/Button.svelte";
  import PageHeader from "../../../lib/ui/layout/PageHeader.svelte";
  import Skeleton from "../../../lib/ui/layout/Skeleton.svelte";
  import type { RouteParams } from "../../../lib/routing/types";
  import SurahInfoExtras from "../components/SurahInfoExtras.svelte";
  import SurahInfoHero from "../components/SurahInfoHero.svelte";
  import SurahInfoHighlights from "../components/SurahInfoHighlights.svelte";
  import SurahInfoNuzul from "../components/SurahInfoNuzul.svelte";
  import SurahInfoTheme from "../components/SurahInfoTheme.svelte";
  import type { SurahInfo } from "../types";

  let { params = {} }: { params?: RouteParams } = $props();
  const surahId = $derived(Number(params.surah) || 1);

  let info = $state<SurahInfo | null>(null);
  let loading = $state(true);
  let error = $state("");

  async function load(): Promise<void> {
    loading = true;
    error = "";
    try {
      info = (await getSurahInfo(surahId)) as SurahInfo;
    } catch (e) {
      error = errorText(e);
      info = null;
    } finally {
      loading = false;
    }
  }

  onMount(() => {
    void load();
  });

  function readSurah(): void {
    app.navigate("quran.surah", { surah: surahId });
  }

  function openHighlight(ayah: number): void {
    app.navigate("quran.surah", { surah: surahId, ayah });
  }
</script>

<div class="page info-page">
  <PageHeader
    title={info ? `${info.nameBn} · ${t("quran.surahInfo")}` : t("quran.surahInfoTitle")}
    subtitle={info ? `${info.nameAr} — ${info.meaningBn}` : t("quran.surahInfoSubtitle")}
    back={true}
    onback={() => app.goBack()}
  >
    {#snippet actions()}
      {#if info}
        <Button variant="secondary" size="sm" onclick={readSurah}>
          <BookOpen size={15} strokeWidth={1.75} />{t("quran.surahInfoRead")}
        </Button>
      {/if}
    {/snippet}
  </PageHeader>

  {#if loading && !info}
    <div class="stack-lg">
      <div class="card"><Skeleton lines={5} height={16} /></div>
      <div class="grid-2">
        <div class="card"><Skeleton lines={4} /></div>
        <div class="card"><Skeleton lines={4} /></div>
      </div>
    </div>
  {:else if error && !info}
    <div class="card empty">
      <TriangleAlert size={28} strokeWidth={1.75} />
      <p class="empty-title">{error || t("quran.surahInfoNotFound")}</p>
      <Button variant="secondary" onclick={() => void load()}>{t("common.retry")}</Button>
    </div>
  {:else if info}
    <div class="info-sections">
      <SurahInfoHero {info} />
      <SurahInfoTheme {info} />
      <SurahInfoNuzul {info} />
      <SurahInfoHighlights highlights={info.highlights} onopen={openHighlight} />
      <SurahInfoExtras {info} />

      <div class="info-footer">
        <Button variant="primary" onclick={readSurah}>
          <BookOpen size={16} strokeWidth={1.75} />{t("quran.surahInfoRead")}
          <ArrowRight size={15} strokeWidth={2} />
        </Button>
      </div>
    </div>
  {/if}
</div>

<style>
  .info-page {
    max-width: 920px;
  }
  .info-sections {
    display: flex;
    flex-direction: column;
    gap: 16px;
  }
  .info-footer {
    display: flex;
    justify-content: center;
    padding: 6px 0 10px;
  }
</style>
