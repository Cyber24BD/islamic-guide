<script lang="ts">
  import { onMount, tick } from "svelte";
  import {
    Archive, Check, CircleAlert, Database, Download, FolderOpen, HardDrive, Minimize2, Package, TriangleAlert,
  } from "lucide-svelte";
  import {
    compactDatabase, installPack, installPackArchive, listPacks, removePack, storageStats,
  } from "../../../lib/api/content";
  import { openDataFolder } from "../../../lib/api/app";
  import { errorText } from "../../../lib/api/errors";
  import { onEvent, type ContentProgressPayload } from "../../../lib/api/events";
  import { t } from "../../../lib/i18n";
  import { bnInt, formatBytes, toBn } from "../../../lib/i18n/format";
  import { app } from "../../../lib/stores/app.svelte";
  import { notify } from "../../../lib/stores/notifications.svelte";
  import Button from "../../../lib/ui/forms/Button.svelte";
  import PageHeader from "../../../lib/ui/layout/PageHeader.svelte";
  import Skeleton from "../../../lib/ui/layout/Skeleton.svelte";
  import EmptyState from "../../../lib/ui/layout/EmptyState.svelte";
  import ConfirmDialog from "../../../lib/ui/overlay/ConfirmDialog.svelte";
  import InstalledPackTile from "../components/InstalledPackTile.svelte";
  import PackCard from "../components/PackCard.svelte";
  import type { ContentPack, StorageStats } from "../types";

  let packs = $state<ContentPack[]>([]);
  let stats = $state<StorageStats | null>(null);
  let loading = $state(true);
  let error = $state("");
  let busyId = $state("");
  let progress = $state<ContentProgressPayload | null>(null);
  let pendingRemove = $state<ContentPack | null>(null);
  let compactBefore = $state<number | null>(null);
  let archivePath = $state("");
  let archiveBusy = $state(false);

  const installed = $derived(packs.filter((p) => p.installed));
  const available = $derived(packs.filter((p) => !p.installed));
  const busyPack = $derived(packs.find((p) => p.id === busyId) ?? null);
  const anyBusy = $derived(busyId !== "" || archiveBusy || Boolean(progress && !progress.done));
  const installProgress = $derived(
    busyId !== "" && progress && progress.operation === "install" && !progress.done
      ? Math.max(0, Math.min(100, Math.round(progress.percent)))
      : busyId !== "" && progress && progress.operation === "install"
        ? 100
        : -1,
  );
  const progressLabel = $derived.by(() => {
    if (!progress) return t("content.progress");
    const pack =
      progress.operation === "install"
        ? busyPack ?? packs.find((p) => p.id === progress?.message) ?? null
        : null;
    if (pack) return `${pack.title} — ${t("content.installing")}`;
    return progress.message || t("content.progress");
  });

  async function load(silent = false): Promise<void> {
    if (!silent) loading = true;
    error = "";
    try {
      const [ps, st] = await Promise.all([listPacks(), storageStats()]);
      packs = ps as ContentPack[];
      stats = st as StorageStats;
    } catch (e) {
      error = errorText(e);
    } finally {
      loading = false;
    }
  }

  onMount(() => {
    void load();
    const off = onEvent<ContentProgressPayload>("content:progress", (p) => {
      progress = p;
    });
    return () => off();
  });

  function clearProgressSoon(): void {
    setTimeout(() => {
      if (progress?.done || progress?.error) progress = null;
    }, 900);
  }

  async function doInstall(pack: ContentPack): Promise<void> {
    if (busyId || archiveBusy || (progress && !progress.done)) return;
    busyId = pack.id;
    progress = null;
    await tick();
    try {
      await installPack(pack.id);
      notify.toast(t("content.installDone"), "success");
      await load(true);
    } catch (e) {
      progress = null;
      notify.toast(errorText(e), "danger");
    } finally {
      busyId = "";
      clearProgressSoon();
    }
  }

  async function confirmRemove(): Promise<void> {
    if (!pendingRemove) return;
    const pack = pendingRemove;
    pendingRemove = null;
    busyId = pack.id;
    try {
      await removePack(pack.id);
      notify.toast(t("content.removeDone"), "info");
      await load(true);
    } catch (e) {
      notify.toast(errorText(e), "danger");
    } finally {
      busyId = "";
    }
  }

  async function installArchive(): Promise<void> {
    const path = archivePath.trim();
    if (!path) {
      notify.toast(t("common.required"), "warning");
      return;
    }
    archiveBusy = true;
    try {
      await installPackArchive(path);
      archivePath = "";
      notify.toast(t("content.archiveDone"), "success");
      await load(true);
    } catch (e) {
      notify.toast(errorText(e), "danger");
    } finally {
      archiveBusy = false;
      clearProgressSoon();
    }
  }

  async function compact(): Promise<void> {
    busyId = "compact";
    try {
      const [before, after] = await compactDatabase();
      compactBefore = before;
      notify.toast(t("content.compacted"), "success");
      await load(true);
      void after;
    } catch (e) {
      notify.toast(errorText(e), "danger");
    } finally {
      busyId = "";
      clearProgressSoon();
    }
  }

  function share(part: number, total: number): string {
    if (!total) return "0%";
    return `${Math.max(2, Math.round((part / total) * 100))}%`;
  }

  const breakdown = $derived(
    stats
      ? [
          { key: "content.database", bytes: stats.databaseBytes, icon: "db" },
          { key: "content.packs", bytes: stats.packsBytes, icon: "pack" },
          { key: "content.attachments", bytes: stats.attachmentsBytes, icon: "attach" },
          { key: "content.backups", bytes: stats.backupsBytes, icon: "backup" },
        ]
      : [],
  );
