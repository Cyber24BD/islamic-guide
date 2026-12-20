<script lang="ts">
  import { onMount } from "svelte";
  import { Check, Circle, TriangleAlert, X } from "lucide-svelte";
  import { markWorshipItem, worshipDay } from "../../../lib/api/worship";
  import { errorText } from "../../../lib/api/errors";
  import { t } from "../../../lib/i18n";
  import { toBn } from "../../../lib/i18n/format";
  import { todayISO } from "../../../lib/utils/time";
  import { notify } from "../../../lib/stores/notifications.svelte";
  import { hapticSuccess, hapticTick } from "../../../lib/platform/haptics";
  import Button from "../../../lib/ui/forms/Button.svelte";
  import PageHeader from "../../../lib/ui/layout/PageHeader.svelte";
  import Skeleton from "../../../lib/ui/layout/Skeleton.svelte";
  import ProgressRing from "../../../lib/ui/data/ProgressRing.svelte";
  import WorshipTabs from "../components/WorshipTabs.svelte";
  import type { WorshipDay, WorshipItem } from "../types";

  const date = todayISO();
  let day = $state<WorshipDay | null>(null);
  let loading = $state(true);
  let error = $state("");
  let pendingId = $state<number | null>(null);

  const KIND_KEYS: Record<string, string> = {
    farz: "worship.farz",
    sunnah: "worship.sunnah",
    witr: "worship.witr",
    tilawat: "worship.tilawat",
    zikr: "worship.zikr",
    fasting: "worship.fasting",
  };
  const KIND_ORDER = ["farz", "sunnah", "witr", "tilawat", "zikr", "fasting"];

  async function load(): Promise<void> {
    loading = true;
    error = "";
    try {
      day = (await worshipDay(date)) as WorshipDay;
    } catch (e) {
      error = errorText(e);
    } finally {
      loading = false;
    }
  }

  onMount(() => { void load(); });

  async function mark(item: WorshipItem, status: string): Promise<void> {
    if (pendingId !== null) return;
    pendingId = item.id;
    hapticTick();
    try {
      const next = item.status === status ? "clear" : status;
      const wasFarzDone = day?.farzDone ?? 0;
      const updated = (await markWorshipItem(date, item.id, next)) as WorshipDay;
      day = updated;
      if (updated.farzDone > wasFarzDone || updated.doneCount === updated.totalCount) hapticSuccess();
    } catch (e) {
      notify.toast(errorText(e), "danger");
    } finally {
      pendingId = null;
    }
  }

  const groups = $derived.by(() => {
    if (!day) return [] as { kind: string; label: string; items: WorshipItem[] }[];
    const map = new Map<string, WorshipItem[]>();
    for (const it of day.items) {
      const arr = map.get(it.kind) ?? [];
      arr.push(it);
      map.set(it.kind, arr);
    }
    return KIND_ORDER.filter((k) => map.has(k)).map((k) => ({
      kind: k,
      label: t(KIND_KEYS[k] ?? "worship.extra"),
      items: map.get(k) ?? [],
    }));
  });
</script>

