<script lang="ts">
  import { onMount } from "svelte";
  import {
    Check, CircleAlert, Copy, Eye, EyeOff, KeyRound, Play, Plus, Power, RefreshCw, RotateCcw, Server, TriangleAlert,
  } from "lucide-svelte";
  import {
    mcpListCallLog, mcpListServers, mcpRevealToken, mcpRestartServer, mcpRotateToken, mcpSetPort, mcpSetReadOnly,
    mcpStartServer, mcpStatus, mcpStopServer, mcpDeleteServer,
  } from "../../../lib/api/mcp";
  import { errorText } from "../../../lib/api/errors";
  import { onEvent, type ServerStatusPayload } from "../../../lib/api/events";
  import { t } from "../../../lib/i18n";
  import { app } from "../../../lib/stores/app.svelte";
  import { notify } from "../../../lib/stores/notifications.svelte";
  import { copyText } from "../../../lib/utils/share";
  import Button from "../../../lib/ui/forms/Button.svelte";
  import Switch from "../../../lib/ui/forms/Switch.svelte";
  import PageHeader from "../../../lib/ui/layout/PageHeader.svelte";
  import Skeleton from "../../../lib/ui/layout/Skeleton.svelte";
  import EmptyState from "../../../lib/ui/layout/EmptyState.svelte";
  import ConfirmDialog from "../../../lib/ui/overlay/ConfirmDialog.svelte";
  import McpServerCard from "../components/McpServerCard.svelte";
  import McpCallLog from "../components/McpCallLog.svelte";
  import ServerFormModal from "../components/ServerFormModal.svelte";
  import type { McpCallLogRow, McpServerRow, McpStatus } from "../types";

  let status = $state<McpStatus | null>(null);
  let servers = $state<McpServerRow[]>([]);
  let logs = $state<McpCallLogRow[]>([]);
  let loading = $state(true);
  let error = $state("");
  let busy = $state("");
  let portText = $state("");
  let revealed = $state<string | null>(null);
  let copiedField = $state("");
  let showForm = $state(false);
  let editing = $state<McpServerRow | null>(null);
  let pendingDelete = $state<McpServerRow | null>(null);
  let confirmRotate = $state(false);
  let deleting = $state(false);

  const supported = $derived(app.platform.serverSupported && (status?.available ?? true));

  async function load(silent = false): Promise<void> {
    if (!silent) loading = true;
    error = "";
    try {
      const [st, list, log] = await Promise.all([mcpStatus(), mcpListServers(), mcpListCallLog(40)]);
      status = st as McpStatus;
      servers = list as McpServerRow[];
      logs = log as McpCallLogRow[];
      portText = String(status.port);
    } catch (e) {
      error = errorText(e);
    } finally {
      loading = false;
    }
  }

  async function reloadServers(): Promise<void> {
    try {
      const [list, log] = await Promise.all([mcpListServers(), mcpListCallLog(40)]);
      servers = list as McpServerRow[];
      logs = log as McpCallLogRow[];
    } catch {
      /* keep previous */
    }
  }

  onMount(() => {
    void load();
    const offStatus = onEvent<ServerStatusPayload>("server:status", (p) => {
      if (!status) return;
      status = { ...status, running: p.running, port: p.port, url: p.url ?? status.url, error: p.error ?? "" };
    });
    const offChanged = onEvent<{ module: string }>("islamic-guide:changed", (p) => {
      if (p?.module === "mcp") void reloadServers();
    });
    return () => {
      offStatus();
      offChanged();
    };
  });

  async function run(kind: string, fn: () => Promise<McpStatus | void>, okKey = ""): Promise<void> {
    busy = kind;
    try {
      const res = await fn();
      if (res) {
        status = res;
        portText = String(res.port);
      }
      if (okKey) notify.toast(t(okKey), "success");
    } catch (e) {
      notify.toast(errorText(e), "danger");
      try {
        const fresh = (await mcpStatus()) as McpStatus;
        status = fresh;
        portText = String(fresh.port);
      } catch {
        /* keep */
      }
    } finally {
      busy = "";
    }
  }

  function savePort(): void {
    const p = Number(portText);
    if (!Number.isInteger(p) || p < 1024 || p > 65535) {
      notify.toast(t("errors.validation"), "warning");
      return;
    }
    void run("port", async () => (await mcpSetPort(p)) as McpStatus, "mcp.portSaved");
  }

  function toggleReadOnly(v: boolean): void {
    void run("ro", async () => (await mcpSetReadOnly(v)) as McpStatus, "mcp.readOnlySaved");
  }

  async function toggleToken(): Promise<void> {
    if (revealed !== null) {
      revealed = null;
      return;
    }
    busy = "reveal";
    try {
      revealed = await mcpRevealToken();
    } catch (e) {
      notify.toast(errorText(e), "danger");
    } finally {
      busy = "";
    }
  }

  async function doRotate(): Promise<void> {
    confirmRotate = false;
    busy = "rotate";
    try {
      const token = await mcpRotateToken();
      revealed = token;
      const fresh = (await mcpStatus()) as McpStatus;
      status = fresh;
      portText = String(fresh.port);
      notify.toast(t("mcp.tokenRotated"), "success");
    } catch (e) {
      notify.toast(errorText(e), "danger");
    } finally {
      busy = "";
    }
  }

  async function copyValue(field: string, value: string): Promise<void> {
    const ok = await copyText(value);
    if (!ok) {
      notify.toast(t("errors.copyFailed"), "danger");
      return;
    }
    copiedField = field;
    notify.toast(t(field === "token" ? "mcp.copied" : field === "url" ? "mcp.urlCopied" : "common.copied"), "success");
    setTimeout(() => {
      if (copiedField === field) copiedField = "";
    }, 1500);
  }

  function snippet(): string {
    const token = revealed ?? (status?.tokenPrefix ? `${status.tokenPrefix}…` : "YOUR_TOKEN");
    return JSON.stringify(
      {
        mcpServers: {
          "islamic-guide": {
            type: "http",
            url: status?.url ?? "",
            headers: { Authorization: `Bearer ${token}` },
          },
        },
      },
      null,
      2,
    );
  }

  function openAdd(): void {
    editing = null;
    showForm = true;
  }

  function openEdit(s: McpServerRow): void {
    editing = s;
    showForm = true;
  }

  async function confirmDelete(): Promise<void> {
    if (!pendingDelete) return;
    deleting = true;
    try {
      await mcpDeleteServer(pendingDelete.id);
      notify.toast(t("mcp.deleted"), "info");
      pendingDelete = null;
      await reloadServers();
    } catch (e) {
      notify.toast(errorText(e), "danger");
    } finally {
      deleting = false;
    }
  }
