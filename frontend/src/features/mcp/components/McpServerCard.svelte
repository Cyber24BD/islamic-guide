<script lang="ts">
  import { ChevronDown, Pencil, RefreshCw, Trash2, Wrench } from "lucide-svelte";
  import { mcpSetToolEnabled, mcpSyncServer, mcpUpdateServer } from "../../../lib/api/mcp";
  import { errorText } from "../../../lib/api/errors";
  import { t } from "../../../lib/i18n";
  import { toBn } from "../../../lib/i18n/format";
  import { notify } from "../../../lib/stores/notifications.svelte";
  import Button from "../../../lib/ui/forms/Button.svelte";
  import Switch from "../../../lib/ui/forms/Switch.svelte";
  import type { McpServerRow } from "../types";

  interface Props {
    server: McpServerRow;
    onchanged: () => void;
    onedit: (server: McpServerRow) => void;
    ondelete: (server: McpServerRow) => void;
  }

  let { server, onchanged, onedit, ondelete }: Props = $props();

  let open = $state(false);
  let busy = $state("");
  let syncInfo = $state("");

  const summary = $derived(
    server.transport === "http" ? server.url : [server.command, ...(server.args ?? [])].join(" "),
  );

  async function toggleEnabled(v: boolean): Promise<void> {
    busy = "enable";
    try {
      await mcpUpdateServer(server.id, {
        name: server.name,
        transport: server.transport,
        command: server.command,
        args: server.args,
        env: server.env,
        cwd: server.cwd,
        url: server.url,
        headers: server.headers,
        enabled: v,
      });
      onchanged();
    } catch (e) {
      notify.toast(errorText(e), "danger");
    } finally {
      busy = "";
    }
  }

  async function sync(): Promise<void> {
    busy = "sync";
    try {
      const res = await mcpSyncServer(server.id);
      syncInfo = res?.message || t("mcp.toolsSynced", { count: toBn(res?.toolCount ?? 0) });
      open = true;
      notify.toast(res?.message || t("mcp.connected"), "success");
      onchanged();
    } catch (e) {
      notify.toast(errorText(e), "danger");
    } finally {
      busy = "";
    }
  }

  async function toggleTool(toolName: string, enabled: boolean): Promise<void> {
    busy = `tool-${toolName}`;
    try {
      await mcpSetToolEnabled(server.id, toolName, enabled);
      onchanged();
    } catch (e) {
      notify.toast(errorText(e), "danger");
    } finally {
      busy = "";
    }
  }
</script>

<article class="card srv-card {server.enabled ? '' : 'off'}">
  <header class="srv-head">
    <div class="srv-main">
      <div class="row-wrap" style="gap:6px">
        <h3 class="srv-name" dir="ltr">{server.name}</h3>
        <span class="chip" dir="ltr">{server.transport === "http" ? t("mcp.http") : t("mcp.stdio")}</span>
        {#if !server.enabled}<span class="badge">{t("common.disabled")}</span>{/if}
      </div>
      <code class="srv-cmd" dir="ltr">{summary}</code>
    </div>
    <Switch
      checked={server.enabled}
      disabled={busy === "enable"}
      label={t("mcp.enabled")}
      onchange={(v) => void toggleEnabled(v)}
    />
  </header>

  {#if syncInfo}<p class="hint" style="margin:0">{syncInfo}</p>{/if}

  <footer class="srv-actions">
    <Button variant="secondary" size="sm" disabled={!server.enabled || busy === "sync"} onclick={() => void sync()}>
      <RefreshCw size={14} strokeWidth={1.75} />{busy === "sync" ? t("mcp.testing") : t("mcp.testConnection")}
    </Button>
    <Button variant="ghost" size="sm" onclick={() => (open = !open)}>
      <Wrench size={14} strokeWidth={1.75} />{t("mcp.tools")} ({toBn(server.tools.length)})
      <ChevronDown size={14} strokeWidth={1.75} style="transform:{open ? 'rotate(180deg)' : 'none'};transition:transform .15s" />
    </Button>
    <Button variant="ghost" size="sm" onclick={() => onedit(server)}>
      <Pencil size={14} strokeWidth={1.75} />{t("common.edit")}
    </Button>
    <Button variant="ghost" size="sm" onclick={() => ondelete(server)}>
      <Trash2 size={14} strokeWidth={1.75} />{t("common.delete")}
    </Button>
  </footer>

  {#if open}
    <div class="tool-list">
      {#if server.tools.length === 0}
        <p class="hint" style="margin:0">{t("mcp.noTools")}</p>
      {:else}
        {#each server.tools as tool (tool.toolName)}
          <div class="tool-row">
            <div class="tool-main">
              <div class="row-wrap" style="gap:5px">
                <span class="tool-name" dir="ltr">{tool.toolName}</span>
                {#if tool.readOnly}<span class="badge badge-primary">{t("mcp.readOnlyTool")}</span>{/if}
                <span class="registered" dir="ltr">{tool.registeredName}</span>
              </div>
              {#if tool.description}<p class="hint" style="margin:2px 0 0">{tool.description}</p>{/if}
            </div>
            <Switch
              checked={tool.enabled}
              disabled={busy === `tool-${tool.toolName}`}
              label={tool.toolName}
              onchange={(v) => void toggleTool(tool.toolName, v)}
            />
          </div>
        {/each}
      {/if}
    </div>
  {/if}
</article>

<style>
  .srv-card {
    display: flex;
    flex-direction: column;
    gap: 10px;
  }
  .srv-card.off {
    opacity: 0.82;
  }
  .srv-head {
    display: flex;
    align-items: flex-start;
    justify-content: space-between;
    gap: 10px;
  }
  .srv-main {
    display: flex;
    flex-direction: column;
    gap: 4px;
    min-width: 0;
    flex: 1;
  }
  .srv-name {
    margin: 0;
    font-size: var(--type-h3);
    font-weight: 700;
  }
  .srv-cmd {
    font-size: 12px;
    color: var(--text-muted);
    overflow-wrap: anywhere;
    line-height: 1.6;
  }
  .srv-actions {
    display: flex;
    flex-wrap: wrap;
    gap: 6px;
    padding-top: 9px;
    border-top: 1px solid var(--border);
  }
  .tool-list {
    display: flex;
    flex-direction: column;
    gap: 6px;
    padding: 10px;
    border-radius: var(--radius-md);
    background: var(--surface-muted);
  }
  .tool-row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 10px;
    padding: 8px 10px;
    border-radius: var(--radius-sm);
    background: var(--surface);
    border: 1px solid var(--border);
  }
  .tool-main {
    min-width: 0;
    flex: 1;
  }
  .tool-name {
    font-size: var(--type-sm);
    font-weight: 600;
  }
  .registered {
    font-size: 11px;
    color: var(--text-muted);
    overflow-wrap: anywhere;
  }
</style>
