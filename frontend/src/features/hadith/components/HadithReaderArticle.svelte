<script lang="ts">
  import { BookOpen, Languages, Link2, ShieldCheck } from "lucide-svelte";
  import { t } from "../../../lib/i18n";
  import { toBn } from "../../../lib/i18n/format";
  import { gradeParts, gradeTone } from "../format";
  import { hadithReader } from "../state/reader.svelte";
  import HadithParagraphs from "./HadithParagraphs.svelte";
  import type { Hadith } from "../types";

  interface Props {
    hadith: Hadith;
  }

  let { hadith }: Props = $props();
  const grades = $derived(gradeParts(hadith.grade));
  const reference = $derived(hadith.reference || `${hadith.collectionName} ${toBn(hadith.hadithNumber)}`);
  const showArabic = $derived(hadithReader.showArabic && Boolean(hadith.textAr));
  const showBangla = $derived(hadithReader.showBangla);
  const bothShown = $derived((hadithReader.showArabic && Boolean(hadith.textAr)) && hadithReader.showBangla && Boolean(hadith.textBn));
</script>

<article
  class="card reader-article"
  style="--ar-size:{hadithReader.arabicPx}px; --bn-size:{hadithReader.banglaPx}px"
>
  {#if showArabic}
    <section class="text-section">
      <div class="section-head">
        <span class="section-tag"><BookOpen size={15} strokeWidth={1.75} />{t("hadith.arabicText")}</span>
      </div>
      <HadithParagraphs text={hadith.textAr} script="ar" />
    </section>
  {/if}

  {#if bothShown}
    <div class="ornament-divider" aria-hidden="true">
      <span></span><span class="ornament-star">✦</span><span></span>
    </div>
  {/if}

  {#if showBangla}
    <section class="text-section">
      <div class="section-head">
        <span class="section-tag"><Languages size={15} strokeWidth={1.75} />{t("hadith.banglaTranslation")}</span>
      </div>
      {#if hadith.textBn}
        <HadithParagraphs text={hadith.textBn} script="bn" />
      {:else}
        <p class="muted-line">{t("hadith.noBangla")}</p>
      {/if}
    </section>
  {/if}

  {#if !showArabic && !showBangla}
    <p class="muted-line">{t("hadith.nothingShown")}</p>
  {/if}

  <footer class="article-foot">
    <div class="foot-block">
      <span class="foot-label"><Link2 size={14} strokeWidth={1.75} />{t("hadith.reference")}</span>
      <span class="ref-pill">{reference}</span>
    </div>
    {#if grades.length > 0}
      <div class="foot-block">
        <span class="foot-label"><ShieldCheck size={14} strokeWidth={1.75} />{t("hadith.grade")}</span>
        <span class="grade-chips">
          {#each grades as g (g)}
            <span class="grade-chip {gradeTone(hadith.grade)}">{g}</span>
          {/each}
        </span>
      </div>
    {/if}
  </footer>
</article>

<style>
  .reader-article {
    display: flex;
    flex-direction: column;
    gap: 18px;
    padding: 24px 26px 20px;
  }
  .text-section {
    display: flex;
    flex-direction: column;
    gap: 12px;
  }
  .section-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 10px;
  }
  .section-tag {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    padding: 4px 11px;
    border-radius: var(--radius-pill);
    background: var(--surface-muted);
    color: var(--text-muted);
    font-size: var(--type-caption);
    font-weight: 600;
    letter-spacing: 0.01em;
  }
  .ornament-divider {
    display: flex;
    align-items: center;
    gap: 12px;
    color: var(--accent);
  }
  .ornament-divider span:first-child,
  .ornament-divider span:last-child {
    flex: 1;
    height: 1px;
    background: var(--border);
  }
  .ornament-star {
    font-size: 14px;
    line-height: 1;
  }
  .muted-line {
    margin: 0;
    color: var(--text-muted);
    font-size: var(--type-sm);
    line-height: 1.8;
  }
  .article-foot {
    display: flex;
    flex-direction: column;
    gap: 10px;
    margin-top: 4px;
    padding-top: 16px;
    border-top: 1px solid var(--border);
  }
  .foot-block {
    display: flex;
    align-items: center;
    gap: 8px;
    flex-wrap: wrap;
  }
  .foot-label {
    display: inline-flex;
    align-items: center;
    gap: 5px;
    font-size: var(--type-caption);
    font-weight: 600;
    color: var(--text-muted);
    flex-shrink: 0;
  }
  .ref-pill {
    display: inline-flex;
    align-items: center;
    padding: 4px 12px;
    border-radius: var(--radius-pill);
    background: var(--accent-soft);
    color: var(--accent-foreground);
    font-size: var(--type-caption);
    font-weight: 600;
    line-height: 1.6;
  }
  .grade-chips {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    flex-wrap: wrap;
  }
  .grade-chip {
    display: inline-flex;
    align-items: center;
    padding: 4px 10px;
    border-radius: var(--radius-pill);
    font-size: var(--type-caption);
    font-weight: 600;
    line-height: 1.6;
  }
  .grade-chip.primary {
    background: var(--primary-soft);
    color: var(--primary);
  }
  .grade-chip.accent {
    background: var(--accent-soft);
    color: var(--accent-foreground);
  }
  .grade-chip.warning {
    background: var(--danger-soft);
    color: var(--danger);
  }
  @media (max-width: 599px) {
    .reader-article {
      padding: 16px 15px 14px;
      gap: 14px;
    }
  }
</style>