<div class="page">
  <PageHeader title={t("nav.worship")} subtitle={t("worship.today")} />
  <WorshipTabs active="today" />

  {#if loading && !day}
    <div class="stack">
      <div class="card"><Skeleton lines={4} /></div>
      <div class="card"><Skeleton lines={6} /></div>
    </div>
  {:else if error}
    <div class="card empty">
      <TriangleAlert size={26} strokeWidth={1.75} />
      <p class="empty-title">{error}</p>
      <Button variant="secondary" onclick={() => void load()}>{t("common.retry")}</Button>
    </div>
  {:else if day}
    <div class="stack-lg">
      <section class="card prog-card">
        <ProgressRing value={day.percent} size={84} stroke={8} tone="primary">
          <span class="ring-num">{toBn(day.percent)}%</span>
        </ProgressRing>
        <div class="grow">
          <h2 class="prog-title">{t("worship.progress")}</h2>
          <p class="hint" style="margin:2px 0 0">
            {t("worship.farz")}: {toBn(day.farzDone)}/{toBn(day.farzTotal)} · {t("worship.statusDone")}: {toBn(day.doneCount)}/{toBn(day.totalCount)}
          </p>
        </div>
      </section>

      {#each groups as g (g.kind)}
        <section>
          <h2 class="section-title">{g.label}</h2>
          <div class="check-list">
            {#each g.items as item (item.id)}
              <div class="card check-row {item.status === 'done' ? 'done' : ''} {item.status === 'missed' ? 'missed' : ''}">
                <span class="check-title">{item.titleBn}</span>
                <div class="check-actions">
                  <button
                    type="button"
                    class="state-btn ok {item.status === 'done' ? 'on' : ''}"
                    aria-label={t("worship.statusDone")}
                    title={t("worship.statusDone")}
                    aria-pressed={item.status === "done"}
                    disabled={pendingId === item.id}
                    onclick={() => void mark(item, "done")}
                  >
                    {#if item.status === "done"}<Check size={17} strokeWidth={2.2} />{:else}<Circle size={17} strokeWidth={1.75} />{/if}
                    <span>{t("worship.statusDone")}</span>
                  </button>
                  <button
                    type="button"
                    class="state-btn no {item.status === 'missed' ? 'on' : ''}"
                    aria-label={t("worship.statusMissed")}
                    title={t("worship.statusMissed")}
                    aria-pressed={item.status === "missed"}
                    disabled={pendingId === item.id}
                    onclick={() => void mark(item, "missed")}
                  >
                    <X size={17} strokeWidth={2} />
                    <span>{t("worship.statusMissed")}</span>
                  </button>
                </div>
              </div>
            {/each}
          </div>
        </section>
      {/each}
    </div>
  {/if}
</div>

<style>
  .prog-card {
    display: flex;
    align-items: center;
    gap: 16px;
  }
  .ring-num {
    font-size: var(--type-caption);
    font-weight: 700;
    color: var(--primary);
  }
  .prog-title {
    margin: 0;
    font-size: var(--type-h3);
    font-weight: 700;
  }
  .check-list {
    display: flex;
    flex-direction: column;
    gap: 8px;
  }
  .check-row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 10px;
    flex-wrap: wrap;
    padding: 11px 13px;
    transition: border-color var(--transition-fast);
  }
  .check-row.done {
    border-color: var(--primary);
    background: var(--primary-soft);
  }
  .check-row.missed {
    border-color: var(--danger);
  }
  .check-title {
    font-size: var(--type-sm);
    font-weight: 600;
    flex: 1;
    min-width: 140px;
  }
  .check-row.done .check-title {
    color: var(--primary);
  }
  .check-actions {
    display: flex;
    align-items: center;
    gap: 6px;
    flex-shrink: 0;
  }
  .state-btn {
    display: inline-flex;
    align-items: center;
    gap: 5px;
    min-height: 38px;
    padding: 0 11px;
    border-radius: var(--radius-md);
    border: 1px solid var(--border);
    background: var(--surface);
    color: var(--text-muted);
    font-size: var(--type-caption);
    font-weight: 600;
    transition: background var(--transition-fast), color var(--transition-fast), border-color var(--transition-fast);
  }
  .state-btn:hover {
    border-color: var(--text-muted);
  }
  .state-btn.ok.on {
    background: var(--primary);
    border-color: var(--primary);
    color: var(--primary-foreground);
  }
  .state-btn.no.on {
    background: var(--danger);
    border-color: var(--danger);
    color: var(--surface);
  }
  .state-btn:disabled {
    opacity: 0.6;
  }
  @media (max-width: 420px) {
    .state-btn span {
      display: none;
    }
    .state-btn {
      width: 40px;
      justify-content: center;
      padding: 0;
    }
  }
</style>
