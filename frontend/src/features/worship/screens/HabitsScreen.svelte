<script lang="ts">
  import { onMount } from "svelte";
  import { Check, ChevronRight, Flame, Plus, TriangleAlert } from "lucide-svelte";
  import { addHabit, listHabits, logHabit, worshipSummary } from "../../../lib/api/worship";
  import { errorText } from "../../../lib/api/errors";
  import { t } from "../../../lib/i18n";
  import { toBn } from "../../../lib/i18n/format";
  import { todayISO } from "../../../lib/utils/time";
  import { app } from "../../../lib/stores/app.svelte";
  import { notify } from "../../../lib/stores/notifications.svelte";
  import { hapticSuccess, hapticTick } from "../../../lib/platform/haptics";
  import Button from "../../../lib/ui/forms/Button.svelte";
  import Stepper from "../../../lib/ui/forms/Stepper.svelte";
  import PageHeader from "../../../lib/ui/layout/PageHeader.svelte";
  import Skeleton from "../../../lib/ui/layout/Skeleton.svelte";
  import EmptyState from "../../../lib/ui/layout/EmptyState.svelte";
  import Modal from "../../../lib/ui/overlay/Modal.svelte";
  import WorshipTabs from "../components/WorshipTabs.svelte";
  import HabitIcon from "../components/HabitIcon.svelte";
  import { HABIT_ICON_KEYS } from "../icons";
  import type { HabitProgress, WorshipSummary } from "../types";

  const today = todayISO();
  let summary = $state<WorshipSummary | null>(null);
  let loading = $state(true);
  let error = $state("");
  let busyId = $state<number | null>(null);

  let showAdd = $state(false);
  let newName = $state("");
  let newIcon = $state("star");
  let newType = $state<"check" | "count">("check");
  let newValue = $state(1);

  async function load(): Promise<void> {
    loading = true;
    error = "";
    try {
      const [sum, list] = await Promise.all([worshipSummary(today), listHabits(false)]);
      const s = sum as WorshipSummary;
      const activeIds = new Set((list as { id: number }[]).map((h) => h.id));
      summary = { ...s, habits: (s.habits ?? []).filter((p) => activeIds.has(p.habit.id)) };
    } catch (e) {
      error = errorText(e);
    } finally {
      loading = false;
    }
  }

  onMount(() => { void load(); });

  async function quickLog(p: HabitProgress): Promise<void> {
    busyId = p.habit.id;
    hapticTick();
    try {
      if (p.habit.targetType === "check") {
        await logHabit(p.habit.id, today, p.done ? 0 : 1);
        if (!p.done) hapticSuccess();
      } else {
        await logHabit(p.habit.id, today, p.done ? 0 : p.habit.targetValue);
        hapticSuccess();
      }
      await load();
    } catch (e) {
      notify.toast(errorText(e), "danger");
    } finally {
      busyId = null;
    }
  }

  async function submitAdd(): Promise<void> {
    const name = newName.trim();
    if (!name) return;
    busyId = -1;
    try {
      await addHabit(name, newIcon, newType, newType === "check" ? 1 : newValue);
      showAdd = false;
      newName = "";
      newIcon = "star";
      newType = "check";
      newValue = 1;
      notify.toast(t("worship.habitAdded"), "success");
      await load();
    } catch (e) {
      notify.toast(errorText(e), "danger");
    } finally {
      busyId = null;
    }
  }
</script>

