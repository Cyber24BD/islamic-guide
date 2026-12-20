<script lang="ts">
  import { excerptText, segmentScripts, splitParagraphs, type HadithScript } from "../format";

  interface Props {
    text: string;
    script: HadithScript;
    compact?: boolean;
    maxChars?: number;
  }

  let { text, script, compact = false, maxChars = 260 }: Props = $props();

  const paragraphs = $derived.by(() => {
    if (!text) return [];
    if (compact) {
      const ex = excerptText(text, script, maxChars);
      return ex ? [ex] : [];
    }
    return splitParagraphs(text, script);
  });

  function segments(para: string) {
    return script === "bn" ? segmentScripts(para) : [{ text: para, arabic: false }];
  }
</script>

<div class="hadith-para-list {script} {compact ? 'compact' : ''}">
  {#each paragraphs as para, i (i)}
    <p class="hadith-para {script}">
      {#each segments(para) as seg, j (j)}
        {#if script === "bn" && seg.arabic}<span class="inline-ar" lang="ar" dir="rtl">{seg.text}</span>{:else}{seg.text}{/if}
      {/each}
    </p>
  {/each}
</div>

<style>
  .hadith-para-list {
    display: flex;
    flex-direction: column;
    gap: 14px;
    min-width: 0;
  }
  .hadith-para-list.compact {
    gap: 0;
  }
  .hadith-para {
    margin: 0;
    color: var(--text);
    word-break: break-word;
    overflow-wrap: anywhere;
  }
  .hadith-para.ar {
    font-family: var(--font-arabic);
    font-size: var(--ar-size, 2.05rem);
    line-height: 2.15;
    text-align: right;
    direction: rtl;
    letter-spacing: 0;
  }
  .hadith-para.bn {
    font-size: var(--bn-size, 1.55rem);
    line-height: 2;
    text-align: start;
    color: var(--text);
  }
  .compact .hadith-para.ar {
    font-size: var(--ar-size, 1.45rem);
    line-height: 2.05;
  }
  .compact .hadith-para.bn {
    font-size: var(--type-sm);
    line-height: 1.9;
    color: var(--text-muted);
  }
  .inline-ar {
    font-family: var(--font-arabic);
    font-size: 1.14em;
    line-height: 1.85;
    font-weight: 500;
    color: var(--primary);
    direction: rtl;
    unicode-bidi: isolate;
    padding-inline: 1px;
  }
</style>
