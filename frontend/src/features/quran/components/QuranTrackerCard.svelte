<script lang="ts">
  import { onMount } from "svelte";
  import { ArrowUpRight, BookOpenCheck, CalendarDays, Headphones, History } from "lucide-svelte";
  import { t } from "../../../lib/i18n";
  import { formatDateBn, toBn } from "../../../lib/i18n/format";
  import { app } from "../../../lib/stores/app.svelte";
  import Button from "../../../lib/ui/forms/Button.svelte";
  import ProgressRing from "../../../lib/ui/data/ProgressRing.svelte";
  import Skeleton from "../../../lib/ui/layout/Skeleton.svelte";
  import { tracker } from "../state/tracker.svelte";
  import type { TrackerCycle } from "../types";

  interface Panel {
    mode: "reading" | "listening";
    label: string;
    cycle: TrackerCycle;
    count: number;
    days: number;
    goal: number;
    tone: "primary" | "accent";
  }

  onMount(() => tracker.init());

  const data = $derived(tracker.data);
  const panels = $derived.by((): Panel[] => {
    const d = tracker.data;
    if (!d) return [];
    return [
      {
        mode: "reading",
        label: t("quran.trackerReading"),
        cycle: d.current.reading,
        count: d.thisMonth.reading,
        days: d.thisMonth.readingDays,
        goal: d.settings.readingMonthlyGoal,
        tone: "primary",
      },
      {
        mode: "listening",
        label: t("quran.trackerListening"),
        cycle: d.current.listening,
        count: d.thisMonth.listening,
        days: d.thisMonth.listeningDays,
        goal: d.settings.listeningMonthlyGoal,
        tone: "accent",
      },
    ];
  });

  function goalPercent(count: number, goal: number): number {
    if (goal <= 0) return 0;
    return Math.max(0, Math.min(100, Math.round((count / goal) * 100)));
  }
</script>