</script>

<div class="page">
  <PageHeader title={t("nav.titleMCPServer")} subtitle={t("mcp.server")} back={true} onback={() => app.goBack()} />

  {#if loading && !status}
    <div class="stack">
      <div class="card"><Skeleton lines={5} /></div>
      <div class="card"><Skeleton lines={4} /></div>
    </div>
  {:else if error && !status}
    <div class="card empty">
      <TriangleAlert size={26} strokeWidth={1.75} />
      <p class="empty-title">{error}</p>
      <Button variant="secondary" onclick={() => void load()}>{t("common.retry")}</Button>
    </div>
  {:else if status}
    <div class="stack-lg">
      {#if !supported}
        <div class="card notice">
          <CircleAlert size={18} strokeWidth={1.75} />
          <span>{t("mcp.disabledAndroid")}</span>
        </div>
      {:else}
        <section class="card stack">
          <div class="row-between">
            <div class="row" style="gap:8px">
              <span class="icon-box"><Server size={18} strokeWidth={1.75} /></span>
              <h2 class="section-title" style="margin:0">{t("mcp.statusTitle")}</h2>
            </div>
            <span class="badge {status.running ? 'badge-primary' : ''}">
              <span class="dot {status.running ? 'on' : ''}" aria-hidden="true"></span>
              {status.running ? t("mcp.running") : t("mcp.stopped")}
            </span>
          </div>

          {#if status.error}
            <div class="notice danger">
              <CircleAlert size={16} strokeWidth={1.75} />
              <span class="grow">{status.error}: {t("mcp.serverError")}</span>
            </div>
          {/if}

          <div class="field">
            <label class="label" for="mcp-url">{t("mcp.url")}</label>
            <div class="input-row">
              <input id="mcp-url" class="input" type="text" dir="ltr" readonly value={status.url} />
              <Button variant="secondary" size="sm" onclick={() => void copyValue("url", status!.url)}>
                {#if copiedField === "url"}<Check size={14} strokeWidth={2} />{:else}<Copy size={14} strokeWidth={1.75} />{/if}
                {t("mcp.copy")}
              </Button>
            </div>
          </div>

          <div class="row-wrap" style="gap:8px">
            {#if status.running}
              <Button variant="secondary" size="sm" disabled={busy !== ""} onclick={() => void run("stop", async () => (await mcpStopServer()) as McpStatus)}>
                <Power size={15} strokeWidth={1.75} />{t("mcp.stop")}
              </Button>
              <Button variant="secondary" size="sm" disabled={busy !== ""} onclick={() => void run("restart", async () => (await mcpRestartServer()) as McpStatus)}>
                <RotateCcw size={15} strokeWidth={1.75} />{t("mcp.restart")}
              </Button>
            {:else}
              <Button variant="primary" size="sm" disabled={busy !== ""} onclick={() => void run("start", async () => (await mcpStartServer()) as McpStatus)}>
                <Play size={15} strokeWidth={1.75} />{t("mcp.start")}
              </Button>
            {/if}
            <Button variant="ghost" size="sm" disabled={busy !== ""} onclick={() => void load(true)}>
              <RefreshCw size={14} strokeWidth={1.75} />{t("common.refresh")}
            </Button>
          </div>

          <div class="field">
            <label class="label" for="mcp-port">{t("mcp.portLabel")}</label>
            <div class="input-row">
              <input id="mcp-port" class="input port-input tabular" type="number" min="1024" max="65535" dir="ltr" bind:value={portText} />
              <Button variant="secondary" size="sm" disabled={busy === "port"} onclick={savePort}>{t("common.save")}</Button>
            </div>
            <p class="hint">{t("mcp.portHint")}</p>
          </div>

          <div class="setting-row">
            <div class="grow">
              <div class="row-title">{t("mcp.readOnly")}</div>
              <p class="hint" style="margin:2px 0 0">{t("mcp.readOnlyHint")}</p>
            </div>
            <Switch checked={status.readOnly} disabled={busy === "ro"} label={t("mcp.readOnly")} onchange={toggleReadOnly} />
          </div>
        </section>

        <section class="card stack">
          <div class="row" style="gap:8px">
            <span class="icon-box"><KeyRound size={18} strokeWidth={1.75} /></span>
            <h2 class="section-title" style="margin:0">{t("mcp.tokenTitle")}</h2>
          </div>
          {#if status.hasToken}
            <div class="field">
              <span class="label">{t("mcp.token")} <span class="hint">({t("mcp.tokenPrefix")}: <code dir="ltr">{status.tokenPrefix}…</code>)</span></span>
              <div class="input-row">
                <input class="input mono" type="text" dir="ltr" readonly value={revealed ?? "••••••••••••••••••••••••"} />
                <Button variant="secondary" size="sm" disabled={busy === "reveal"} onclick={() => void toggleToken()}>
                  {#if revealed !== null}<EyeOff size={14} strokeWidth={1.75} />{t("mcp.hide")}{:else}<Eye size={14} strokeWidth={1.75} />{t("mcp.reveal")}{/if}
                </Button>
                {#if revealed !== null}
                  <Button variant="secondary" size="sm" onclick={() => void copyValue("token", revealed ?? "")}>
                    {#if copiedField === "token"}<Check size={14} strokeWidth={2} />{:else}<Copy size={14} strokeWidth={1.75} />{/if}
                    {t("mcp.copy")}
                  </Button>
                {/if}
              </div>
              <p class="hint">{t("mcp.tokenWarning")}</p>
            </div>
          {:else}
            <p class="hint" style="margin:0">{t("mcp.noToken")}</p>
          {/if}
          <div>
            <Button variant="danger-soft" size="sm" disabled={busy === "rotate"} onclick={() => (confirmRotate = true)}>
              <RotateCcw size={14} strokeWidth={1.75} />{t("mcp.rotate")}
            </Button>
          </div>
        </section>

        <section class="card stack">
          <div class="row-between">
            <div>
              <h2 class="section-title" style="margin:0">{t("mcp.clientSnippet")}</h2>
              <p class="hint" style="margin:3px 0 0">{t("mcp.clientConfigHint")}</p>
            </div>
            <Button variant="secondary" size="sm" onclick={() => void copyValue("snippet", snippet())}>
              {#if copiedField === "snippet"}<Check size={14} strokeWidth={2} />{:else}<Copy size={14} strokeWidth={1.75} />{/if}
              {t("mcp.copySnippet")}
            </Button>
          </div>
          <pre class="snippet" dir="ltr">{snippet()}</pre>
        </section>

        <section>
          <div class="row-between" style="margin-bottom:10px">
            <h2 class="section-title" style="margin:0">{t("mcp.externalServers")}</h2>
            <Button size="sm" onclick={openAdd}><Plus size={15} strokeWidth={2} />{t("mcp.addServer")}</Button>
          </div>
          {#if servers.length === 0}
            <div class="card">
              <EmptyState title={t("mcp.noServers")} text={t("mcp.clientConfigHint")}>
                <Button onclick={openAdd}><Plus size={15} strokeWidth={2} />{t("mcp.addServer")}</Button>
              </EmptyState>
            </div>
          {:else}
            <div class="stack">
              {#each servers as srv (srv.id)}
                <McpServerCard server={srv} onchanged={() => void reloadServers()} onedit={openEdit} ondelete={(s) => (pendingDelete = s)} />
              {/each}
            </div>
          {/if}
        </section>
      {/if}

      <McpCallLog {logs} onrefresh={() => void reloadServers()} />
    </div>
  {/if}

  <ServerFormModal open={showForm} server={editing} onclose={() => (showForm = false)} onsaved={() => void reloadServers()} />
  <ConfirmDialog
    open={pendingDelete !== null}
    title={t("mcp.deleteServer")}
    message={t("common.deleteConfirm")}
    confirmLabel={t("common.delete")}
    cancelLabel={t("common.cancel")}
    danger={true}
    busy={deleting}
    onconfirm={() => void confirmDelete()}
    onclose={() => (pendingDelete = null)}
  />
  <ConfirmDialog
    open={confirmRotate}
    title={t("mcp.rotate")}
    message={t("mcp.rotateConfirm")}
    confirmLabel={t("common.confirm")}
    cancelLabel={t("common.cancel")}
    danger={true}
    busy={busy === "rotate"}
    onconfirm={() => void doRotate()}
    onclose={() => (confirmRotate = false)}
  />
</div>

<style>
  .notice {
    display: flex;
    align-items: center;
    gap: 9px;
    padding: 11px 13px;
    border-radius: var(--radius-md);
    background: var(--accent-soft);
    color: var(--accent-foreground);
    font-size: var(--type-sm);
    line-height: 1.7;
  }
  .notice.danger {
    background: var(--danger-soft);
    color: var(--danger);
    font-weight: 600;
  }
  .dot {
    width: 7px;
    height: 7px;
    border-radius: 50%;
    background: var(--text-muted);
    display: inline-block;
    margin-inline-end: 5px;
  }
  .dot.on {
    background: var(--primary);
    box-shadow: 0 0 0 3px var(--primary-soft);
  }
  .input-row {
    display: flex;
    align-items: center;
    gap: 6px;
    flex-wrap: wrap;
  }
  .input-row .input {
    flex: 1;
    min-width: 150px;
  }
  .port-input {
    max-width: 160px;
    flex: 0 1 160px !important;
  }
  .mono {
    font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
    font-size: 12.5px;
  }
  .row-title {
    font-size: var(--type-sm);
    font-weight: 600;
    color: var(--text);
  }
  .snippet {
    margin: 0;
    padding: 12px 14px;
    border-radius: var(--radius-md);
    background: var(--surface-muted);
    border: 1px solid var(--border);
    font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
    font-size: 12px;
    line-height: 1.7;
    color: var(--text);
    overflow-x: auto;
    text-align: left;
  }
  .log-side {
    display: flex;
    align-items: center;
    gap: 8px;
    flex-wrap: wrap;
  }
</style>
