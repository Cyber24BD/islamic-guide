<script lang="ts">
  import { ArrowUpRight } from "lucide-svelte";
  import { t } from "../../../lib/i18n";
  import { toBn } from "../../../lib/i18n/format";
  import { app } from "../../../lib/stores/app.svelte";
  import ProgressRing from "../../../lib/ui/data/ProgressRing.svelte";
  import type { WorshipSummary } from "../types";

  let { summary }: { summary: WorshipSummary | null } = $props();

  const percent = $derived(
    summary && summary.farzTotal > 0 ? Math.min(100, (summary.farzDone / summary.farzTotal) * 100) : 0,
  );
</script>

<section class="card ibadah-card">
  <header class="row-between">
    <span class="section-label" style="margin:0">{t("home.ibadahToday")}</span>
    <button type="button" class="link-btn" onclick={() => app.navigate("worship.today")}>
      {t("home.openWorship")}<ArrowUpRight size={14} strokeWidth={2} />
    </button>
  </header>

  <div class="ibadah-body">
    <ProgressRing value={percent} size={92} stroke={8} tone="primary">
      <span class="ring-num">{toBn(summary?.farzDone ?? 0)}/{toBn(summary?.farzTotal ?? 5)}</span>
      <span class="ring-label">{t("home.farzDone")}</span>
    </ProgressRing>

    <div class="ibadah-stats">
      <button type="button" class="stat-row" onclick={() => app.navigate("worship.qaza")}>
        <span class="stat-label">{t("home.qazaRemaining")}</span>
        <span class="stat-value {(summary?.qazaRemaining ?? 0) === 0 ? 'none' : ''}">{toBn(summary?.qazaRemaining ?? 0)}</span>
      </button>
      <button type="button" class="stat-row" onclick={() => app.navigate("worship.habits")}>
        <span class="stat-label">{t("home.habits")}</span>
        <span class="stat-value">{toBn(summary?.habitsDone ?? 0)}/{toBn(summary?.habitsTotal ?? 0)}</span>
      </button>
    </div>
  </div>
</section>

<style>
  .ibadah-card {
    display: flex;
    flex-direction: column;
    gap: 12px;
  }
  .ibadah-body {
    display: flex;
    align-items: center;
    gap: 16px;
  }
  .ring-num {
    font-size: var(--type-h3);
    font-weight: 700;
    color: var(--primary);
  }
  .ring-label {
    font-size: 10px;
    color: var(--text-muted);
    font-weight: 600;
  }
  .ibadah-stats {
    flex: 1;
    display: flex;
    flex-direction: column;
    gap: 8px;
    min-width: 0;
  }
  .stat-row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
    width: 100%;
    padding: 9px 12px;
    border-radius: var(--radius-md);
    border: 1px solid var(--border);
    background: var(--surface-muted);
    color: var(--text);
    text-align: start;
    transition: border-color var(--transition-fast), background var(--transition-fast);
  }
  .stat-row:hover {
    border-color: var(--primary);
    background: var(--primary-soft);
  }
  .stat-label {
    font-size: var(--type-caption);
    color: var(--text-muted);
    font-weight: 500;
  }
  .stat-value {
    font-size: var(--type-h3);
    font-weight: 700;
    color: var(--primary);
  }
  .stat-value.none {
    color: var(--success);
  }
</style>
