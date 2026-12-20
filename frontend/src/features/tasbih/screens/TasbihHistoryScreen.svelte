<script lang="ts">
  import { onMount } from "svelte";
  import { Check, TriangleAlert } from "lucide-svelte";
  import { tasbihHistory, tasbihSummary } from "../../../lib/api/tasbih";
  import { errorText } from "../../../lib/api/errors";
  import { t } from "../../../lib/i18n";
  import { toBn, formatDateTimeBn } from "../../../lib/i18n/format";
  import { app } from "../../../lib/stores/app.svelte";
  import Button from "../../../lib/ui/forms/Button.svelte";
  import PageHeader from "../../../lib/ui/layout/PageHeader.svelte";
  import Skeleton from "../../../lib/ui/layout/Skeleton.svelte";
  import EmptyState from "../../../lib/ui/layout/EmptyState.svelte";
  import GlyphTasbih from "../../../lib/ui/icons/GlyphTasbih.svelte";
  import type { Session, Summary } from "../types";

  let history = $state<Session[]>([]);
  let summary = $state<Summary | null>(null);
  let loading = $state(true);
  let error = $state("");

  async function load(): Promise<void> {
    loading = true;
    error = "";
    try {
      const [h, s] = await Promise.all([tasbihHistory(50), tasbihSummary()]);
      history = h as Session[];
      summary = s as Summary;
    } catch (e) {
      error = errorText(e);
    } finally {
      loading = false;
    }
  }

  onMount(() => { void load(); });
</script>

<div class="page narrow">
  <PageHeader title={t("tasbih.history")} subtitle={t("tasbih.sessionSummary")} back={true} onback={() => app.goBack()} />

  {#if loading}
    <div class="stack">
      <div class="card"><Skeleton lines={4} /></div>
      <div class="card"><Skeleton lines={5} /></div>
    </div>
  {:else if error}
    <div class="card empty">
      <TriangleAlert size={26} strokeWidth={1.75} />
      <p class="empty-title">{error}</p>
      <Button variant="secondary" onclick={() => void load()}>{t("common.retry")}</Button>
    </div>
  {:else}
    <div class="stack-lg">
      {#if summary}
        <section class="card">
          <h2 class="section-title" style="margin:0 0 10px">{t("tasbih.sessionSummary")}</h2>
          <div class="sum-grid">
            <div class="sum-cell">
              <span class="hint">{t("tasbih.todayCount")}</span>
              <strong>{toBn(summary.todayCount)}</strong>
            </div>
            <div class="sum-cell">
              <span class="hint">{t("tasbih.totalCount")}</span>
              <strong>{toBn(summary.totalCount)}</strong>
            </div>
            <div class="sum-cell">
              <span class="hint">{t("tasbih.sessions")}</span>
              <strong>{toBn(summary.totalSessions)}</strong>
            </div>
          </div>
          {#if summary.byDhikr.length > 0}
            <div class="by-dhikr">
              {#each summary.byDhikr as d (d.dhikrName)}
                <div class="bd-row">
                  <span class="bd-name" lang="ar" dir="rtl">{d.dhikrName}</span>
                  <span class="hint">{toBn(d.sessions)} {t("tasbih.sessions")}</span>
                  <strong class="tabular">{toBn(d.total)}</strong>
                </div>
              {/each}
            </div>
          {/if}
        </section>
      {/if}

      <section>
        <h2 class="section-title">{t("tasbih.history")}</h2>
        {#if history.length === 0}
          <EmptyState title={t("tasbih.noHistory")} text={t("tasbih.tapToCount")}>
            <GlyphTasbih size={28} />
          </EmptyState>
        {:else}
          <div class="stack-sm">
            {#each history as s (s.id)}
              <article class="card hist-row">
                <span class="hist-icon {s.completed ? 'ok' : ''}">
                  {#if s.completed}<Check size={17} strokeWidth={2} />{:else}<GlyphTasbih size={18} />{/if}
                </span>
                <div class="grow">
                  <div class="hist-name" lang="ar" dir="rtl">{s.dhikrName}</div>
                  <div class="hint">{formatDateTimeBn(s.endedAt || s.updatedAt)}</div>
                </div>
                <div class="hist-count">
                  <strong class="tabular">{toBn(s.count)}</strong>
                  <span class="hint">/ {toBn(s.target)}</span>
                </div>
              </article>
            {/each}
          </div>
        {/if}
      </section>
    </div>
  {/if}
</div>

<style>
  .narrow {
    max-width: 760px;
  }
  .sum-grid {
    display: grid;
    grid-template-columns: repeat(3, minmax(0, 1fr));
    gap: 8px;
  }
  .sum-cell {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 2px;
    padding: 10px 6px;
    border-radius: var(--radius-md);
    background: var(--surface-muted);
    text-align: center;
  }
  .sum-cell strong {
    font-size: var(--type-h2);
    color: var(--primary);
  }
  .by-dhikr {
    display: flex;
    flex-direction: column;
    gap: 4px;
    margin-top: 12px;
    padding-top: 10px;
    border-top: 1px solid var(--border);
  }
  .bd-row {
    display: flex;
    align-items: center;
    gap: 10px;
    padding: 6px 2px;
  }
  .bd-name {
    flex: 1;
    font-family: var(--font-arabic);
    font-size: 1.15em;
    font-weight: 600;
    text-align: start;
  }
  .hist-row {
    display: flex;
    align-items: center;
    gap: 11px;
    padding: 11px 12px;
  }
  .hist-icon {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 38px;
    height: 38px;
    flex-shrink: 0;
    border-radius: 11px;
    background: var(--surface-muted);
    color: var(--text-muted);
  }
  .hist-icon.ok {
    background: var(--primary-soft);
    color: var(--primary);
  }
  .hist-name {
    font-family: var(--font-arabic);
    font-size: 1.1em;
    font-weight: 600;
    line-height: 1.7;
  }
  .hist-count {
    display: flex;
    align-items: baseline;
    gap: 3px;
    flex-shrink: 0;
  }
  .hist-count strong {
    font-size: var(--type-h3);
    color: var(--primary);
  }
</style>
