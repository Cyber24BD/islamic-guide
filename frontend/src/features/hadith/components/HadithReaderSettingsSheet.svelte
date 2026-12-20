<script lang="ts">
  import { Minus, Plus, RotateCcw } from "lucide-svelte";
  import { t } from "../../../lib/i18n";
  import Button from "../../../lib/ui/forms/Button.svelte";
  import Switch from "../../../lib/ui/forms/Switch.svelte";
  import Modal from "../../../lib/ui/overlay/Modal.svelte";
  import { hadithReader } from "../state/reader.svelte";

  interface Props {
    open: boolean;
    onclose: () => void;
  }

  let { open, onclose }: Props = $props();

  function reset(): void {
    hadithReader.setArabicStep(1);
    hadithReader.setBanglaStep(1);
    hadithReader.setShowArabic(true);
    hadithReader.setShowBangla(true);
  }
</script>

<Modal {open} title={t("hadith.readingSettings")} size="sm" {onclose}>
  <div class="stack-lg">
    <div class="field">
      <span class="label">{t("hadith.arabicSize")}</span>
      <div class="size-row">
        <button type="button" class="icon-btn size-btn" aria-label={t("hadith.smaller")} disabled={hadithReader.arabicStep <= 0} onclick={() => hadithReader.setArabicStep(hadithReader.arabicStep - 1)}>
          <Minus size={16} strokeWidth={2} />
        </button>
        <span class="size-sample arabic-sample" lang="ar" dir="rtl" style="font-size:{hadithReader.arabicPx}px">صلى الله عليه وسلم</span>
        <button type="button" class="icon-btn size-btn" aria-label={t("hadith.larger")} disabled={hadithReader.arabicStep >= 3} onclick={() => hadithReader.setArabicStep(hadithReader.arabicStep + 1)}>
          <Plus size={16} strokeWidth={2} />
        </button>
      </div>
    </div>

    <div class="field">
      <span class="label">{t("hadith.banglaSize")}</span>
      <div class="size-row">
        <button type="button" class="icon-btn size-btn" aria-label={t("hadith.smaller")} disabled={hadithReader.banglaStep <= 0} onclick={() => hadithReader.setBanglaStep(hadithReader.banglaStep - 1)}>
          <Minus size={16} strokeWidth={2} />
        </button>
        <span class="size-sample" style="font-size:{hadithReader.banglaPx}px">{t("hadith.sizeSample")}</span>
        <button type="button" class="icon-btn size-btn" aria-label={t("hadith.larger")} disabled={hadithReader.banglaStep >= 3} onclick={() => hadithReader.setBanglaStep(hadithReader.banglaStep + 1)}>
          <Plus size={16} strokeWidth={2} />
        </button>
      </div>
    </div>

    <div class="row-between">
      <span class="label">{t("hadith.showArabic")}</span>
      <Switch checked={hadithReader.showArabic} label={t("hadith.showArabic")} onchange={(v) => hadithReader.setShowArabic(v)} />
    </div>
    <div class="row-between">
      <span class="label">{t("hadith.showBangla")}</span>
      <Switch checked={hadithReader.showBangla} label={t("hadith.showBangla")} onchange={(v) => hadithReader.setShowBangla(v)} />
    </div>
  </div>

  {#snippet footer()}
    <Button variant="ghost" size="sm" onclick={reset}>
      <RotateCcw size={14} strokeWidth={2} />{t("hadith.readerReset")}
    </Button>
    <Button variant="primary" onclick={onclose}>{t("hadith.readerApply")}</Button>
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
    line-height: 1.8;
    direction: rtl;
  }
</style>
