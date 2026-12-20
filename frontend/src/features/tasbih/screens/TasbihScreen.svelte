<script lang="ts">
  import { onMount } from "svelte";
  import { History, Plus, Trash2, TriangleAlert } from "lucide-svelte";
  import {
    activeTasbihSession, countTasbih, createTasbihPreset, deleteTasbihPreset, endTasbihSession,
    listTasbihPresets, resetTasbihSession, startTasbihSession, tasbihSummary,
  } from "../../../lib/api/tasbih";
  import { errorText } from "../../../lib/api/errors";
  import { t } from "../../../lib/i18n";
  import { toBn } from "../../../lib/i18n/format";
  import { app } from "../../../lib/stores/app.svelte";
  import { notify } from "../../../lib/stores/notifications.svelte";
  import { hapticSuccess, hapticTick } from "../../../lib/platform/haptics";
  import Button from "../../../lib/ui/forms/Button.svelte";
  import IconButton from "../../../lib/ui/forms/IconButton.svelte";
  import Stepper from "../../../lib/ui/forms/Stepper.svelte";
  import PageHeader from "../../../lib/ui/layout/PageHeader.svelte";
  import Skeleton from "../../../lib/ui/layout/Skeleton.svelte";
  import ConfirmDialog from "../../../lib/ui/overlay/ConfirmDialog.svelte";
  import GlyphTasbih from "../../../lib/ui/icons/GlyphTasbih.svelte";
  import TasbihCounterCard from "../components/TasbihCounterCard.svelte";
  import type { Preset, Session, Summary } from "../types";

  let presets = $state<Preset[]>([]);
  let session = $state<Session | null>(null);
  let summary = $state<Summary | null>(null);
  let loading = $state(true);
  let error = $state("");
  let counting = $state(false);
  let busy = $state(false);

  let newName = $state("");
  let newTarget = $state(33);
  let showCustom = $state(false);
  let confirmReset = $state(false);
  let pendingPreset = $state<Preset | null>(null);
  let flash = $state(false);

  async function load(): Promise<void> {
    loading = true;
    error = "";
    try {
      const [ps, act, sum] = await Promise.all([listTasbihPresets(), activeTasbihSession(), tasbihSummary()]);
      presets = ps as Preset[];
      session = (act as Session | null) ?? null;
      summary = sum as Summary;
    } catch (e) {
      error = errorText(e);
    } finally {
      loading = false;
    }
  }

  async function refreshSummary(): Promise<void> {
    try {
      summary = (await tasbihSummary()) as Summary;
    } catch {
      /* keep previous */
    }
  }

  onMount(() => { void load(); });

  async function tap(): Promise<void> {
    if (counting || !session || session.completed) return;
    counting = true;
    hapticTick();
    try {
      const res = (await countTasbih(session.id)) as Session;
      session = res;
      flash = true;
      setTimeout(() => (flash = false), 180);
      if (res.completed) {
        hapticSuccess();
        notify.toast(t("tasbih.completed"), "success");
      }
      void refreshSummary();
    } catch (e) {
      notify.toast(errorText(e), "danger");
    } finally {
      counting = false;
    }
  }

  async function start(preset: Preset): Promise<void> {
    busy = true;
    try {
      session = (await startTasbihSession(preset.id, preset.target)) as Session;
      notify.toast(`${preset.nameBn} · ${t("tasbih.start")}`, "success");
      await refreshSummary();
    } catch (e) {
      notify.toast(errorText(e), "danger");
    } finally {
      busy = false;
    }
  }

  async function reset(): Promise<void> {
    if (!session) return;
    busy = true;
    try {
      session = (await resetTasbihSession(session.id)) as Session;
      confirmReset = false;
      await refreshSummary();
    } catch (e) {
      notify.toast(errorText(e), "danger");
    } finally {
      busy = false;
    }
  }

  async function end(): Promise<void> {
    if (!session) return;
    busy = true;
    try {
      const ended = (await endTasbihSession(session.id)) as Session;
      session = null;
      void ended;
      notify.toast(t("tasbih.endSession"), "info");
      await refreshSummary();
    } catch (e) {
      notify.toast(errorText(e), "danger");
    } finally {
      busy = false;
    }
  }

  async function addCustom(): Promise<void> {
    const name = newName.trim();
    if (!name) return;
    busy = true;
    try {
      const p = (await createTasbihPreset(name, newTarget)) as Preset;
      presets = [...presets, p];
      newName = "";
      newTarget = 33;
      showCustom = false;
      notify.toast(t("common.saved"), "success");
    } catch (e) {
      notify.toast(errorText(e), "danger");
    } finally {
      busy = false;
    }
  }

  async function confirmDeletePreset(): Promise<void> {
    if (!pendingPreset) return;
    busy = true;
    try {
      await deleteTasbihPreset(pendingPreset.id);
      presets = presets.filter((p) => p.id !== pendingPreset?.id);
      pendingPreset = null;
    } catch (e) {
      notify.toast(errorText(e), "danger");
    } finally {
      busy = false;
    }
  }

