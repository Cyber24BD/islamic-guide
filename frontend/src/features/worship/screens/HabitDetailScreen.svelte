<script lang="ts">
  import { onMount } from "svelte";
  import { Archive, Check, Flame, Save, Trash2, TriangleAlert } from "lucide-svelte";
  import { archiveHabit, deleteHabit, habitHistory, logHabit, updateHabit } from "../../../lib/api/worship";
  import { errorText } from "../../../lib/api/errors";
  import { t } from "../../../lib/i18n";
  import { toBn, addDays } from "../../../lib/i18n/format";
  import { todayISO } from "../../../lib/utils/time";
  import { app } from "../../../lib/stores/app.svelte";
  import { notify } from "../../../lib/stores/notifications.svelte";
  import { hapticSuccess, hapticTick } from "../../../lib/platform/haptics";
  import Button from "../../../lib/ui/forms/Button.svelte";
  import Stepper from "../../../lib/ui/forms/Stepper.svelte";
  import PageHeader from "../../../lib/ui/layout/PageHeader.svelte";
  import Skeleton from "../../../lib/ui/layout/Skeleton.svelte";
  import ConfirmDialog from "../../../lib/ui/overlay/ConfirmDialog.svelte";
  import Heatmap from "../../../lib/ui/data/Heatmap.svelte";
  import HabitIcon from "../components/HabitIcon.svelte";
  import { HABIT_ICON_KEYS } from "../icons";
  import type { RouteParams } from "../../../lib/routing/types";
  import type { Habit, HabitHistory } from "../types";

  let { params = {} }: { params?: RouteParams } = $props();
  const habitId = $derived(Number(params.habitId) || 0);
  const today = todayISO();
  const start = addDays(today, -83);

  let history = $state<HabitHistory | null>(null);
  let loading = $state(true);
  let error = $state("");
  let busy = $state(false);
  let confirmDelete = $state(false);
  let confirmArchive = $state(false);

  let editName = $state("");
  let editIcon = $state("star");
  let editType = $state("check");
  let editValue = $state(1);
  let todayValue = $state(0);

  const LOG_BY_DATE = $derived.by(() => {
    const m = new Map<string, number>();
    for (const l of history?.logs ?? []) m.set(l.date, l.value);
    return m;
  });

  const cells = $derived.by(() => {
    const out: { date: string; level: number; label?: string }[] = [];
    const target = Math.max(1, history?.habit.targetValue ?? 1);
    for (let d = start; d <= today; d = addDays(d, 1)) {
      const v = LOG_BY_DATE.get(d) ?? 0;
      const level = v <= 0 ? 0 : Math.max(1, Math.min(4, Math.ceil((v / target) * 4)));
      out.push({ date: d, level, label: `${d} · ${toBn(v)}` });
    }
    return out;
  });

  async function load(): Promise<void> {
    loading = true;
    error = "";
    try {
      const h = (await habitHistory(habitId, start, today)) as HabitHistory;
      history = h;
      editName = h.habit.nameBn;
      editIcon = h.habit.icon;
      editType = h.habit.targetType;
      editValue = h.habit.targetValue;
      todayValue = (h.logs ?? []).find((l) => l.date === today)?.value ?? 0;
    } catch (e) {
      error = errorText(e);
    } finally {
      loading = false;
    }
  }

  onMount(() => { void load(); });

  async function saveLog(v: number): Promise<void> {
    todayValue = v;
    try {
      await logHabit(habitId, today, v);
      if (v >= (history?.habit.targetValue ?? 1)) hapticSuccess();
      else hapticTick();
      const h = (await habitHistory(habitId, start, today)) as HabitHistory;
      history = h;
    } catch (e) {
      notify.toast(errorText(e), "danger");
    }
  }

  async function saveHabit(): Promise<void> {
    if (!editName.trim()) return;
    busy = true;
    try {
      await updateHabit(habitId, editName.trim(), editIcon, editType, editType === "check" ? 1 : editValue);
      notify.toast(t("common.saved"), "success");
      await load();
    } catch (e) {
      notify.toast(errorText(e), "danger");
    } finally {
      busy = false;
    }
  }

  async function doArchive(): Promise<void> {
    busy = true;
    try {
      await archiveHabit(habitId);
      confirmArchive = false;
      app.navigate("worship.habits");
    } catch (e) {
      notify.toast(errorText(e), "danger");
    } finally {
      busy = false;
    }
  }

  async function doDelete(): Promise<void> {
    busy = true;
    try {
      await deleteHabit(habitId);
      confirmDelete = false;
      app.navigate("worship.habits");
    } catch (e) {
      notify.toast(errorText(e), "danger");
    } finally {
      busy = false;
    }
  }

  const doneToday = $derived(history ? todayValue >= history.habit.targetValue : false);
</script>

