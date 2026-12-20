<script lang="ts">
  import { ChevronRight, Landmark } from "lucide-svelte";
  import { t } from "../../../lib/i18n";
  import type { SurahHighlight } from "../types";

  interface Props {
    highlights: SurahHighlight[];
    onopen: (ayah: number) => void;
  }

  let { highlights, onopen }: Props = $props();

  function startAyah(range: string): number {
    const m = (range || "").match(/\d+/);
    return m ? Math.max(1, Number(m[0])) : 1;
  }
</script>

{#if highlights.length > 0}
  <section class="card highlights-card">
    <div class="highlights-head">
      <div class="row" style="gap:8px">
        <span class="hl-icon"><Landmark size={19} strokeWidth={1.75} /></span>
        <h2 class="hl-title">{t("quran.surahInfoHighlights")}</h2>
      </div>
      <span class="hint">{t("quran.surahInfoHighlightsHint")}</span>
    </div>
    <div class="highlight-list">
      {#each highlights as h, i (i)}
        <button type="button" class="highlight-row" onclick={() => onopen(startAyah(h.ayah))}>
          <span class="hl-range">{t("quran.surahInfoAyahRange", { range: h.ayah.replace(/\d/g, (d) => "০১২৩৪৫৬৭৮৯"[Number(d)]) })}</span>
          <span class="hl-body">
            <span class="hl-row-title">{h.titleBn}</span>
            <span class="hl-note">{h.noteBn}</span>
          </span>
          <span class="hl-arrow"><ChevronRight size={17} strokeWidth={1.75} /></span>
        </button>
      {/each}
    </div>
  </section>
{/if}

<style>
  .highlights-card {
    display: flex;
    flex-direction: column;
    gap: 12px;
  }
  .highlights-head {
    display: flex;
    align-items: flex-end;
    justify-content: space-between;
    gap: 10px;
    flex-wrap: wrap;
  }
  .hl-icon {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 36px;
    height: 36px;
    border-radius: var(--radius-md);
    background: var(--accent-soft);
    color: var(--accent-foreground);
    flex-shrink: 0;
  }
  .hl-title {
    margin: 0;
    font-size: var(--type-h3);
    font-weight: 700;
  }
  .highlight-list {
    display: flex;
    flex-direction: column;
    gap: 8px;
  }
  .highlight-row {
    display: flex;
    align-items: flex-start;
    gap: 11px;
    width: 100%;
    padding: 12px;
    text-align: start;
    background: var(--surface-muted);
    border: 1px solid transparent;
    border-radius: var(--radius-md);
    color: var(--text);
    transition: background var(--transition-fast), border-color var(--transition-fast);
  }
  .highlight-row:hover {
    background: var(--primary-soft);
    border-color: var(--primary);
  }
  .hl-range {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    flex-shrink: 0;
    padding: 4px 10px;
    border-radius: var(--radius-pill);
    background: var(--primary);
    color: var(--primary-foreground);
    font-size: 11px;
    font-weight: 700;
    line-height: 1.6;
    white-space: nowrap;
  }
  .hl-body {
    flex: 1;
    min-width: 0;
    display: flex;
    flex-direction: column;
    gap: 3px;
  }
  .hl-row-title {
    font-weight: 700;
    font-size: var(--type-sm);
    line-height: 1.6;
  }
  .hl-note {
    font-size: var(--type-caption);
    color: var(--text-muted);
    line-height: 1.8;
  }
  .hl-arrow {
    display: inline-flex;
    align-items: center;
    color: var(--text-muted);
    flex-shrink: 0;
    margin-top: 2px;
  }
  .highlight-row:hover .hl-arrow {
    color: var(--primary);
  }
  @media (max-width: 520px) {
    .highlight-row {
      flex-wrap: wrap;
      padding: 10px 11px;
    }
    .hl-arrow {
      display: none;
    }
  }
</style>
