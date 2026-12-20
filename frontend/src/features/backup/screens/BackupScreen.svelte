<script lang="ts">
  import { onMount } from "svelte";
  import {
    Archive, CircleAlert, CircleCheck, Clock, FolderOpen, RefreshCw, RotateCcw, Save, ShieldCheck, TriangleAlert,
  } from "lucide-svelte";
  import {
    backupStatus, createBackupNow, deleteBackup, listBackups, restoreBackup, setBackupAuto, setBackupRetention,
    setBackupTargetFolder, validateBackup,
  } from "../../../lib/api/backup";
  import { errorText } from "../../../lib/api/errors";
  import { onEvent, type BackupProgressPayload } from "../../../lib/api/events";
  import { t } from "../../../lib/i18n";
  import { formatBytes, formatDateTimeBn, relativeBn, toBn } from "../../../lib/i18n/format";
  import { app } from "../../../lib/stores/app.svelte";
  import { notify } from "../../../lib/stores/notifications.svelte";
  import Button from "../../../lib/ui/forms/Button.svelte";
  import Stepper from "../../../lib/ui/forms/Stepper.svelte";
  import Switch from "../../../lib/ui/forms/Switch.svelte";
  import PageHeader from "../../../lib/ui/layout/PageHeader.svelte";
  import Skeleton from "../../../lib/ui/layout/Skeleton.svelte";
  import EmptyState from "../../../lib/ui/layout/EmptyState.svelte";
  import ConfirmDialog from "../../../lib/ui/overlay/ConfirmDialog.svelte";
  import Modal from "../../../lib/ui/overlay/Modal.svelte";
  import BackupRow from "../components/BackupRow.svelte";
  import type {
    BackupConfig, BackupItem, BackupRestoreResult, BackupStatus, BackupValidation,
  } from "../types";

  const STAGE_KEYS: Record<string, string> = {
    prepare: "backup.stagePrepare", database: "backup.stageDatabase", attachments: "backup.stageAttachments",
    manifest: "backup.stageManifest", compress: "backup.stageCompress", verify: "backup.stageVerify",
    validate: "backup.stageValidate", safety: "backup.stageSafety", restore: "backup.stageRestore",
    finalize: "backup.stageFinalize", extract: "backup.stageExtract", quiesce: "backup.stageQuiesce",
    swap: "backup.stageSwap", settings: "backup.stageSettings", packs: "backup.stagePacks",
    snapshot: "backup.stageSnapshot", zip: "backup.stageZip", done: "backup.stageDone",
  };

  let status = $state<BackupStatus | null>(null);
  let backups = $state<BackupItem[]>([]);
  let loading = $state(true);
  let error = $state("");
  let busy = $state("");
  let busyId = $state("");
  let validatingId = $state("");
  let validations = $state<Record<string, BackupValidation>>({});
  let progress = $state<BackupProgressPayload | null>(null);
  let progressMode = $state<"backup" | "restore">("backup");

  let folder = $state("");
  let retention = $state(7);
  let autoEnabled = $state(false);
  let autoTime = $state("02:00");

  let pendingDelete = $state<BackupItem | null>(null);
  let pendingRestore = $state<BackupItem | null>(null);
  let skipSafety = $state(false);
  let restoreResult = $state<BackupRestoreResult | null>(null);

  function applyConfig(cfg: BackupConfig): void {
    folder = cfg.targetFolder;
    retention = cfg.retention;
    autoEnabled = cfg.autoEnabled;
    autoTime = cfg.autoTime;
  }

  async function load(silent = false): Promise<void> {
    if (!silent) loading = true;
    error = "";
    try {
      const [st, list] = await Promise.all([backupStatus(), listBackups()]);
      status = st as BackupStatus;
      backups = list as BackupItem[];
      applyConfig(status.config);
    } catch (e) {
      error = errorText(e);
    } finally {
      loading = false;
    }
  }

  async function refreshStatus(): Promise<void> {
    try {
      const [st, list] = await Promise.all([backupStatus(), listBackups()]);
      status = st as BackupStatus;
      backups = list as BackupItem[];
    } catch {
      /* keep previous snapshot */
    }
  }

  onMount(() => {
    void load();
    const off = onEvent<BackupProgressPayload>("backup:progress", (p) => {
      progress = p;
    });
    return () => off();
  });

  function clearProgressSoon(): void {
    setTimeout(() => {
      progress = null;
    }, 900);
  }

  const working = $derived(busy !== "" || Boolean(status?.running));

  async function backupNow(): Promise<void> {
    if (working) return;
    busy = "backup";
    progressMode = "backup";
    progress = null;
    try {
      await createBackupNow();
      notify.toast(t("backup.backupDone"), "success");
      await refreshStatus();
    } catch (e) {
      notify.toast(errorText(e), "danger");
    } finally {
      busy = "";
      clearProgressSoon();
    }
  }

  async function saveFolder(): Promise<void> {
    const dir = folder.trim();
    if (!dir) {
      notify.toast(t("backup.invalidFolder"), "warning");
      return;
    }
    busy = "folder";
    try {
      const cfg = (await setBackupTargetFolder(dir)) as BackupConfig;
      applyConfig(cfg);
      await refreshStatus();
      notify.toast(t("backup.folderChanged"), "success");
    } catch (e) {
      notify.toast(errorText(e), "danger");
    } finally {
      busy = "";
    }
  }

  async function saveRetention(): Promise<void> {
    busy = "retention";
    try {
      const cfg = (await setBackupRetention(retention)) as BackupConfig;
      applyConfig(cfg);
      await refreshStatus();
      notify.toast(t("backup.retentionSaved"), "success");
    } catch (e) {
      notify.toast(errorText(e), "danger");
    } finally {
      busy = "";
    }
  }

  async function saveAuto(): Promise<void> {
    busy = "auto";
    try {
      const cfg = (await setBackupAuto(autoEnabled, autoTime || "02:00")) as BackupConfig;
      applyConfig(cfg);
      await refreshStatus();
      notify.toast(t("backup.autoSaved"), "success");
    } catch (e) {
      notify.toast(errorText(e), "danger");
    } finally {
      busy = "";
    }
  }

  async function validate(item: BackupItem): Promise<void> {
    validatingId = item.path;
    try {
      const res = (await validateBackup(item.path)) as BackupValidation;
      validations = { ...validations, [item.path]: res };
    } catch (e) {
      notify.toast(errorText(e), "danger");
    } finally {
      validatingId = "";
    }
  }

  function askRestore(item: BackupItem): void {
    skipSafety = false;
    pendingRestore = item;
  }

  async function doRestore(): Promise<void> {
    const item = pendingRestore;
    if (!item) return;
    pendingRestore = null;
    busy = "restore";
    progressMode = "restore";
    progress = null;
    try {
      const res = (await restoreBackup(item.path, { skipSafetyBackup: skipSafety })) as BackupRestoreResult;
      restoreResult = res;
      notify.toast(t("backup.restoreDone"), "success");
      await app.refresh();
      await load(true);
    } catch (e) {
      notify.toast(errorText(e), "danger");
    } finally {
      busy = "";
      clearProgressSoon();
    }
  }

  async function confirmDelete(): Promise<void> {
    const item = pendingDelete;
    pendingDelete = null;
    if (!item) return;
    busyId = item.path;
    try {
      await deleteBackup(item.path);
      backups = backups.filter((b) => b.path !== item.path);
      notify.toast(t("common.saved"), "info");
      await refreshStatus();
    } catch (e) {
      notify.toast(errorText(e), "danger");
    } finally {
      busyId = "";
    }
  }

  function stageName(stage: string): string {
    const key = STAGE_KEYS[stage];
    return key ? t(key) : stage;
  }
