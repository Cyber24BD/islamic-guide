<script lang="ts">
  import { onMount } from "svelte";
  import {
    CircleCheck, CircleAlert, Pencil, PlugZap, Plus, RefreshCw, RotateCcw, Server, Trash2, TriangleAlert,
  } from "lucide-svelte";
  import {
    deleteAIProvider, fetchAIModels, listAIProviders, listAIAudit, setDefaultAIModel, testAIProvider,
    undoAIAudit, updateAIProvider,
  } from "../../../lib/api/ai";
  import { errorText } from "../../../lib/api/errors";
  import { t } from "../../../lib/i18n";
  import { toBn, formatDateTimeBn, formatTimeShort } from "../../../lib/i18n/format";
  import { app } from "../../../lib/stores/app.svelte";
  import { notify } from "../../../lib/stores/notifications.svelte";
  import Button from "../../../lib/ui/forms/Button.svelte";
  import Switch from "../../../lib/ui/forms/Switch.svelte";
  import PageHeader from "../../../lib/ui/layout/PageHeader.svelte";
  import Skeleton from "../../../lib/ui/layout/Skeleton.svelte";
  import EmptyState from "../../../lib/ui/layout/EmptyState.svelte";
  import ConfirmDialog from "../../../lib/ui/overlay/ConfirmDialog.svelte";
  import ProviderFormModal from "../components/ProviderFormModal.svelte";
  import type { AIAuditRow, AIModel, AIProvider, AIProviderTestResult } from "../types";

  let providers = $state<AIProvider[]>([]);
  let audit = $state<AIAuditRow[]>([]);
  let loading = $state(true);
  let error = $state("");
  let busyId = $state(0);
  let busyUndo = $state(0);
  let busy = $state(false);

  let showForm = $state(false);
  let editing = $state<AIProvider | null>(null);
  let pendingDelete = $state<AIProvider | null>(null);

  let results = $state<Record<number, AIProviderTestResult>>({});
  let models = $state<Record<number, AIModel[]>>({});
  let expanded = $state<Record<number, boolean>>({});

  async function load(): Promise<void> {
    loading = true;
    error = "";
    try {
      const [ps, au] = await Promise.all([listAIProviders(), listAIAudit(50, 0)]);
      providers = ps as AIProvider[];
      audit = au as AIAuditRow[];
    } catch (e) {
      error = errorText(e);
    } finally {
      loading = false;
    }
  }

  async function loadAudit(): Promise<void> {
    try {
      audit = (await listAIAudit(50, 0)) as AIAuditRow[];
    } catch {
      /* keep previous */
    }
  }

  onMount(() => { void load(); });

  function addProvider(): void {
    editing = null;
    showForm = true;
  }

  function editProvider(p: AIProvider): void {
    editing = p;
    showForm = true;
  }

  async function toggleEnabled(p: AIProvider, v: boolean): Promise<void> {
    busyId = p.id;
    try {
      const updated = (await updateAIProvider(p.id, { enabled: v })) as AIProvider;
      providers = providers.map((x) => (x.id === p.id ? updated : x));
    } catch (e) {
      notify.toast(errorText(e), "danger");
    } finally {
      busyId = 0;
    }
  }

  async function testProvider(p: AIProvider): Promise<void> {
    busyId = p.id;
    try {
      const res = (await testAIProvider(p.id)) as AIProviderTestResult;
      results = { ...results, [p.id]: res };
      notify.toast(res.ok ? t("ai.connectionOk") : res.message || t("ai.connectionFailed"), res.ok ? "success" : "danger");
    } catch (e) {
      notify.toast(errorText(e), "danger");
    } finally {
      busyId = 0;
    }
  }

  async function loadModels(p: AIProvider): Promise<void> {
    busyId = p.id;
    try {
      const list = (await fetchAIModels(p.id)) as AIModel[];
      models = { ...models, [p.id]: list };
      expanded = { ...expanded, [p.id]: true };
      if (list.length === 0) notify.toast(t("ai.noModels"), "info");
    } catch (e) {
      notify.toast(errorText(e), "danger");
    } finally {
      busyId = 0;
    }
  }

  async function chooseModel(p: AIProvider, m: AIModel): Promise<void> {
    busyId = p.id;
    try {
      const updated = (await setDefaultAIModel(p.id, m.modelId)) as AIProvider;
      providers = providers.map((x) => (x.id === p.id ? updated : x));
      notify.toast(t("common.saved"), "success");
    } catch (e) {
      notify.toast(errorText(e), "danger");
    } finally {
      busyId = 0;
    }
  }

  async function confirmDelete(): Promise<void> {
    if (!pendingDelete) return;
    busy = true;
    try {
      await deleteAIProvider(pendingDelete.id);
      providers = providers.filter((p) => p.id !== pendingDelete?.id);
      notify.toast(t("ai.providerDeleted"), "info");
      pendingDelete = null;
    } catch (e) {
      notify.toast(errorText(e), "danger");
    } finally {
      busy = false;
    }
  }

  async function undo(row: AIAuditRow): Promise<void> {
    busyUndo = row.id;
    try {
      await undoAIAudit(row.id);
      notify.toast(t("ai.undoDone"), "success");
      await loadAudit();
    } catch (e) {
      notify.toast(errorText(e), "danger");
    } finally {
      busyUndo = 0;
    }
  }

  function statusLabel(status: string): string {
    if (status === "applied") return t("ai.auditApplied");
    if (status === "rejected") return t("ai.auditRejected");
    if (status === "undone") return t("ai.auditUndone");
    return status;
  }

  function statusTone(status: string): string {
    if (status === "applied") return "badge-primary";
    if (status === "rejected" || status === "failed") return "badge-danger";
    return "badge-accent";
  }