<div class="page">
  <PageHeader title={t("nav.worship")} subtitle={t("worship.habits")}>
    {#snippet actions()}
      <Button size="sm" onclick={() => (showAdd = true)}><Plus size={15} strokeWidth={2} />{t("worship.addHabit")}</Button>
    {/snippet}
  </PageHeader>
  <WorshipTabs active="habits" />

  {#if loading && !summary}
    <div class="stack">
      {#each Array(3) as _, i (i)}<div class="card"><Skeleton lines={3} /></div>{/each}
    </div>
  {:else if error}
    <div class="card empty">
      <TriangleAlert size={26} strokeWidth={1.75} />
      <p class="empty-title">{error}</p>
      <Button variant="secondary" onclick={() => void load()}>{t("common.retry")}</Button>
    </div>
  {:else if summary && summary.habits.length === 0}
    <EmptyState title={t("worship.noHabits")} text={t("worship.addHabit")}>
      <Button onclick={() => (showAdd = true)}><Plus size={16} strokeWidth={2} />{t("worship.addHabit")}</Button>
    </EmptyState>
  {:else if summary}
    <div class="habit-list">
      {#each summary.habits as p (p.habit.id)}
        <article class="card habit-card {p.done ? 'done' : ''}">
          <button type="button" class="habit-main" onclick={() => app.navigate("worship.habit", { habitId: p.habit.id })}>
            <span class="icon-box habit-ic">
              <HabitIcon name={p.habit.icon} size={20} />
            </span>
            <span class="habit-body">
              <span class="habit-name">{p.habit.nameBn}</span>
              <span class="habit-meta">
                {toBn(p.value)}/{toBn(p.habit.targetValue)} {p.habit.targetType === "count" ? t("worship.timesShort") : ""}
                {#if p.streak > 0} · <Flame size={12} strokeWidth={1.75} /> {toBn(p.streak)} {t("worship.streak")}{/if}
              </span>
              <span class="progress" aria-hidden="true"><span style="width:{Math.max(3, p.percent)}%"></span></span>
            </span>
            <ChevronRight size={17} strokeWidth={1.75} class="habit-arrow" />
          </button>
          <Button
            variant={p.done ? "secondary" : "primary"}
            size="sm"
            disabled={busyId === p.habit.id}
            onclick={() => void quickLog(p)}
          >
            <Check size={15} strokeWidth={2} />
            {p.done ? t("worship.statusDone") : t("worship.logHabit")}
          </Button>
        </article>
      {/each}
    </div>
  {/if}

  <Modal open={showAdd} title={t("worship.addHabit")} size="sm" onclose={() => (showAdd = false)}>
    <div class="stack">
      <div class="field">
        <label class="label" for="h-name">{t("worship.habitName")}</label>
        <input id="h-name" class="input" type="text" bind:value={newName} placeholder={t("worship.habitName")} />
      </div>
      <div class="field">
        <span class="label">{t("worship.habitIcon")}</span>
        <div class="icon-pick">
          {#each HABIT_ICON_KEYS as key (key)}
            <button type="button" class="icon-btn pick-btn {newIcon === key ? 'on' : ''}" aria-label={key} aria-pressed={newIcon === key} onclick={() => (newIcon = key)}>
              <HabitIcon name={key} size={18} />
            </button>
          {/each}
        </div>
      </div>
      <div class="field">
        <span class="label">{t("worship.targetType")}</span>
        <div class="segmented">
          <button type="button" class="seg-btn {newType === 'check' ? 'on' : ''}" onclick={() => (newType = "check")}>{t("worship.logHabit")}</button>
          <button type="button" class="seg-btn {newType === 'count' ? 'on' : ''}" onclick={() => (newType = "count")}>{t("worship.targetCount")}</button>
        </div>
      </div>
      {#if newType === "count"}
        <div class="row-between">
          <span class="label" style="margin:0">{t("worship.targetValue")}</span>
          <Stepper value={newValue} min={1} max={500} step={1} onchange={(v) => (newValue = v)} />
        </div>
      {/if}
    </div>
    {#snippet footer()}
      <Button variant="secondary" onclick={() => (showAdd = false)}>{t("common.cancel")}</Button>
      <Button variant="primary" disabled={busyId === -1 || !newName.trim()} onclick={() => void submitAdd()}>{t("common.save")}</Button>
    {/snippet}
  </Modal>
</div>

<style>
  .habit-list {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(300px, 1fr));
    gap: 10px;
  }
  .habit-card {
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 10px 12px 10px 6px;
  }
  .habit-card.done {
    border-color: var(--primary);
  }
  .habit-main {
    display: flex;
    align-items: center;
    gap: 10px;
    flex: 1;
    min-width: 0;
    border: 0;
    background: transparent;
    color: var(--text);
    text-align: start;
    padding: 4px;
    border-radius: var(--radius-md);
  }
  .habit-main:hover {
    background: var(--surface-muted);
  }
  .habit-ic {
    flex-shrink: 0;
  }
  .habit-body {
    display: flex;
    flex-direction: column;
    gap: 3px;
    flex: 1;
    min-width: 0;
  }
  .habit-name {
    font-size: var(--type-sm);
    font-weight: 700;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .habit-meta {
    display: inline-flex;
    align-items: center;
    gap: 2px;
    font-size: 11px;
    color: var(--text-muted);
  }
  :global(.habit-arrow) {
    color: var(--text-muted);
    flex-shrink: 0;
  }
  .icon-pick {
    display: flex;
    flex-wrap: wrap;
    gap: 6px;
  }
  .pick-btn {
    width: 40px;
    height: 40px;
    border: 1px solid var(--border);
  }
  .pick-btn.on {
    background: var(--primary-soft);
    border-color: var(--primary);
    color: var(--primary);
  }
  .seg-btn {
    flex: 1;
    min-height: 38px;
    border: 0;
    background: transparent;
    color: var(--text-muted);
    font-size: var(--type-sm);
    font-weight: 600;
    border-radius: var(--radius-md);
  }
  .seg-btn.on {
    background: var(--surface);
    color: var(--primary);
    box-shadow: var(--shadow-sm);
  }
  @media (max-width: 599px) {
    .habit-list {
      grid-template-columns: minmax(0, 1fr);
    }
  }
</style>
