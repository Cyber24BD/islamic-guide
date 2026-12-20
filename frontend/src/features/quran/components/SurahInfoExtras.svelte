<script lang="ts">
  import { BookOpenCheck, Info, Lightbulb, Users } from "lucide-svelte";
  import { t } from "../../../lib/i18n";
  import type { SurahInfo } from "../types";

  interface Props {
    info: SurahInfo;
  }

  let { info }: Props = $props();
</script>

<div class="extras-stack">
  {#if info.stories.length > 0}
    <section class="card">
      <div class="row" style="gap:8px;margin-bottom:10px">
        <span class="extra-icon"><Users size={18} strokeWidth={1.75} /></span>
        <h2 class="extra-title">{t("quran.surahInfoStories")}</h2>
      </div>
      <div class="story-chips">
        {#each info.stories as s, i (i)}
          <span class="story-chip">{s}</span>
        {/each}
      </div>
    </section>
  {/if}

  {#if info.lessons.length > 0}
    <section class="card">
      <div class="row" style="gap:8px;margin-bottom:10px">
        <span class="extra-icon accent"><Lightbulb size={18} strokeWidth={1.75} /></span>
        <h2 class="extra-title">{t("quran.surahInfoLessons")}</h2>
      </div>
      <ol class="lesson-list">
        {#each info.lessons as lesson, i (i)}
          <li class="lesson-item">
            <span class="lesson-num">{i + 1}</span>
            <span class="lesson-text">{lesson}</span>
          </li>
        {/each}
      </ol>
    </section>
  {/if}

  {#if info.noteBn}
    <section class="card note-card">
      <div class="row" style="gap:8px;margin-bottom:6px">
        <span class="extra-icon note"><BookOpenCheck size={18} strokeWidth={1.75} /></span>
        <h2 class="extra-title">{t("quran.surahInfoNote")}</h2>
      </div>
      <p class="note-text"><span class="note-inline"><Info size={14} strokeWidth={1.75} /></span>{info.noteBn}</p>
    </section>
  {/if}
</div>

<style>
  .extras-stack {
    display: flex;
    flex-direction: column;
    gap: 14px;
  }
  .extra-icon {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 34px;
    height: 34px;
    flex-shrink: 0;
    border-radius: var(--radius-sm);
    background: var(--primary-soft);
    color: var(--primary);
  }
  .extra-icon.accent {
    background: var(--accent-soft);
    color: var(--accent-foreground);
  }
  .extra-icon.note {
    background: var(--surface-muted);
    color: var(--text-muted);
  }
  .extra-title {
    margin: 0;
    font-size: var(--type-h3);
    font-weight: 700;
  }
  .story-chips {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
  }
  .story-chip {
    display: inline-flex;
    align-items: center;
    padding: 7px 12px;
    border-radius: var(--radius-pill);
    background: var(--primary-soft);
    color: var(--primary);
    font-size: var(--type-caption);
    font-weight: 600;
    line-height: 1.6;
  }
  .lesson-list {
    margin: 0;
    padding: 0;
    list-style: none;
    display: flex;
    flex-direction: column;
    gap: 9px;
  }
  .lesson-item {
    display: flex;
    align-items: flex-start;
    gap: 10px;
    padding: 10px 12px;
    border-radius: var(--radius-md);
    background: var(--surface-muted);
  }
  .lesson-num {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 24px;
    height: 24px;
    flex-shrink: 0;
    border-radius: 50%;
    background: var(--accent-soft);
    color: var(--accent-foreground);
    font-size: var(--type-caption);
    font-weight: 700;
  }
  .lesson-text {
    font-size: var(--type-sm);
    line-height: 1.85;
    color: var(--text);
  }
  .note-card {
    background: var(--surface-muted);
  }
  .note-text {
    margin: 0;
    font-size: var(--type-caption);
    line-height: 1.9;
    color: var(--text-muted);
  }
  .note-inline {
    display: inline;
    vertical-align: -2px;
    margin-inline-end: 5px;
    color: var(--accent);
  }
</style>
