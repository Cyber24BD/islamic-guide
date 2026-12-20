<script lang="ts">
  import { Minus, Plus } from "lucide-svelte";
  import { t } from "../../../lib/i18n";
  import Modal from "../../../lib/ui/overlay/Modal.svelte";
  import Button from "../../../lib/ui/forms/Button.svelte";
  import Switch from "../../../lib/ui/forms/Switch.svelte";
  import { reader } from "../state/reader.svelte";

  interface Props {
    open: boolean;
    onclose: () => void;
    onreload?: () => void;
  }

  let { open, onclose, onreload }: Props = $props();

  function changeTranslation(e: Event) {
    const id = (e.currentTarget as HTMLSelectElement).value;
    reader.setTranslationId(id);
    onreload?.();
  }
</script>

<Modal {open} title={t("quran.readingSettings")} size="sm" {onclose}>
  <div class="stack-lg">
    <div class="field">
      <span class="label">{t("quran.arabicSize")}</span>
      <div class="size-row">
        <button type="button" class="icon-btn size-btn" aria-label={t("quran.smaller")} disabled={reader.arabicStep <= 0} onclick={() => reader.setArabicStep(reader.arabicStep - 1)}>
          <Minus size={16} strokeWidth={2} />
        </button>
        <span class="size-sample arabic-sample" lang="ar" dir="rtl" style="font-size:{reader.arabicPx}px">{t("quran.bismillah")}</span>
        <button type="button" class="icon-btn size-btn" aria-label={t("quran.larger")} disabled={reader.arabicStep >= 3} onclick={() => reader.setArabicStep(reader.arabicStep + 1)}>
          <Plus size={16} strokeWidth={2} />
        </button>
      </div>
    </div>

    <div class="field">
      <span class="label">{t("quran.translationSize")}</span>
      <div class="size-row">
        <button type="button" class="icon-btn size-btn" aria-label={t("quran.smaller")} disabled={reader.translationStep <= 0} onclick={() => reader.setTranslationStep(reader.translationStep - 1)}>
          <Minus size={16} strokeWidth={2} />
        </button>
        <span class="size-sample" style="font-size:{reader.translationPx}px">{t("settings.previewText")}</span>
        <button type="button" class="icon-btn size-btn" aria-label={t("quran.larger")} disabled={reader.translationStep >= 3} onclick={() => reader.setTranslationStep(reader.translationStep + 1)}>
          <Plus size={16} strokeWidth={2} />
        </button>
      </div>
    </div>

    <div class="row-between">
      <span class="label">{t("quran.showTranslation")}</span>
      <Switch checked={reader.showTranslation} label={t("quran.showTranslation")} onchange={(v) => reader.setShowTranslation(v)} />
    </div>

    {#if reader.translations.length > 0}
      <div class="field">
        <label class="label" for="quran-translation">{t("quran.translation")}</label>
        <select id="quran-translation" class="select" value={reader.translationId} onchange={changeTranslation}>
          {#each reader.translations as tr (tr.id)}
            <option value={tr.id}>{tr.nameBn}</option>
          {/each}
        </select>
      </div>
    {/if}
  </div>

  {#snippet footer()}
    <Button variant="primary" onclick={onclose}>{t("quran.settingsApply")}</Button>
  {/snippet}
</Modal>

<style>
  .size-row {
    display: flex;
    align-items: center;
    gap: 10px;
  }
  .size-btn {
    border: 1px solid var(--border);
    width: 38px;
    height: 38px;
  }
  .size-btn:disabled {
    opacity: 0.4;
    cursor: not-allowed;
  }
  .size-sample {
    flex: 1;
    min-width: 0;
    text-align: center;
    line-height: 1.9;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .arabic-sample {
    font-family: var(--font-arabic);
    line-height: 1.7;
    direction: rtl;
  }
</style>