</script>

<div class="page">
  <PageHeader title={t("nav.titleContent")} subtitle={t("content.storage")} back={true} onback={() => app.goBack()} />

  {#if loading && !stats}
    <div class="stack">
      <div class="card"><Skeleton lines={5} /></div>
      <div class="card"><Skeleton lines={6} /></div>
    </div>
  {:else if error && !stats}
    <div class="card empty">
      <TriangleAlert size={26} strokeWidth={1.75} />
      <p class="empty-title">{error}</p>
      <Button variant="secondary" onclick={() => void load()}>{t("common.retry")}</Button>
    </div>
  {:else if stats}
    <div class="stack-lg">
      {#if progress}
        <div class="card progress-card" role="status" aria-live="polite">
          <div class="row-between">
            <span class="row-title">{progressLabel}</span>
            <span class="hint tabular">{toBn(Math.round(progress.percent))}%</span>
          </div>
          <div class="progress"><span style="width:{Math.max(2, Math.round(progress.percent))}%"></span></div>
        </div>
      {/if}

      <div class="storage-grid">
        <section class="card stack">
          <div class="row-between">
            <div class="row" style="gap:8px">
              <span class="icon-box"><HardDrive size={18} strokeWidth={1.75} /></span>
              <div>
                <h2 class="section-title" style="margin:0">{t("content.storageBreakdown")}</h2>
                <p class="hint" style="margin:1px 0 0">{t("content.ofDataDir")}</p>
              </div>
            </div>
            <strong class="total-size tabular">{formatBytes(stats.dataDirBytes)}</strong>
          </div>

          <div class="stack-sm">
            {#each breakdown as b (b.key)}
              <div class="bd-row">
                <div class="row-between">
                  <span class="bd-label">
                    {#if b.icon === "db"}<Database size={14} strokeWidth={1.75} />
                    {:else if b.icon === "pack"}<Package size={14} strokeWidth={1.75} />
                    {:else if b.icon === "backup"}<Archive size={14} strokeWidth={1.75} />
                    {:else}<FolderOpen size={14} strokeWidth={1.75} />{/if}
                    {t(b.key)}
                  </span>
                  <span class="hint tabular">{formatBytes(b.bytes)}</span>
                </div>
                <div class="progress {b.icon === 'pack' ? 'accent' : ''}">
                  <span style="width:{share(b.bytes, stats.dataDirBytes)}"></span>
                </div>
              </div>
            {/each}
          </div>

          <div class="row-wrap" style="gap:8px;padding-top:4px">
            <Button variant="secondary" size="sm" onclick={() => void openDataFolder().catch((e) => notify.toast(errorText(e), "danger"))}>
              <FolderOpen size={15} strokeWidth={1.75} />{t("settings.openDataFolder")}
            </Button>
            <Button variant="secondary" size="sm" disabled={anyBusy} onclick={() => void compact()}>
              <Minimize2 size={15} strokeWidth={1.75} />{busyId === "compact" ? t("content.compacting") : t("content.compact")}
            </Button>
          </div>
          {#if compactBefore !== null && stats}
            <p class="hint" style="margin:0">
              <Check size={13} strokeWidth={2} style="vertical-align:-2px" />
              {t("content.sizeBeforeAfter", { before: formatBytes(compactBefore), after: formatBytes(stats.databaseBytes) })}
            </p>
          {:else}
            <p class="hint" style="margin:0">{t("content.compactHint")}</p>
          {/if}
        </section>

        <section class="card stack">
          <div class="row" style="gap:8px">
            <span class="icon-box"><Download size={18} strokeWidth={1.75} /></span>
            <h2 class="section-title" style="margin:0">{t("content.installArchive")}</h2>
          </div>
          <p class="hint" style="margin:0">{t("content.archiveHint")}</p>
          <div class="field">
            <label class="label" for="archive-path">{t("content.archivePath")}</label>
            <input id="archive-path" class="input mono" type="text" dir="ltr" bind:value={archivePath} placeholder="C:\Downloads\pack.zip" />
          </div>
          <div>
            <Button variant="primary" size="sm" disabled={anyBusy} onclick={() => void installArchive()}>
              <Download size={15} strokeWidth={1.75} />{archiveBusy ? t("content.installing") : t("content.install")}
            </Button>
          </div>
          <div class="row-wrap" style="gap:8px;padding-top:6px;border-top:1px solid var(--border)">
            <span class="chip">{t("content.installedCount", { count: toBn(installed.length) })}</span>
            <span class="chip">{t("content.availableCount", { count: toBn(available.length) })}</span>
            <span class="hint">{t("content.openFolderHint")}</span>
          </div>
        </section>
      </div>

      <section>
        <div class="section-head">
          <h2 class="section-title">{t("content.installed")}</h2>
          <span class="chip">{t("content.installedCount", { count: toBn(installed.length) })}</span>
        </div>
        {#if installed.length === 0}
          <div class="card"><EmptyState title={t("content.installedEmpty")} /></div>
        {:else}
          <div class="pack-grid">
            {#each installed as pack (pack.id)}
              <InstalledPackTile
                {pack}
                busy={busyId === pack.id}
                disabled={anyBusy}
                onremove={(p) => (pendingRemove = p)}
              />
            {/each}
          </div>
        {/if}
      </section>

      <section>
        <div class="section-head">
          <h2 class="section-title">{t("content.available")}</h2>
          <span class="chip">{t("content.availableCount", { count: toBn(available.length) })}</span>
        </div>
        {#if available.length === 0}
          <div class="card">
            <div class="all-installed">
              <Check size={18} strokeWidth={2} />
              <span>{t("content.noAvailable")}</span>
            </div>
          </div>
        {:else}
          <div class="stack">
            {#each available as pack (pack.id)}
              <PackCard
                {pack}
                busy={busyId === pack.id}
                disabled={anyBusy}
                progress={busyId === pack.id ? installProgress : -1}
                oninstall={(p) => void doInstall(p)}
                onremove={(p) => (pendingRemove = p)}
              />
            {/each}
          </div>
        {/if}
      </section>
    </div>
  {/if}

  <ConfirmDialog
    open={pendingRemove !== null}
    title={t("content.removeTitle")}
    message={t("content.removeConfirm", { name: pendingRemove?.title ?? "" })}
    confirmLabel={t("content.remove")}
    cancelLabel={t("common.cancel")}
    danger={true}
    onconfirm={() => void confirmRemove()}
    onclose={() => (pendingRemove = null)}
  />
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
  .storage-grid {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(300px, 1fr));
    gap: 16px;
    align-items: start;
  }
  .total-size {
    font-size: var(--type-h2);
    color: var(--primary);
    white-space: nowrap;
  }
  .bd-row {
    display: flex;
    flex-direction: column;
    gap: 5px;
  }
  .bd-label {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    font-size: var(--type-sm);
    font-weight: 500;
  }
  .mono {
    font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
    font-size: 12.5px;
  }
  .section-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    flex-wrap: wrap;
    gap: 6px 10px;
    margin-bottom: 10px;
  }
  .section-head .section-title {
    margin: 0;
  }
  .pack-grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(320px, 1fr));
    gap: 14px;
    align-items: stretch;
  }
  .all-installed {
    display: flex;
    align-items: center;
    justify-content: center;
    gap: 8px;
    padding: 18px;
    color: var(--primary);
    font-weight: 600;
    font-size: var(--type-sm);
  }
</style>
