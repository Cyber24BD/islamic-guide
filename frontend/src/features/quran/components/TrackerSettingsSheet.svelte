<script lang="ts">
  import { t } from "../../../lib/i18n";
  import { errorText } from "../../../lib/api/errors";
  import { notify } from "../../../lib/stores/notifications.svelte";
  import Button from "../../../lib/ui/forms/Button.svelte";
  import Modal from "../../../lib/ui/overlay/Modal.svelte";
  import { tracker } from "../state/tracker.svelte";

  interface Props {
    open: boolean;
    onclose: () => void;
  }

  let { open, onclose }: Props = $props();

  let readingGoal = $state(1);
  let listeningGoal = $state(1);
  let targetDays = $state(30);
  let error = $state("");

  $effect(() => {
    if (!open) return;
    const s = tracker.data?.settings;
    if (s) {
      readingGoal = s.readingMonthlyGoal;
      listeningGoal = s.listeningMonthlyGoal;
      targetDays = s.khatmTargetDays;
    }
    error = "";
  });

  async function save(): Promise<void> {
    const rg = Math.trunc(Number(readingGoal));
    const lg = Math.trunc(Number(listeningGoal));
    const td = Math.trunc(Number(targetDays));
    if (!Number.isFinite(rg) || rg < 0 || rg > 100 || !Number.isFinite(lg) || lg < 0 || lg > 100 || !Number.isFinite(td) || td < 1 || td > 365) {
      error = t("errors.validation");
      return;
    }
    error = "";
    try {
      await tracker.saveSettings({ readingMonthlyGoal: rg, listeningMonthlyGoal: lg, khatmTargetDays: td });
      notify.toast(t("quran.trackerGoalSaved"), "success");
      onclose();
    } catch (e) {
      error = errorText(e);
    }
  }
</script>

<Modal {open} title={t("quran.trackerSettings")} size="sm" {onclose}>
  <div class="stack-lg">
    <p class="sheet-intro">{t("quran.trackerSubtitle")}</p>
    <div class="field">
      <label class="label" for="trk-reading-goal">{t("quran.trackerMonthlyGoalReading")}</label>
      <input id="trk-reading-goal" class="input" type="number" min="0" max="100" step="1" bind:value={readingGoal} />
      <span class="hint">{t("quran.trackerGoalHint")}</span>
    </div>
    <div class="field">
      <label class="label" for="trk-listening-goal">{t("quran.trackerMonthlyGoalListening")}</label>
      <input id="trk-listening-goal" class="input" type="number" min="0" max="100" step="1" bind:value={listeningGoal} />
      <span class="hint">{t("quran.trackerGoalHint")}</span>
    </div>
    <div class="field">
      <label class="label" for="trk-target-days">{t("quran.trackerKhatmDays")}</label>
      <input id="trk-target-days" class="input" type="number" min="1" max="365" step="1" bind:value={targetDays} />
      <span class="hint">{t("quran.trackerDaysHint")}</span>
    </div>
    {#if error}<p class="form-error" role="alert">{error}</p>{/if}
  </div>
  {#snippet footer()}
    <Button variant="secondary" onclick={onclose} disabled={tracker.saving}>{t("common.cancel")}</Button>
    <Button variant="primary" onclick={() => void save()} disabled={tracker.saving}>{t("quran.trackerSave")}</Button>
  {/snippet}
</Modal>

<style>
  .sheet-intro {
    margin: 0;
    font-size: var(--type-caption);
    color: var(--text-muted);
    line-height: 1.7;
  }
  .field {
    display: flex;
    flex-direction: column;
    gap: 6px;
  }
  .form-error {
    margin: 0;
    font-size: var(--type-caption);
    color: var(--danger);
  }
</style>
