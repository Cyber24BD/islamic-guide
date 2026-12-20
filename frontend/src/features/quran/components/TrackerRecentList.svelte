<script lang="ts">
  import { BookOpenCheck, Clock, Headphones, History } from "lucide-svelte";
  import { t } from "../../../lib/i18n";
  import { formatDateBn, toBn } from "../../../lib/i18n/format";
  import type { KhatmCompletion } from "../types";

  interface Props {
    recent: KhatmCompletion[];
  }

  let { recent }: Props = $props();

  function modeLabel(mode: string): string {
    return mode === "listening" ? t("quran.trackerListening") : t("quran.trackerReading");
  }
</script>

<section class="card">
  <h2 class="card-title"><History size={17} strokeWidth={1.75} />{t("quran.trackerRecent")}</h2>
  {#if recent.length === 0}
    <p class="muted-line">{t("quran.trackerNoRecent")}</p>
  {:else}
    <div class="recent-list">
      {#each recent as c (c.id)}
        <div class="recent-row">
          <span class="mode-badge {c.mode}">
            {#if c.mode === "listening"}<Headphones size={14} strokeWidth={1.75} />{:else}<BookOpenCheck size={14} strokeWidth={1.75} />{/if}
            {modeLabel(c.mode)}
          </span>
          <span class="recent-date">{formatDateBn(c.completedAt.slice(0, 10))}</span>
          <span class="recent-days">{t("quran.trackerDaysSpent", { days: toBn(c.durationDays) })}</span>
        </div>
      {/each}
    </div>
  {/if}
</section>

<p class="auto-hint"><Clock size={14} strokeWidth={1.75} />{t("quran.trackerAutoHint")}</p>

<style>
  .card-title {
    display: inline-flex;
    align-items: center;
    gap: 7px;
    margin: 0 0 10px;
    font-size: var(--type-h3);
    font-weight: 600;
  }
  .muted-line {
    margin: 0;
    font-size: var(--type-caption);
    color: var(--text-muted);
    line-height: 1.7;
  }
  .recent-list {
    display: flex;
    flex-direction: column;
    gap: 6px;
  }
  .recent-row {
    display: flex;
    align-items: center;
    gap: 10px;
    flex-wrap: wrap;
    padding: 8px 10px;
    background: var(--surface-muted);
    border-radius: var(--radius-sm);
    font-size: var(--type-caption);
  }
  .mode-badge {
    display: inline-flex;
    align-items: center;
    gap: 5px;
    padding: 3px 9px;
    border-radius: var(--radius-pill);
    font-weight: 600;
  }
  .mode-badge.reading {
    background: var(--primary-soft);
    color: var(--primary);
  }
  .mode-badge.listening {
    background: var(--accent-soft);
    color: var(--accent-foreground);
  }
  .recent-date {
    color: var(--text);
    font-weight: 600;
  }
  .recent-days {
    margin-inline-start: auto;
    color: var(--text-muted);
  }
  .auto-hint {
    display: flex;
    align-items: flex-start;
    gap: 7px;
    margin: 0;
    font-size: var(--type-caption);
    color: var(--text-muted);
    line-height: 1.7;
  }
  .auto-hint :global(svg) {
    flex-shrink: 0;
    margin-top: 3px;
  }
</style>
