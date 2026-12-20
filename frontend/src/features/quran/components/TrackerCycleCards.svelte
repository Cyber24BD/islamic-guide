<script lang="ts">
  import { BookOpenCheck, Headphones } from "lucide-svelte";
  import { t } from "../../../lib/i18n";
  import { formatDateBn, toBn } from "../../../lib/i18n/format";
  import ProgressRing from "../../../lib/ui/data/ProgressRing.svelte";
  import type { TrackerCurrent, TrackerCycle } from "../types";

  interface Props {
    current: TrackerCurrent;
  }
  interface Panel {
    mode: "reading" | "listening";
    label: string;
    cycle: TrackerCycle;
    tone: "primary" | "accent";
  }

  let { current }: Props = $props();
  const panels = $derived<Panel[]>([
    { mode: "reading", label: t("quran.trackerReading"), cycle: current.reading, tone: "primary" },
    { mode: "listening", label: t("quran.trackerListening"), cycle: current.listening, tone: "accent" },
  ]);
</script>

<div class="tracker-grid-2">
  {#each panels as p (p.mode)}
    <section class="card cycle-card">
      <ProgressRing value={p.cycle.percent} size={104} stroke={9} tone={p.tone}>
        <span class="cc-pct">{toBn(Math.round(p.cycle.percent))}%</span>
        <span class="cc-sub">{toBn(p.cycle.completedSurahs)}/{toBn(p.cycle.totalSurahs)}</span>
      </ProgressRing>
      <div class="cc-info">
        <div class="cc-label">
          {#if p.mode === "listening"}<Headphones size={17} strokeWidth={1.75} />{:else}<BookOpenCheck size={17} strokeWidth={1.75} />{/if}
          {p.label}
          <span class="chip">{t("quran.trackerCycleNo", { n: toBn(p.cycle.cycleId) })}</span>
        </div>
        <div class="cc-progress">{t("quran.trackerSurahsProgress", { done: toBn(p.cycle.completedSurahs), total: toBn(p.cycle.totalSurahs) })}</div>
        <div class="cc-meta">{t("quran.trackerTargetDays", { days: toBn(p.cycle.targetDays) })}</div>
        <div class="cc-meta">
          {p.cycle.startedAt ? t("quran.trackerStarted", { date: formatDateBn(p.cycle.startedAt.slice(0, 10)) }) : t("quran.trackerNotStarted")}
        </div>
      </div>
    </section>
  {/each}
</div>

<style>
  .tracker-grid-2 {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 12px;
  }
  .cycle-card {
    display: flex;
    align-items: center;
    gap: 16px;
  }
  .cc-pct {
    font-weight: 700;
    font-size: var(--type-body);
    line-height: 1.1;
  }
  .cc-sub {
    font-size: 11px;
    color: var(--text-muted);
    font-variant-numeric: tabular-nums;
  }
  .cc-info {
    flex: 1;
    min-width: 0;
    display: flex;
    flex-direction: column;
    gap: 3px;
  }
  .cc-label {
    display: flex;
    align-items: center;
    gap: 6px;
    flex-wrap: wrap;
    font-weight: 700;
    font-size: var(--type-h3);
    line-height: 1.4;
  }
  .cc-progress {
    font-size: var(--type-sm);
    font-weight: 600;
  }
  .cc-meta {
    font-size: var(--type-caption);
    color: var(--text-muted);
    line-height: 1.6;
  }
  @media (max-width: 799px) {
    .tracker-grid-2 {
      grid-template-columns: minmax(0, 1fr);
    }
  }
  @media (max-width: 520px) {
    .cycle-card {
      padding: 14px;
      gap: 12px;
    }
  }
</style>
