<script lang="ts">
  import { onMount } from "svelte";
  import { ArrowLeft, Save, Trash2, TriangleAlert } from "lucide-svelte";
  import { createCustomDua, deleteCustomDua, getDua, updateCustomDua } from "../../../lib/api/duas";
  import { errorText } from "../../../lib/api/errors";
  import { t } from "../../../lib/i18n";
  import { app } from "../../../lib/stores/app.svelte";
  import { notify } from "../../../lib/stores/notifications.svelte";
  import Button from "../../../lib/ui/forms/Button.svelte";
  import IconButton from "../../../lib/ui/forms/IconButton.svelte";
  import Stepper from "../../../lib/ui/forms/Stepper.svelte";
  import PageHeader from "../../../lib/ui/layout/PageHeader.svelte";
  import Skeleton from "../../../lib/ui/layout/Skeleton.svelte";
  import ConfirmDialog from "../../../lib/ui/overlay/ConfirmDialog.svelte";
  import type { RouteParams } from "../../../lib/routing/types";
  import type { Dua } from "../types";

  let { params = {} }: { params?: RouteParams } = $props();
  const customCategoryId = 1000;
  const duaId = $derived(Number(params.id) || 0);
  const isEdit = $derived(duaId > 0);

  let title = $state("");
  let textAr = $state("");
  let translit = $state("");
  let meaning = $state("");
  let reference = $state("");
  let repeat = $state(1);
  let loading = $state(true);
  let error = $state("");
  let saving = $state(false);
  let confirmDelete = $state(false);

  async function load(): Promise<void> {
    loading = true;
    error = "";
    if (!duaId) {
      loading = false;
      return;
    }
    try {
      const d = (await getDua(duaId)) as Dua;
      title = d.titleBn;
      textAr = d.textAr;
      translit = d.transliterationBn;
      meaning = d.meaningBn;
      reference = d.referenceBn;
      repeat = d.repeatCount || 1;
    } catch (e) {
      error = errorText(e);
    } finally {
      loading = false;
    }
  }

  onMount(() => { void load(); });

  function backToCustom(): void {
    app.navigate("duas.category", { categoryId: customCategoryId, title: t("duas.customTitle") }, { replace: true });
  }

  async function save(): Promise<void> {
    if (saving) return;
    const input = {
      titleBn: title.trim(),
      textAr: textAr.trim(),
      transliterationBn: translit.trim(),
      meaningBn: meaning.trim(),
      referenceBn: reference.trim(),
      repeatCount: repeat,
    };
    if (!input.titleBn || (!input.textAr && !input.transliterationBn && !input.meaningBn)) {
      notify.toast(t("duas.customFieldsRequired"), "warning");
      return;
    }
    saving = true;
    try {
      if (isEdit) await updateCustomDua(duaId, input);
      else await createCustomDua(input);
      notify.toast(t("duas.customSaved"), "success");
      backToCustom();
    } catch (e) {
      notify.toast(errorText(e), "danger");
    } finally {
      saving = false;
    }
  }

  async function doDelete(): Promise<void> {
    if (!isEdit) return;
    saving = true;
    try {
      await deleteCustomDua(duaId);
      confirmDelete = false;
      notify.toast(t("duas.customDeleted"), "info");
      backToCustom();
    } catch (e) {
      notify.toast(errorText(e), "danger");
    } finally {
      saving = false;
    }
  }
</script>