</script>

<div class="page">
  <PageHeader title={t("nav.titleBackup")} subtitle={t("nav.backup")} back={true} onback={() => app.goBack()}>
    {#snippet actions()}
      <Button size="sm" disabled={working} onclick={() => void backupNow()}>
        <Archive size={15} strokeWidth={1.75} />{working && busy === "backup" ? t("backup.running") : t("backup.backupNow")}
      </Button>
    {/snippet}
  </PageHeader>

  {#if loading && !status}
    <div class="stack">
      <div class="card"><Skeleton lines={5} /></div>
      <div class="card"><Skeleton lines={5} /></div>
    </div>
  {:else if error && !status}
    <div class="card empty">
      <TriangleAlert size={26} strokeWidth={1.75} />
      <p class="empty-title">{error}</p>
      <Button variant="secondary" onclick={() => void load()}>{t("common.retry")}</Button>
    </div>
  {:else if status}
    <div class="stack-lg">
      {#if progress}
        <div class="card progress-card" role="status" aria-live="polite">
          <div class="row-between">
            <span class="row-title">
              {progressMode === "restore" ? t("backup.restoreProgressTitle") : t("backup.backupProgressTitle")}
              <span class="hint"> · {stageName(progress.stage)}</span>
            </span>
            <span class="hint tabular">{toBn(progress.percent)}%</span>
          </div>
          <div class="progress {progressMode === 'restore' ? 'accent' : ''}"><span style="width:{progress.percent}%"></span></div>
          {#if progress.message}<p class="hint" style="margin:0">{progress.message}</p>{/if}
        </div>
      {/if}

      <div class="ov-grid">
        <div class="card stat-card">
          <span class="icon-box"><Clock size={18} strokeWidth={1.75} /></span>
          <span class="hint">{t("backup.lastBackup")}</span>
          <strong class="stat-value">{status.lastBackupAt ? relativeBn(status.lastBackupAt) : t("backup.never")}</strong>
          {#if status.lastBackupAt}<span class="hint">{formatDateTimeBn(status.lastBackupAt)}</span>{/if}
        </div>
        <div class="card stat-card">
          <span class="icon-box"><RefreshCw size={18} strokeWidth={1.75} /></span>
          <span class="hint">{t("backup.nextAuto")}</span>
          <strong class="stat-value">
            {status.config.autoEnabled ? t("backup.dailyAt", { time: status.config.autoTime }) : t("backup.autoOff")}
          </strong>
          {#if status.config.autoEnabled && status.nextAutoAt}
            <span class="hint">{formatDateTimeBn(status.nextAutoAt)}</span>
          {/if}
        </div>
        <div class="card stat-card">
          <span class="icon-box"><Archive size={18} strokeWidth={1.75} /></span>
          <span class="hint">{t("backup.backups")}</span>
          <strong class="stat-value tabular">{t("backup.backupCount", { count: toBn(status.backups) })}</strong>
          <span class="hint">{t("backup.totalSize")}: <strong class="tabular">{formatBytes(status.totalBytes)}</strong></span>
        </div>
      </div>

      <section class="card stack">
        <h2 class="section-title" style="margin:0">{t("backup.configTitle")}</h2>
        <div class="field">
          <label class="label" for="bk-folder">{t("backup.folderLabel")}</label>
          <div class="input-row">
            <input id="bk-folder" class="input" type="text" dir="ltr" bind:value={folder} placeholder={t("backup.chooseHint")} />
            <Button variant="secondary" size="sm" disabled={busy !== ""} onclick={() => void saveFolder()}>
              <FolderOpen size={14} strokeWidth={1.75} />{t("backup.saveFolder")}
            </Button>
          </div>
          <p class="hint">{t("backup.folderHint")}</p>
        </div>
        <div class="cfg-row">
          <div>
            <div class="row-title">{t("backup.retention")}</div>
            <p class="hint" style="margin:2px 0 0">{t("backup.retentionHint")}</p>
          </div>
          <div class="row" style="gap:6px">
            <Stepper value={retention} min={1} max={50} step={1} suffix={t("backup.countSuffix")} onchange={(v) => (retention = v)} />
            <Button variant="secondary" size="sm" disabled={busy !== ""} onclick={() => void saveRetention()}>{t("common.save")}</Button>
          </div>
        </div>
        <div class="cfg-row">
          <div>
            <div class="row-title">{t("backup.autoBackup")}</div>
            <p class="hint" style="margin:2px 0 0">{t("backup.autoTime")}</p>
          </div>
          <div class="row-wrap" style="gap:8px">
            <Switch checked={autoEnabled} label={t("backup.autoEnable")} onchange={(v) => (autoEnabled = v)} />
            <input class="input time-input" type="time" aria-label={t("backup.autoTime")} bind:value={autoTime} />
            <Button variant="secondary" size="sm" disabled={busy !== ""} onclick={() => void saveAuto()}>
              <Save size={14} strokeWidth={1.75} />{t("common.save")}
            </Button>
          </div>
        </div>
      </section>

      <section>
        <h2 class="section-title">{t("backup.historyTitle")}</h2>
        {#if backups.length === 0}
          <div class="card">
            <EmptyState title={t("backup.empty")} text={t("backup.emptyHint")}>
              <Button disabled={working} onclick={() => void backupNow()}><Archive size={15} strokeWidth={1.75} />{t("backup.backupNow")}</Button>
            </EmptyState>
          </div>
        {:else}
          <div class="stack">
            {#each backups as item (item.runId)}
              <BackupRow
                {item}
                busy={working || busyId === item.path}
                validating={validatingId === item.path}
                validation={validations[item.path] ?? null}
                onvalidate={(it) => void validate(it)}
                onrestore={askRestore}
                ondelete={(it) => (pendingDelete = it)}
              />
            {/each}
          </div>
        {/if}
      </section>
    </div>
  {/if}

  <ConfirmDialog
    open={pendingDelete !== null}
    title={t("backup.deleteBackup")}
    message={t("backup.confirmDelete")}
    confirmLabel={t("common.delete")}
    cancelLabel={t("common.cancel")}
    danger={true}
    onconfirm={() => void confirmDelete()}
    onclose={() => (pendingDelete = null)}
  />

  <Modal open={pendingRestore !== null} title={t("backup.confirmRestore")} size="sm" onclose={() => (pendingRestore = null)}>
    <div class="stack">
      <p class="confirm-text">{t("backup.confirmRestoreText")}</p>
      <p class="hint" style="margin:0"><ShieldCheck size={14} strokeWidth={1.75} style="vertical-align:-2px" /> {t("backup.safetyNote")}</p>
      {#if pendingRestore}<code class="file-chip" dir="ltr">{pendingRestore.fileName}</code>{/if}
      <div class="row-between">
        <span class="label" style="margin:0">{t("backup.skipSafety")}</span>
        <Switch checked={skipSafety} label={t("backup.skipSafety")} onchange={(v) => (skipSafety = v)} />
      </div>
    </div>
    {#snippet footer()}
      <Button variant="secondary" onclick={() => (pendingRestore = null)}>{t("common.cancel")}</Button>
      <Button variant="danger" onclick={() => void doRestore()}>
        <RotateCcw size={15} strokeWidth={1.75} />{t("backup.restoreConfirmBtn")}
      </Button>
    {/snippet}
  </Modal>

  <Modal open={restoreResult !== null} title={t("backup.restoreResult")} onclose={() => (restoreResult = null)}>
    {#if restoreResult}
      <div class="stack">
        <div class="row" style="gap:8px;color:var(--primary)">
          <CircleCheck size={20} strokeWidth={1.75} />
          <strong>{t("backup.restoreDone")}</strong>
        </div>
        <div class="res-grid">
          <span class="hint">{t("backup.file")}</span>
          <strong dir="ltr" class="res-val">{restoreResult.restoredFrom.split(/[\\/]/).pop()}</strong>
          <span class="hint">{t("backup.date")}</span>
          <strong>{formatDateTimeBn(restoreResult.restoredAt)}</strong>
          <span class="hint">{t("backup.settingsSaved")}</span>
          <strong>{t("backup.appliedSettings", { count: toBn(restoreResult.appliedSettings) })}</strong>
          {#if restoreResult.safetyBackup}
            <span class="hint">{t("backup.safeBackup")}</span>
            <strong dir="ltr" class="res-val">{restoreResult.safetyBackup.fileName}</strong>
          {/if}
          <span class="hint">{t("backup.packsMissing")}</span>
          <strong>{restoreResult.packs.missing.length > 0 ? restoreResult.packs.missing.join(", ") : t("backup.noPacksInfo")}</strong>
          <span class="hint">{t("backup.packsAdded")}</span>
          <strong>{restoreResult.packs.added.length > 0 ? restoreResult.packs.added.join(", ") : t("backup.noPacksInfo")}</strong>
        </div>
        {#if restoreResult.packs.missing.length > 0}
          <p class="hint" style="margin:0;color:var(--warning)">
            <CircleAlert size={13} strokeWidth={1.75} style="vertical-align:-2px" /> {t("backup.restoreConfigLater")}
          </p>
        {/if}
      </div>
    {/if}
    {#snippet footer()}
      <Button variant="primary" onclick={() => (restoreResult = null)}>{t("backup.closeResult")}</Button>
    {/snippet}
  </Modal>
</div>

<style>
  .progress-card {
    display: flex;
    flex-direction: column;
    gap: 8px;
    border-color: var(--primary);
  }
  .row-title {
    font-size: var(--type-sm);
    font-weight: 600;
  }
  .ov-grid {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(210px, 1fr));
    gap: 12px;
  }
  .stat-card {
    display: flex;
    flex-direction: column;
    gap: 4px;
  }
  .stat-value {
    font-size: var(--type-h3);
    font-weight: 700;
    color: var(--text);
    line-height: 1.5;
  }
  .input-row {
    display: flex;
    align-items: center;
    gap: 6px;
    flex-wrap: wrap;
  }
  .input-row .input {
    flex: 1;
    min-width: 180px;
  }
  .cfg-row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 10px;
    flex-wrap: wrap;
    padding: 10px 12px;
    border-radius: var(--radius-md);
    background: var(--surface-muted);
  }
  .time-input {
    width: 116px;
    min-height: 38px;
  }
  .confirm-text {
    margin: 0;
    color: var(--text-muted);
    line-height: 1.8;
  }
  .file-chip {
    display: block;
    padding: 7px 10px;
    border-radius: var(--radius-sm);
    background: var(--surface-muted);
    font-size: 12px;
    overflow-wrap: anywhere;
  }
  .res-grid {
    display: grid;
    grid-template-columns: auto 1fr;
    gap: 7px 12px;
    align-items: baseline;
    font-size: var(--type-sm);
  }
  .res-val {
    overflow-wrap: anywhere;
    font-weight: 600;
  }
</style>
