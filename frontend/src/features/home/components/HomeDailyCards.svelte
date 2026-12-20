<script lang="ts">
  import { ArrowUpRight, BookOpenText, ScrollText } from "lucide-svelte";
  import { t } from "../../../lib/i18n";
  import { app } from "../../../lib/stores/app.svelte";
  import { toBn } from "../../../lib/i18n/format";
  import ArabicText from "../../../lib/ui/text/ArabicText.svelte";
  import type { HomeDaily } from "../types";

  let { daily }: { daily: HomeDaily } = $props();

  function openAyah() {
    app.navigate("quran.surah", { surah: daily.ayah.surah, ayah: daily.ayah.ayah });
  }
  function openHadith() {
    app.navigate("hadith.reader", { collectionId: daily.hadith.collectionId, number: daily.hadith.hadithNumber });
  }
</script>

<div class="daily-grid">
  <article class="card daily-card">
    <header class="row-between">
      <span class="row daily-label"><BookOpenText size={16} strokeWidth={1.75} />{t("home.dailyAyah")}</span>
      <span class="badge badge-accent">{daily.ayah.surahNameBn} · {toBn(daily.ayah.ayah)}</span>
    </header>
    <ArabicText text={daily.ayah.textAr} size="sm" class="daily-ar" />
    <p class="daily-bn">{daily.ayah.textBn}</p>
    <footer class="row-between daily-foot">
      <span class="hint">{daily.ayah.reference}</span>
      <button type="button" class="link-btn" onclick={openAyah}>{t("home.openQuran")}<ArrowUpRight size={14} strokeWidth={2} /></button>
    </footer>
  </article>

  <article class="card daily-card">
    <header class="row-between">
      <span class="row daily-label"><ScrollText size={16} strokeWidth={1.75} />{t("home.dailyHadith")}</span>
      <span class="badge badge-primary">{daily.hadith.collectionName}</span>
    </header>
    <p class="daily-bn daily-hadith">{daily.hadith.textBn}</p>
    <footer class="row-between daily-foot">
      <span class="hint">{daily.hadith.reference}</span>
      <button type="button" class="link-btn" onclick={openHadith}>{t("daily.openInHadith")}<ArrowUpRight size={14} strokeWidth={2} /></button>
    </footer>
  </article>
</div>

<style>
  .daily-grid {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 12px;
  }
  .daily-card {
    display: flex;
    flex-direction: column;
    gap: 10px;
    min-width: 0;
  }
  .daily-label {
    gap: 7px;
    font-size: var(--type-caption);
    font-weight: 600;
    color: var(--primary);
  }
  :global(.daily-ar) {
    color: var(--text);
  }
  .daily-bn {
    margin: 0;
    font-size: var(--type-sm);
    line-height: 1.9;
    color: var(--text);
  }
  .daily-hadith {
    min-height: 72px;
  }
  .daily-foot {
    margin-top: auto;
    padding-top: 8px;
    border-top: 1px solid var(--border);
    gap: 8px;
  }
  .daily-foot .hint {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  @media (max-width: 699px) {
    .daily-grid {
      grid-template-columns: minmax(0, 1fr);
    }
    .daily-hadith {
      min-height: 0;
    }
  }
</style>