<div class="page narrow">
  <PageHeader
    title={isEdit ? t("duas.editCustom") : t("duas.newCustom")}
    subtitle={t("duas.customTitle")}
    back={true}
    onback={() => app.goBack()}
  >
    {#snippet actions()}
      {#if isEdit}
        <IconButton label={t("duas.deleteCustom")} onclick={() => (confirmDelete = true)}>
          <Trash2 size={19} strokeWidth={1.75} />
        </IconButton>
      {/if}
    {/snippet}
  </PageHeader>

  {#if loading}
    <div class="card"><Skeleton lines={7} height={20} /></div>
  {:else if error}
    <div class="card empty">
      <TriangleAlert size={26} strokeWidth={1.75} />
      <p class="empty-title">{error}</p>
      <Button variant="secondary" onclick={() => void load()}>{t("common.retry")}</Button>
    </div>
  {:else}
    <form class="card stack custom-form" onsubmit={(ev) => { ev.preventDefault(); void save(); }}>
      <p class="hint custom-note">{t("duas.customHint")}</p>

      <div class="field">
        <label class="label" for="cd-title">{t("duas.titleLabel")}</label>
        <input id="cd-title" class="input" type="text" bind:value={title} placeholder={t("duas.titlePlaceholder")} />
      </div>

      <div class="field">
        <label class="label" for="cd-ar">{t("duas.arabicLabel")}</label>
        <textarea id="cd-ar" class="input ar-input" dir="rtl" lang="ar" rows="3" bind:value={textAr} placeholder={t("duas.arabicPlaceholder")}></textarea>
      </div>

      <div class="field">
        <label class="label" for="cd-translit">{t("duas.translitLabel")}</label>
        <textarea id="cd-translit" class="input" rows="3" bind:value={translit} placeholder={t("duas.translitPlaceholder")}></textarea>
      </div>

      <div class="field">
        <label class="label" for="cd-meaning">{t("duas.meaningLabel")}</label>
        <textarea id="cd-meaning" class="input" rows="3" bind:value={meaning} placeholder={t("duas.meaningPlaceholder")}></textarea>
      </div>

      <div class="two-col">
        <div class="field">
          <label class="label" for="cd-ref">{t("duas.referenceLabel")}</label>
          <input id="cd-ref" class="input" type="text" bind:value={reference} placeholder={t("duas.referencePlaceholder")} />
        </div>
        <div class="field">
          <span class="label" id="cd-repeat-label">{t("duas.repeatLabel")}</span>
          <div class="stepper-row">
            <Stepper value={repeat} min={1} max={1000} step={1} onchange={(v) => (repeat = v)} />
          </div>
        </div>
      </div>

      <div class="row-between form-foot">
        <Button variant="secondary" type="button" onclick={() => app.goBack()}>
          <ArrowLeft size={15} strokeWidth={1.75} />{t("common.back")}
        </Button>
        <Button type="submit" disabled={saving}>
          <Save size={15} strokeWidth={1.75} />{saving ? t("common.saving") : t("duas.saveCustom")}
        </Button>
      </div>
    </form>
  {/if}

  <ConfirmDialog
    open={confirmDelete}
    title={t("duas.deleteCustom")}
    message={t("duas.confirmDeleteCustom")}
    confirmLabel={t("common.delete")}
    cancelLabel={t("common.cancel")}
    danger={true}
    busy={saving}
    onconfirm={() => void doDelete()}
    onclose={() => (confirmDelete = false)}
  />
</div>

<style>
  .narrow {
    max-width: 780px;
  }
  .custom-form {
    gap: 14px;
  }
  .custom-note {
    margin: 0;
    padding: 10px 12px;
    border-radius: var(--radius-md);
    background: var(--primary-soft);
    color: var(--primary);
    font-weight: 500;
  }
  .ar-input {
    font-family: var(--font-arabic);
    font-size: 1.35em;
    line-height: 2;
    text-align: right;
    min-height: 112px;
    resize: vertical;
  }
  #cd-translit,
  #cd-meaning {
    min-height: 92px;
    resize: vertical;
  }
  .two-col {
    display: grid;
    grid-template-columns: minmax(0, 1.3fr) minmax(0, 1fr);
    gap: 12px;
    align-items: end;
  }
  .stepper-row {
    display: flex;
    align-items: center;
    min-height: 44px;
  }
  .form-foot {
    gap: 10px;
    padding-top: 12px;
    border-top: 1px solid var(--border);
  }
  @media (max-width: 560px) {
    .two-col {
      grid-template-columns: minmax(0, 1fr);
    }
  }
</style>
