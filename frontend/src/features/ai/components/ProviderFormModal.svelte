<script lang="ts">
  import { onMount } from "svelte";
  import { createAIProvider, updateAIProvider } from "../../../lib/api/ai";
  import { errorText } from "../../../lib/api/errors";
  import { t } from "../../../lib/i18n";
  import { notify } from "../../../lib/stores/notifications.svelte";
  import Button from "../../../lib/ui/forms/Button.svelte";
  import Switch from "../../../lib/ui/forms/Switch.svelte";
  import Modal from "../../../lib/ui/overlay/Modal.svelte";
  import type { AIProvider } from "../types";

  interface Props {
    open: boolean;
    provider?: AIProvider | null;
    onclose: () => void;
    onsaved: () => void;
  }

  let { open, provider = null, onclose, onsaved }: Props = $props();

  let name = $state("");
  let baseUrl = $state("");
  let apiKey = $state("");
  let defaultModel = $state("");
  let enabled = $state(true);
  let busy = $state(false);
  let initFor = $state("");

  $effect(() => {
    if (!open) {
      initFor = "";
      return;
    }
    const key = provider ? `p${provider.id}` : "new";
    if (initFor === key) return;
    initFor = key;
    name = provider?.name ?? "";
    baseUrl = provider?.baseUrl ?? "";
    defaultModel = provider?.defaultModel ?? "";
    enabled = provider?.enabled ?? true;
    apiKey = "";
  });

  onMount(() => {});

  function preset(): void {
    name = "KeyRoute";
    baseUrl = "http://127.0.0.1:11435/v1";
    defaultModel = "auto";
    enabled = true;
  }

  async function submit(): Promise<void> {
    if (!name.trim() || !/^https?:\/\//.test(baseUrl.trim())) {
      notify.toast(t("common.required"), "warning");
      return;
    }
    busy = true;
    try {
      const input: Record<string, unknown> = {
        name: name.trim(),
        baseUrl: baseUrl.trim(),
        defaultModel: defaultModel.trim(),
        enabled,
      };
      if (provider) {
        if (apiKey.trim()) input.apiKey = apiKey.trim();
        await updateAIProvider(provider.id, input);
      } else {
        if (apiKey.trim()) input.apiKey = apiKey.trim();
        await createAIProvider(input);
      }
      notify.toast(t("ai.providerSaved"), "success");
      onsaved();
      onclose();
    } catch (e) {
      notify.toast(errorText(e), "danger");
    } finally {
      busy = false;
    }
  }
</script>

<Modal {open} title={provider ? t("ai.editProvider") : t("ai.addProvider")} onclose={onclose}>
  <div class="stack">
    {#if !provider}
      <div class="preset-row">
        <span class="hint">{t("ai.presetsHint")}</span>
        <Button variant="secondary" size="sm" onclick={preset}>{t("ai.keyRoutePreset")}</Button>
      </div>
    {/if}
    <div class="field">
      <label class="label" for="ap-name">{t("ai.providerName")}</label>
      <input id="ap-name" class="input" type="text" bind:value={name} placeholder={t("ai.providerNamePlaceholder")} />
    </div>
    <div class="field">
      <label class="label" for="ap-url">{t("ai.baseUrl")}</label>
      <input id="ap-url" class="input" type="url" dir="ltr" bind:value={baseUrl} placeholder={t("ai.baseUrlPlaceholder")} />
    </div>
    <div class="field">
      <label class="label" for="ap-key">{t("ai.apiKey")}</label>
      <input id="ap-key" class="input" type="password" dir="ltr" autocomplete="off" bind:value={apiKey} placeholder={t("ai.pasteKey")} />
      <p class="hint">{t("ai.apiKeyHint")}{provider ? ` · ${t("ai.leaveEmptyKeep")}` : ""}</p>
    </div>
    <div class="field">
      <label class="label" for="ap-model">{t("ai.defaultModel")}</label>
      <input id="ap-model" class="input" type="text" dir="ltr" bind:value={defaultModel} placeholder={t("ai.modelPlaceholder")} />
    </div>
    <div class="row-between">
      <span class="label" style="margin:0">{t("ai.enabled")}</span>
      <Switch checked={enabled} label={t("ai.enabled")} onchange={(v) => (enabled = v)} />
    </div>
  </div>
  {#snippet footer()}
    <Button variant="secondary" onclick={onclose}>{t("common.cancel")}</Button>
    <Button variant="primary" disabled={busy} onclick={() => void submit()}>{t("ai.saveProvider")}</Button>
  {/snippet}
</Modal>

<style>
  .preset-row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
    flex-wrap: wrap;
    padding: 9px 11px;
    border-radius: var(--radius-md);
    background: var(--primary-soft);
  }
</style>
