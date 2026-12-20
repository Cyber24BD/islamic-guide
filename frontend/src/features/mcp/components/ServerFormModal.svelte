<script lang="ts">
  import { mcpCreateServer, mcpUpdateServer } from "../../../lib/api/mcp";
  import { errorText } from "../../../lib/api/errors";
  import { t } from "../../../lib/i18n";
  import { notify } from "../../../lib/stores/notifications.svelte";
  import Button from "../../../lib/ui/forms/Button.svelte";
  import Switch from "../../../lib/ui/forms/Switch.svelte";
  import Modal from "../../../lib/ui/overlay/Modal.svelte";
  import type { McpServerRow } from "../types";

  interface Props {
    open: boolean;
    server?: McpServerRow | null;
    onclose: () => void;
    onsaved: () => void;
  }

  let { open, server = null, onclose, onsaved }: Props = $props();

  let name = $state("");
  let transport = $state("stdio");
  let command = $state("");
  let argsText = $state("");
  let url = $state("");
  let cwd = $state("");
  let headersText = $state("");
  let envText = $state("");
  let enabled = $state(true);
  let busy = $state(false);
  let initFor = $state("");

  function kvToText(obj: Record<string, string> | null): string {
    if (!obj) return "";
    return Object.entries(obj).map(([k, v]) => `${k}=${v}`).join("\n");
  }

  function parseKv(text: string): Record<string, string> | null {
    const out: Record<string, string> = {};
    for (const line of text.split("\n")) {
      const idx = line.indexOf("=");
      if (idx <= 0) continue;
      const k = line.slice(0, idx).trim();
      const v = line.slice(idx + 1).trim();
      if (k) out[k] = v;
    }
    return Object.keys(out).length > 0 ? out : null;
  }

  $effect(() => {
    if (!open) {
      initFor = "";
      return;
    }
    const key = server ? `s${server.id}` : "new";
    if (initFor === key) return;
    initFor = key;
    name = server?.name ?? "";
    transport = server?.transport === "http" ? "http" : "stdio";
    command = server?.command ?? "";
    argsText = (server?.args ?? []).join("\n");
    url = server?.url ?? "";
    cwd = server?.cwd ?? "";
    headersText = kvToText(server?.headers ?? null);
    envText = kvToText(server?.env ?? null);
    enabled = server?.enabled ?? true;
  });

  async function submit(): Promise<void> {
    if (!name.trim()) {
      notify.toast(t("common.required"), "warning");
      return;
    }
    if (transport === "stdio" && !command.trim()) {
      notify.toast(t("common.required"), "warning");
      return;
    }
    if (transport === "http" && !url.trim()) {
      notify.toast(t("common.required"), "warning");
      return;
    }
    busy = true;
    try {
      const args = argsText.split("\n").map((s) => s.trim()).filter((s) => s.length > 0);
      const input: Record<string, unknown> = {
        name: name.trim(),
        transport,
        command: transport === "stdio" ? command.trim() : "",
        args: transport === "stdio" && args.length > 0 ? args : null,
        env: transport === "stdio" ? parseKv(envText) : null,
        cwd: transport === "stdio" ? cwd.trim() : "",
        url: transport === "http" ? url.trim() : "",
        headers: transport === "http" ? parseKv(headersText) : null,
        enabled,
      };
      if (server) await mcpUpdateServer(server.id, input);
      else await mcpCreateServer(input);
      notify.toast(t("mcp.saved"), "success");
      onsaved();
      onclose();
    } catch (e) {
      notify.toast(errorText(e), "danger");
    } finally {
      busy = false;
    }
  }
</script>

<Modal {open} title={server ? t("mcp.editServer") : t("mcp.addServer")} onclose={onclose}>
  <div class="stack">
    <div class="field">
      <label class="label" for="ms-name">{t("mcp.serverName")}</label>
      <input id="ms-name" class="input" type="text" dir="ltr" bind:value={name} placeholder="time" />
    </div>
    <div class="field">
      <span class="label">{t("mcp.transport")}</span>
      <div class="segmented">
        <button type="button" class="seg-btn {transport === 'stdio' ? 'on' : ''}" onclick={() => (transport = "stdio")}>{t("mcp.stdio")}</button>
        <button type="button" class="seg-btn {transport === 'http' ? 'on' : ''}" onclick={() => (transport = "http")}>{t("mcp.http")}</button>
      </div>
    </div>

    {#if transport === "stdio"}
      <div class="field">
        <label class="label" for="ms-cmd">{t("mcp.command")}</label>
        <input id="ms-cmd" class="input" type="text" dir="ltr" bind:value={command} placeholder={t("mcp.commandPlaceholder")} />
      </div>
      <div class="field">
        <label class="label" for="ms-args">{t("mcp.args")}</label>
        <textarea id="ms-args" class="input mono" rows="3" dir="ltr" bind:value={argsText}></textarea>
      </div>
      <div class="field">
        <label class="label" for="ms-cwd">{t("mcp.cwd")}</label>
        <input id="ms-cwd" class="input" type="text" dir="ltr" bind:value={cwd} />
      </div>
      <div class="field">
        <label class="label" for="ms-env">{t("mcp.envLabel")}</label>
        <textarea id="ms-env" class="input mono" rows="2" dir="ltr" bind:value={envText}></textarea>
      </div>
    {:else}
      <div class="field">
        <label class="label" for="ms-url">{t("mcp.urlLabel")}</label>
        <input id="ms-url" class="input" type="url" dir="ltr" bind:value={url} placeholder={t("mcp.urlPlaceholder")} />
      </div>
      <div class="field">
        <label class="label" for="ms-hdr">{t("mcp.headers")}</label>
        <textarea id="ms-hdr" class="input mono" rows="2" dir="ltr" bind:value={headersText}></textarea>
      </div>
    {/if}

    <div class="row-between">
      <span class="label" style="margin:0">{t("mcp.enabled")}</span>
      <Switch checked={enabled} label={t("mcp.enabled")} onchange={(v) => (enabled = v)} />
    </div>
  </div>
  {#snippet footer()}
    <Button variant="secondary" onclick={onclose}>{t("common.cancel")}</Button>
    <Button variant="primary" disabled={busy} onclick={() => void submit()}>{t("mcp.saveServer")}</Button>
  {/snippet}
</Modal>

<style>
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
  .mono {
    font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
    font-size: 12.5px;
    line-height: 1.7;
    resize: vertical;
  }
</style>