</script>

<div class="page">
  <PageHeader title={t("ai.settings")} subtitle={t("ai.providers")} back={true} onback={() => app.goBack()}>
    {#snippet actions()}
      <Button size="sm" onclick={addProvider}><Plus size={15} strokeWidth={2} />{t("ai.addProvider")}</Button>
    {/snippet}
  </PageHeader>

  {#if loading}
    <div class="stack">
      <div class="card"><Skeleton lines={4} /></div>
      <div class="card"><Skeleton lines={4} /></div>
    </div>
  {:else if error}
    <div class="card empty">
      <TriangleAlert size={26} strokeWidth={1.75} />
      <p class="empty-title">{error}</p>
      <Button variant="secondary" onclick={() => void load()}>{t("common.retry")}</Button>
    </div>
  {:else}
    <div class="stack-lg">
      {#if providers.length === 0}
        <EmptyState title={t("ai.noProviders")} text={t("ai.setupText")}>
          <Server size={26} strokeWidth={1.5} />
          <Button onclick={addProvider}><Plus size={15} strokeWidth={2} />{t("ai.addProvider")}</Button>
        </EmptyState>
      {:else}
        <div class="stack">
          {#each providers as p (p.id)}
            <article class="card prov-card">
              <header class="prov-head">
                <div class="prov-info">
                  <div class="row-wrap" style="gap:6px">
                    <h2 class="prov-name">{p.name}</h2>
                    {#if p.isKeyRoutePreset}<span class="badge badge-accent">{t("ai.keyRoutePreset")}</span>{/if}
                    {#if p.hasKey}<span class="badge badge-primary">{t("ai.savedKey")}</span>{:else}<span class="badge">{t("ai.noKey")}</span>{/if}
                  </div>
                  <span class="hint url" dir="ltr">{p.baseUrl}</span>
                  <span class="hint">{t("ai.defaultModel")}: <strong dir="ltr">{p.defaultModel || t("ai.modelAuto")}</strong></span>
                </div>
                <Switch checked={p.enabled} disabled={busyId === p.id} label={t("ai.enabled")} onchange={(v) => void toggleEnabled(p, v)} />
              </header>

              {#if results[p.id]}
                <div class="test-result {results[p.id].ok ? 'ok' : 'fail'}">
                  {#if results[p.id].ok}<PlugZap size={15} strokeWidth={1.75} />{:else}<CircleAlert size={15} strokeWidth={1.75} />{/if}
                  <span class="grow">{results[p.id].ok ? t("ai.connectionOk") : results[p.id].message || t("ai.connectionFailed")}</span>
                  {#if results[p.id].ok}<span class="hint">{t("ai.modelCount", { count: toBn(results[p.id].modelCount) })}</span>{/if}
                </div>
              {/if}

              {#if expanded[p.id] && models[p.id]}
                <div class="model-list">
                  <span class="label" style="margin:0">{t("ai.selectModel")}</span>
                  {#if models[p.id].length === 0}
                    <p class="hint" style="margin:0">{t("ai.noModels")}</p>
                  {:else}
                    {#each models[p.id] as m (m.id)}
                      <button
                        type="button"
                        class="model-row {p.defaultModel === m.modelId ? 'on' : ''}"
                        disabled={busyId === p.id}
                        onclick={() => void chooseModel(p, m)}
                      >
                        <span class="model-name" dir="ltr">{m.displayName}</span>
                        <span class="hint" dir="ltr">{m.modelId}</span>
                        {#if p.defaultModel === m.modelId}<span class="badge badge-primary">{t("ai.defaultModel")}</span>{/if}
                      </button>
                    {/each}
                  {/if}
                </div>
              {/if}

              <footer class="prov-actions">
                <Button variant="secondary" size="sm" disabled={busyId === p.id} onclick={() => void testProvider(p)}>
                  <PlugZap size={14} strokeWidth={1.75} />{busyId === p.id ? t("ai.testing") : t("ai.testConnection")}
                </Button>
                <Button variant="secondary" size="sm" disabled={busyId === p.id} onclick={() => void loadModels(p)}>
                  <RefreshCw size={14} strokeWidth={1.75} />{t("ai.fetchModels")}
                </Button>
                <Button variant="ghost" size="sm" onclick={() => editProvider(p)}>
                  <Pencil size={14} strokeWidth={1.75} />{t("common.edit")}
                </Button>
                <Button variant="ghost" size="sm" onclick={() => { pendingDelete = p; }}>
                  <Trash2 size={14} strokeWidth={1.75} />{t("ai.deleteProvider")}
                </Button>
              </footer>
            </article>
          {/each}
        </div>
      {/if}

      <section>
        <div class="row-between" style="margin-bottom:8px">
          <h2 class="section-title" style="margin:0">{t("ai.auditLog")}</h2>
          <Button variant="ghost" size="sm" onclick={() => void loadAudit()}><RefreshCw size={14} strokeWidth={1.75} />{t("common.refresh")}</Button>
        </div>
        <p class="hint" style="margin:0 0 8px">{t("ai.auditBoundary")}</p>
        {#if audit.length === 0}
          <EmptyState title={t("ai.auditEmpty")}><CircleCheck size={26} strokeWidth={1.5} /></EmptyState>
        {:else}
          <div class="stack-sm">
            {#each audit as row (row.id)}
              <article class="card audit-row">
                <div class="grow audit-main">
                  <div class="row-wrap" style="gap:6px">
                    <strong class="audit-tool" dir="ltr">{row.toolName}</strong>
                    <span class="chip">{row.module}</span>
                    <span class="badge {statusTone(row.status)}">{statusLabel(row.status)}</span>
                  </div>
                  <span class="hint">{formatDateTimeBn(row.createdAt)}{row.undoneAt ? ` · ${t("ai.auditUndone")} ${formatTimeShort(row.undoneAt)}` : ""}</span>
                </div>
                {#if row.kind === "write" && row.status === "applied"}
                  <Button variant="secondary" size="sm" disabled={busyUndo === row.id} onclick={() => void undo(row)}>
                    <RotateCcw size={14} strokeWidth={1.75} />{t("ai.undo")}
                  </Button>
                {/if}
              </article>
            {/each}
          </div>
        {/if}
      </section>
    </div>
  {/if}

  <ProviderFormModal open={showForm} provider={editing} onclose={() => (showForm = false)} onsaved={() => void load()} />
  <ConfirmDialog
    open={pendingDelete !== null}
    title={t("ai.deleteProvider")}
    message={t("common.deleteConfirm")}
    confirmLabel={t("common.delete")}
    cancelLabel={t("common.cancel")}
    danger={true}
    {busy}
    onconfirm={() => void confirmDelete()}
    onclose={() => (pendingDelete = null)}
  />
</div>

<style>
  .prov-card {
    display: flex;
    flex-direction: column;
    gap: 11px;
  }
  .prov-head {
    display: flex;
    align-items: flex-start;
    justify-content: space-between;
    gap: 10px;
  }
  .prov-info {
    display: flex;
    flex-direction: column;
    gap: 4px;
    min-width: 0;
    flex: 1;
  }
  .prov-name {
    margin: 0;
    font-size: var(--type-h3);
    font-weight: 700;
  }
  .url {
    overflow-wrap: anywhere;
  }
  .test-result {
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 8px 11px;
    border-radius: var(--radius-md);
    font-size: var(--type-caption);
    font-weight: 600;
  }
  .test-result.ok {
    background: var(--primary-soft);
    color: var(--primary);
  }
  .test-result.fail {
    background: var(--danger-soft);
    color: var(--danger);
  }
  .model-list {
    display: flex;
    flex-direction: column;
    gap: 6px;
    padding: 10px;
    border-radius: var(--radius-md);
    background: var(--surface-muted);
  }
  .model-row {
    display: flex;
    align-items: center;
    gap: 8px;
    width: 100%;
    min-height: 38px;
    padding: 6px 10px;
    border-radius: var(--radius-sm);
    border: 1px solid var(--border);
    background: var(--surface);
    color: var(--text);
    text-align: start;
    flex-wrap: wrap;
  }
  .model-row.on {
    border-color: var(--primary);
  }
  .model-name {
    font-size: var(--type-sm);
    font-weight: 600;
    flex: 1;
    min-width: 100px;
  }
  .prov-actions {
    display: flex;
    flex-wrap: wrap;
    gap: 6px;
    padding-top: 9px;
    border-top: 1px solid var(--border);
  }
  .audit-row {
    display: flex;
    align-items: center;
    gap: 10px;
    padding: 10px 12px;
    flex-wrap: wrap;
  }
  .audit-main {
    display: flex;
    flex-direction: column;
    gap: 3px;
    min-width: 160px;
  }
  .audit-tool {
    font-size: var(--type-sm);
  }
</style>