</script>

<div class="page narrow">
  <PageHeader title={t("nav.tasbih")} subtitle={t("tasbih.tapToCount")}>
    {#snippet actions()}
      <IconButton label={t("tasbih.history")} onclick={() => app.navigate("tasbih.history")}>
        <History size={20} strokeWidth={1.75} />
      </IconButton>
    {/snippet}
  </PageHeader>

  {#if loading}
    <div class="stack">
      <div class="card"><Skeleton lines={3} /></div>
      <div class="card"><Skeleton lines={6} height={20} /></div>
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
        <div class="stats-grid">
          <div class="stat-card card">
            <span class="hint">{t("tasbih.todayCount")}</span>
            <strong>{toBn(summary.todayCount)}</strong>
          </div>
          <div class="stat-card card">
            <span class="hint">{t("tasbih.totalCount")}</span>
            <strong>{toBn(summary.totalCount)}</strong>
          </div>
          <div class="stat-card card">
            <span class="hint">{t("tasbih.completedSessions")}</span>
            <strong>{toBn(summary.totalSessions)}</strong>
          </div>
        </div>
      {/if}

      {#if session}
        <TasbihCounterCard
          {session}
          {counting}
          {flash}
          {busy}
          ontap={() => void tap()}
          onreset={() => (confirmReset = true)}
          onend={() => void end()}
        />
      {:else}
        <section class="card start-empty">
          <span class="start-art" aria-hidden="true"><GlyphTasbih size={42} /></span>
          <div class="start-copy">
            <strong class="start-title">{t("tasbih.newSession")}</strong>
            <p class="hint" style="margin:2px 0 0">{t("tasbih.noActive")}</p>
          </div>
        </section>
      {/if}

      <section>
        <div class="row-between" style="margin-bottom:10px">
          <h2 class="section-title" style="margin:0">{t("tasbih.presets")}</h2>
          <Button variant="secondary" size="sm" onclick={() => (showCustom = !showCustom)}>
            <Plus size={15} strokeWidth={2} />{t("tasbih.addPreset")}
          </Button>
        </div>

        {#if showCustom}
          <div class="card custom-form">
            <div class="field">
              <label class="label" for="tb-name">{t("tasbih.presetName")}</label>
              <input id="tb-name" class="input" type="text" bind:value={newName} placeholder={t("tasbih.presetName")} />
            </div>
            <div class="row-between">
              <span class="label" style="margin:0">{t("tasbih.targetCount")}</span>
              <Stepper value={newTarget} min={1} max={1000} step={1} onchange={(v) => (newTarget = v)} />
            </div>
            <Button variant="primary" disabled={busy || !newName.trim()} onclick={() => void addCustom()}>
              <Plus size={16} strokeWidth={2} />{t("tasbih.createPreset")}
            </Button>
          </div>
        {/if}

        <div class="preset-grid">
          {#each presets as p (p.id)}
            <div class="preset-card card {session?.presetId === p.id ? 'on' : ''}">
              <button type="button" class="preset-main" disabled={busy || session?.presetId === p.id} onclick={() => void start(p)}>
                <span class="preset-name">{p.nameBn}</span>
                <span class="preset-meta">{t("tasbih.target")} · {toBn(p.target)}</span>
              </button>
              {#if p.isCustom}
                <button type="button" class="icon-btn del-btn" aria-label={t("tasbih.deletePreset")} title={t("tasbih.deletePreset")} onclick={() => (pendingPreset = p)}>
                  <Trash2 size={16} strokeWidth={1.75} />
                </button>
              {/if}
            </div>
          {/each}
        </div>
      </section>
    </div>
  {/if}

  <ConfirmDialog
    open={confirmReset}
    title={t("tasbih.reset")}
    message={t("tasbih.resetConfirm")}
    confirmLabel={t("tasbih.reset")}
    cancelLabel={t("common.cancel")}
    {busy}
    onconfirm={() => void reset()}
    onclose={() => (confirmReset = false)}
  />
  <ConfirmDialog
    open={pendingPreset !== null}
    title={t("tasbih.deletePreset")}
    message={t("common.deleteConfirm")}
    confirmLabel={t("common.delete")}
    cancelLabel={t("common.cancel")}
    danger={true}
    {busy}
    onconfirm={() => void confirmDeletePreset()}
    onclose={() => (pendingPreset = null)}
  />
</div>

<style>
  .narrow {
    max-width: 820px;
  }
  .stats-grid {
    display: grid;
    grid-template-columns: repeat(3, minmax(0, 1fr));
    gap: 10px;
  }
  .stat-card {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 2px;
    padding: 12px 8px;
    text-align: center;
  }
  .stat-card strong {
    font-size: var(--type-h2);
    color: var(--primary);
  }
  .start-empty {
    display: flex;
    align-items: center;
    gap: 16px;
    padding: 18px 20px;
  }
  .start-art {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 84px;
    height: 84px;
    flex-shrink: 0;
    border-radius: 50%;
    background: radial-gradient(circle, var(--surface) 0 55%, var(--primary-soft) 56% 100%);
    color: var(--primary);
  }
  .start-copy {
    display: flex;
    flex-direction: column;
    min-width: 0;
  }
  .start-title {
    font-size: var(--type-h3);
    font-weight: 700;
    color: var(--text);
  }
  .custom-form {
    display: flex;
    flex-direction: column;
    gap: 10px;
    margin-bottom: 10px;
  }
  .preset-grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(210px, 1fr));
    gap: 8px;
  }
  .preset-card {
    display: flex;
    align-items: center;
    gap: 4px;
    padding: 4px 6px 4px 4px;
  }
  .preset-card.on {
    border-color: var(--primary);
  }
  .preset-main {
    display: flex;
    flex-direction: column;
    align-items: flex-start;
    gap: 1px;
    flex: 1;
    min-width: 0;
    padding: 9px 10px;
    border: 0;
    background: transparent;
    color: var(--text);
    text-align: start;
    border-radius: var(--radius-md);
  }
  .preset-main:hover:not(:disabled) {
    background: var(--surface-muted);
  }
  .preset-main:disabled {
    cursor: default;
    opacity: 0.75;
  }
  .preset-name {
    font-family: var(--font-arabic);
    font-size: 1.15em;
    font-weight: 600;
    line-height: 1.7;
  }
  .preset-meta {
    font-size: var(--type-caption);
    color: var(--text-muted);
  }
  .del-btn {
    width: 36px;
    height: 36px;
    flex-shrink: 0;
    color: var(--danger);
  }
</style>