<div class="page narrow">
  <PageHeader title={history?.habit.nameBn ?? t("worship.habit")} subtitle={t("worship.habit")} back={true} onback={() => app.goBack()} />

  {#if loading && !history}
    <div class="stack">
      <div class="card"><Skeleton lines={4} /></div>
      <div class="card"><Skeleton lines={5} /></div>
    </div>
  {:else if error && !history}
    <div class="card empty">
      <TriangleAlert size={26} strokeWidth={1.75} />
      <p class="empty-title">{error}</p>
      <Button variant="secondary" onclick={() => void load()}>{t("common.retry")}</Button>
    </div>
  {:else if history}
    <div class="stack-lg">
      <section class="card stats-card">
        <div class="stat-cell">
          <span class="icon-box"><Flame size={18} strokeWidth={1.75} /></span>
          <strong>{toBn(history.streak)}</strong>
          <span class="hint">{t("worship.streak")}</span>
        </div>
        <div class="stat-cell">
          <span class="icon-box"><Flame size={18} strokeWidth={1.75} /></span>
          <strong>{toBn(history.bestStreak)}</strong>
          <span class="hint">{t("worship.bestStreak")}</span>
        </div>
        <div class="stat-cell">
          <span class="icon-box"><Check size={18} strokeWidth={1.75} /></span>
          <strong>{toBn(history.doneDays)}</strong>
          <span class="hint">{t("worship.doneDays")}</span>
        </div>
      </section>

      <section class="card stack">
        <div class="row-between">
          <h2 class="section-title" style="margin:0">{t("worship.logToday")}</h2>
          {#if doneToday}<span class="badge badge-primary">{t("worship.todayDone")}</span>{/if}
        </div>
        {#if history.habit.targetType === "check"}
          <Button variant={doneToday ? "secondary" : "primary"} onclick={() => void saveLog(doneToday ? 0 : 1)}>
            <Check size={16} strokeWidth={2} />{doneToday ? t("worship.logTodayUndo") : t("worship.logTodayDone")}
          </Button>
        {:else}
          <div class="row-between">
            <span class="hint">{toBn(todayValue)}/{toBn(history.habit.targetValue)} {t("worship.timesShort")}</span>
            <Stepper value={todayValue} min={0} max={Math.max(1000, history.habit.targetValue * 10)} step={1} onchange={(v) => void saveLog(v)} />
          </div>
        {/if}
      </section>

      <section class="card">
        <h2 class="section-title" style="margin:0 0 10px">{t("worship.heatmap")}</h2>
        <Heatmap {cells} cellSize={14} />
      </section>

      <section class="card stack">
        <h2 class="section-title" style="margin:0">{t("worship.editHabit")}</h2>
        <div class="field">
          <label class="label" for="eh-name">{t("worship.habitName")}</label>
          <input id="eh-name" class="input" type="text" bind:value={editName} />
        </div>
        <div class="field">
          <span class="label">{t("worship.habitIcon")}</span>
          <div class="icon-pick">
            {#each HABIT_ICON_KEYS as key (key)}
              <button type="button" class="icon-btn pick-btn {editIcon === key ? 'on' : ''}" aria-label={key} aria-pressed={editIcon === key} onclick={() => (editIcon = key)}>
                <HabitIcon name={key} size={18} />
              </button>
            {/each}
          </div>
        </div>
        <div class="field">
          <span class="label">{t("worship.targetType")}</span>
          <div class="segmented">
            <button type="button" class="seg-btn {editType === 'check' ? 'on' : ''}" onclick={() => { editType = "check"; editValue = 1; }}>{t("worship.logHabit")}</button>
            <button type="button" class="seg-btn {editType === 'count' ? 'on' : ''}" onclick={() => (editType = "count")}>{t("worship.targetCount")}</button>
          </div>
        </div>
        {#if editType === "count"}
          <div class="row-between">
            <span class="label" style="margin:0">{t("worship.targetValue")}</span>
            <Stepper value={editValue} min={1} max={500} step={1} onchange={(v) => (editValue = v)} />
          </div>
        {/if}
        <Button variant="primary" disabled={busy} onclick={() => void saveHabit()}>
          <Save size={16} strokeWidth={1.75} />{t("common.save")}
        </Button>
      </section>

      <div class="row-wrap danger-zone">
        <Button variant="secondary" onclick={() => (confirmArchive = true)}>
          <Archive size={16} strokeWidth={1.75} />{t("worship.archive")}
        </Button>
        <Button variant="danger-soft" onclick={() => (confirmDelete = true)}>
          <Trash2 size={16} strokeWidth={1.75} />{t("worship.deleteHabit")}
        </Button>
      </div>
    </div>
  {/if}

  <ConfirmDialog
    open={confirmArchive}
    title={t("worship.archive")}
    message={t("common.deleteConfirm")}
    confirmLabel={t("worship.archive")}
    cancelLabel={t("common.cancel")}
    {busy}
    onconfirm={() => void doArchive()}
    onclose={() => (confirmArchive = false)}
  />
  <ConfirmDialog
    open={confirmDelete}
    title={t("worship.deleteHabit")}
    message={t("worship.deleteConfirmHabit")}
    confirmLabel={t("common.delete")}
    cancelLabel={t("common.cancel")}
    danger={true}
    {busy}
    onconfirm={() => void doDelete()}
    onclose={() => (confirmDelete = false)}
  />
</div>

<style>
  .narrow {
    max-width: 760px;
  }
  .stats-card {
    display: grid;
    grid-template-columns: repeat(3, minmax(0, 1fr));
    gap: 8px;
  }
  .stat-cell {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 3px;
    text-align: center;
    padding: 8px 4px;
    border-radius: var(--radius-md);
    background: var(--surface-muted);
  }
  .stat-cell strong {
    font-size: var(--type-h2);
    color: var(--primary);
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
  .danger-zone {
    padding-top: 4px;
  }
</style>
