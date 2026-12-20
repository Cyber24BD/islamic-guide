<script lang="ts">
  import { Quote, Sparkles } from "lucide-svelte";
  import { t } from "../../../lib/i18n";
  import type { SurahInfo } from "../types";

  interface Props {
    info: SurahInfo;
  }

  let { info }: Props = $props();
</script>

<section class="card theme-card">
  <div class="theme-head">
    <span class="theme-icon"><Quote size={18} strokeWidth={1.75} /></span>
    <h2 class="theme-title">{t("quran.surahInfoTheme")}</h2>
  </div>
  <p class="theme-text">{info.centralThemeBn}</p>

  {#if info.topics.length > 0}
    <div class="topics-block">
      <span class="topics-label"><Sparkles size={14} strokeWidth={1.75} />{t("quran.surahInfoTopics")}</span>
      <div class="topic-grid">
        {#each info.topics as topic, i (i)}
          <span class="topic-chip"><span class="topic-num">{i + 1}</span>{topic}</span>
        {/each}
      </div>
    </div>
  {/if}
</section>

<style>
  .theme-card {
    display: flex;
    flex-direction: column;
    gap: 12px;
    border-inline-start: 4px solid var(--primary);
  }
  .theme-head {
    display: flex;
    align-items: center;
    gap: 8px;
  }
  .theme-icon {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 34px;
    height: 34px;
    border-radius: var(--radius-sm);
    background: var(--primary-soft);
    color: var(--primary);
  }
  .theme-title {
    margin: 0;
    font-size: var(--type-h3);
    font-weight: 700;
  }
  .theme-text {
    margin: 0;
    font-size: var(--type-body);
    line-height: 2.05;
    color: var(--text);
    white-space: pre-line;
  }
  .topics-block {
    display: flex;
    flex-direction: column;
    gap: 8px;
    padding-top: 12px;
    border-top: 1px solid var(--border);
  }
  .topics-label {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    font-size: var(--type-caption);
    font-weight: 700;
    color: var(--text-muted);
  }
  .topic-grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(220px, 1fr));
    gap: 8px;
  }
  .topic-chip {
    display: flex;
    align-items: flex-start;
    gap: 8px;
    padding: 9px 11px;
    border-radius: var(--radius-md);
    background: var(--surface-muted);
    color: var(--text);
    font-size: var(--type-sm);
    line-height: 1.7;
  }
  .topic-num {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 21px;
    height: 21px;
    flex-shrink: 0;
    margin-top: 1px;
    border-radius: 50%;
    background: var(--accent-soft);
    color: var(--accent-foreground);
    font-size: 11px;
    font-weight: 700;
  }
</style>