<section class="qt-card card">
  <header class="qt-head">
    <span class="qt-icon"><BookOpenCheck size={21} strokeWidth={1.75} /></span>
    <div class="grow">
      <h2 class="qt-title">{t("quran.trackerTitle")}</h2>
      <p class="qt-sub">{t("quran.trackerSubtitleShort")}</p>
    </div>
    <Button variant="secondary" size="sm" onclick={() => app.navigate("quran.tracker")}>
      {t("quran.trackerOpen")}<ArrowUpRight size={15} strokeWidth={2} />
    </Button>
  </header>

  {#if !data && tracker.loading}
    <div class="qt-loading"><Skeleton lines={2} height={16} /></div>
  {:else if data}
    <div class="qt-panels">
      {#each panels as p (p.mode)}
        <div class="qt-panel">
          <ProgressRing value={p.cycle.percent} size={96} stroke={8} tone={p.tone}>
            <span class="qt-ring-pct">{toBn(Math.round(p.cycle.percent))}%</span>
            <span class="qt-ring-sub">{toBn(p.cycle.completedSurahs)}/{toBn(p.cycle.totalSurahs)}</span>
          </ProgressRing>
          <div class="qt-panel-body">
            <div class="qt-panel-head">
              <span class="qt-panel-label">
                {#if p.mode === "listening"}<Headphones size={15} strokeWidth={1.75} />{:else}<BookOpenCheck size={15} strokeWidth={1.75} />{/if}
                {p.label}
              </span>
              <span class="chip">{t("quran.trackerCycleNo", { n: toBn(p.cycle.cycleId) })}</span>
            </div>
            <div class="qt-progress-line">
              {t("quran.trackerSurahsProgress", { done: toBn(p.cycle.completedSurahs), total: toBn(p.cycle.totalSurahs) })}
            </div>
            <div class="qt-month-line">
              <span>
                {t("quran.trackerThisMonth")}:
                <strong>{t("quran.trackerGoalCount", { count: toBn(p.count), goal: p.goal > 0 ? toBn(p.goal) : "—" })}</strong>
              </span>
              {#if p.days > 0}<span class="qt-days">{t("quran.trackerDaysSpent", { days: toBn(p.days) })}</span>{/if}
            </div>
            {#if p.goal > 0}
              <div
                class="qt-bar"
                role="progressbar"
                aria-label="{p.label} {t('quran.trackerThisMonth')}"
                aria-valuemin="0"
                aria-valuemax="100"
                aria-valuenow={goalPercent(p.count, p.goal)}
              >
                <span class="qt-bar-fill {p.mode}" style="width:{goalPercent(p.count, p.goal)}%"></span>
              </div>
            {:else}
              <div class="qt-no-goal">{t("quran.trackerNoGoal")}</div>
            {/if}
            <div class="qt-target">
              {p.cycle.startedAt ? t("quran.trackerStarted", { date: formatDateBn(p.cycle.startedAt.slice(0, 10)) }) : t("quran.trackerNotStarted")}
              · {t("quran.trackerTargetDays", { days: toBn(p.cycle.targetDays) })}
            </div>
          </div>
        </div>
      {/each}
    </div>
    <footer class="qt-foot">
      <span class="qt-chip">
        <CalendarDays size={14} strokeWidth={1.75} />
        {t("quran.trackerThisYear")}: <strong>{toBn(data.thisYear.total)}</strong> {t("quran.trackerKhatms")}
      </span>
      <span class="qt-chip">
        <History size={14} strokeWidth={1.75} />
        {t("quran.trackerLifetime")}: <strong>{toBn(data.lifetime.total)}</strong> {t("quran.trackerKhatms")}
      </span>
    </footer>
  {:else if tracker.error}
    <div class="qt-error">
      <span>{tracker.error}</span>
      <Button variant="secondary" size="sm" onclick={() => void tracker.load(0, 0)}>{t("common.retry")}</Button>
    </div>
  {/if}
</section>

<style>
  .qt-card {
    display: flex;
    flex-direction: column;
    gap: 16px;
    background: linear-gradient(135deg, var(--accent-soft) 0%, var(--surface) 46%, var(--primary-soft) 100%);
  }
  .qt-head {
    display: flex;
    align-items: center;
    gap: 12px;
    flex-wrap: wrap;
  }
  .qt-icon {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 42px;
    height: 42px;
    flex-shrink: 0;
    border-radius: var(--radius-md);
    background: var(--primary);
    color: var(--primary-foreground);
  }
  .qt-title {
    margin: 0;
    font-size: var(--type-h3);
    font-weight: 700;
    line-height: 1.4;
  }
  .qt-sub {
    margin: 2px 0 0;
    font-size: var(--type-caption);
    color: var(--text-muted);
  }
  .qt-loading {
    padding: 8px 0;
  }
  .qt-panels {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 12px;
  }
  .qt-panel {
    display: flex;
    align-items: center;
    gap: 14px;
    padding: 14px;
    background: var(--surface);
    border: 1px solid var(--border);
    border-radius: var(--radius-md);
  }
  .qt-panel-body {
    flex: 1;
    min-width: 0;
    display: flex;
    flex-direction: column;
    gap: 4px;
  }
  .qt-ring-pct {
    font-weight: 700;
    font-size: var(--type-body);
    line-height: 1.1;
  }
  .qt-ring-sub {
    font-size: 11px;
    color: var(--text-muted);
    font-variant-numeric: tabular-nums;
  }
  .qt-panel-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
    flex-wrap: wrap;
  }
  .qt-panel-label {
    display: inline-flex;
    align-items: center;
    gap: 5px;
    font-weight: 700;
    font-size: var(--type-sm);
  }
  .qt-progress-line {
    font-size: var(--type-caption);
    color: var(--text-muted);
  }
  .qt-month-line {
    display: flex;
    align-items: center;
    gap: 8px;
    flex-wrap: wrap;
    font-size: var(--type-caption);
    color: var(--text-muted);
  }
  .qt-month-line strong {
    color: var(--text);
    font-variant-numeric: tabular-nums;
  }
  .qt-days {
    color: var(--text-muted);
  }
  .qt-bar {
    height: 7px;
    margin-top: 2px;
    border-radius: var(--radius-pill);
    background: var(--surface-muted);
    overflow: hidden;
  }
  .qt-bar-fill {
    display: block;
    height: 100%;
    border-radius: var(--radius-pill);
    transition: width var(--transition-med);
  }
  .qt-bar-fill.reading {
    background: var(--primary);
  }
  .qt-bar-fill.listening {
    background: var(--accent);
  }
  .qt-no-goal {
    font-size: var(--type-caption);
    color: var(--text-muted);
  }
  .qt-target {
    font-size: 11px;
    color: var(--text-muted);
    line-height: 1.6;
  }
  .qt-foot {
    display: flex;
    align-items: center;
    gap: 8px;
    flex-wrap: wrap;
  }
  .qt-chip {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    padding: 5px 12px;
    border-radius: var(--radius-pill);
    background: var(--surface);
    border: 1px solid var(--border);
    font-size: var(--type-caption);
    color: var(--text-muted);
  }
  .qt-chip strong {
    color: var(--text);
    font-variant-numeric: tabular-nums;
  }
  .qt-error {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 10px;
    font-size: var(--type-caption);
    color: var(--text-muted);
  }
  @media (max-width: 760px) {
    .qt-panels {
      grid-template-columns: minmax(0, 1fr);
    }
  }
  @media (max-width: 480px) {
    .qt-panel {
      padding: 12px;
      gap: 10px;
    }
    .qt-head :global(button) {
      width: 100%;
    }
  }
</style>
