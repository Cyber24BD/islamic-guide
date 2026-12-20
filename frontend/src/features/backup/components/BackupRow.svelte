<script lang="ts">
  import { Archive, CircleAlert, CircleCheck, FileCheck2, RotateCcw, Trash2 } from "lucide-svelte";
  import { t } from "../../../lib/i18n";
  import { formatBytes, formatDateTimeBn, toBn } from "../../../lib/i18n/format";
  import Button from "../../../lib/ui/forms/Button.svelte";
  import type { BackupItem, BackupValidation } from "../types";

  interface Props {
    item: BackupItem;
    busy: boolean;
    validating: boolean;
    validation?: BackupValidation | null;
    onvalidate: (item: BackupItem) => void;
    onrestore: (item: BackupItem) => void;
    ondelete: (item: BackupItem) => void;
  }

  let { item, busy, validating, validation = null, onvalidate, onrestore, ondelete }: Props = $props();

  const triggerKey: Record<string, string> = {
    manual: "backup.triggerManual",
    auto: "backup.triggerSchedule",
    schedule: "backup.triggerSchedule",
    safety: "backup.triggerSafety",
  };

  const canRestore = $derived(!validation || validation.ok);
</script>

<article class="card bk-row">
  <div class="bk-main">
    <div class="bk-head">
      <span class="icon-box"><Archive size={17} strokeWidth={1.75} /></span>
      <div class="grow bk-info">
        <span class="bk-name" dir="ltr">{item.fileName}</span>
        <div class="bk-meta">
          <span class="badge {item.trigger === 'manual' ? 'badge-primary' : 'badge-accent'}">{t(triggerKey[item.trigger] ?? "backup.triggerManual")}</span>
          <span class="hint tabular">{formatBytes(item.sizeBytes)}</span>
          <span class="hint">{formatDateTimeBn(item.createdAt)}</span>
        </div>
      </div>
    </div>

    {#if validation}
      <div class="val-box {validation.ok ? 'ok' : 'bad'}">
        <div class="val-head">
          {#if validation.ok}<CircleCheck size={15} strokeWidth={1.75} />{:else}<CircleAlert size={15} strokeWidth={1.75} />{/if}
          <strong>{validation.ok ? t("backup.valid") : t("backup.invalid")}</strong>
        </div>
        {#if validation.ok && validation.manifest}
          <div class="val-grid">
            <span>{t("backup.size")}: <strong class="tabular">{formatBytes(validation.sizeBytes)}</strong></span>
            <span>{t("backup.entries")}: <strong class="tabular">{toBn(validation.entries)}</strong></span>
            <span>{t("content.attachments")}: <strong class="tabular">{toBn(validation.attachments)}</strong></span>
            <span>{t("backup.appVersion")}: <strong class="tabular">{toBn(validation.manifest.appVersion)}</strong></span>
            <span>{t("backup.schemaVersion")}: <strong class="tabular">{toBn(validation.manifest.schemaVersion)}</strong></span>
            <span>{t("backup.createdAtLabel")}: <strong>{formatDateTimeBn(validation.manifest.createdAt)}</strong></span>
            <span>{t("content.packs")}: <strong class="tabular">{toBn(validation.manifest.packs.length)}</strong></span>
          </div>
        {/if}
        {#if validation.problems.length > 0}
          <ul class="problems">
            {#each validation.problems as p, i (i)}
              <li>{p}</li>
            {/each}
          </ul>
        {/if}
      </div>
    {/if}
  </div>

  <footer class="bk-actions">
    <Button variant="secondary" size="sm" disabled={busy || validating} onclick={() => onvalidate(item)}>
      <FileCheck2 size={14} strokeWidth={1.75} />{validating ? t("backup.validating") : t("backup.validate")}
    </Button>
    <Button variant="secondary" size="sm" disabled={busy || !canRestore} onclick={() => onrestore(item)}>
      <RotateCcw size={14} strokeWidth={1.75} />{t("backup.restore")}
    </Button>
    <Button variant="ghost" size="sm" disabled={busy} onclick={() => ondelete(item)}>
      <Trash2 size={14} strokeWidth={1.75} />{t("common.delete")}
    </Button>
  </footer>
</article>

<style>
  .bk-row {
    display: flex;
    flex-direction: column;
    gap: 10px;
  }
  .bk-main {
    display: flex;
    flex-direction: column;
    gap: 9px;
  }
  .bk-head {
    display: flex;
    align-items: flex-start;
    gap: 10px;
  }
  .bk-info {
    display: flex;
    flex-direction: column;
    gap: 5px;
    min-width: 0;
  }
  .bk-name {
    font-size: var(--type-sm);
    font-weight: 600;
    overflow-wrap: anywhere;
    line-height: 1.6;
  }
  .bk-meta {
    display: flex;
    align-items: center;
    flex-wrap: wrap;
    gap: 4px 10px;
  }
  .val-box {
    display: flex;
    flex-direction: column;
    gap: 7px;
    padding: 10px 12px;
    border-radius: var(--radius-md);
    font-size: var(--type-caption);
  }
  .val-box.ok {
    background: var(--primary-soft);
    color: var(--primary);
  }
  .val-box.bad {
    background: var(--danger-soft);
    color: var(--danger);
  }
  .val-head {
    display: flex;
    align-items: center;
    gap: 6px;
    font-size: var(--type-sm);
  }
  .val-grid {
    display: flex;
    flex-wrap: wrap;
    gap: 4px 14px;
    color: var(--text-muted);
  }
  .val-grid strong {
    color: var(--text);
    font-weight: 600;
  }
  .problems {
    margin: 0;
    padding-inline-start: 18px;
    line-height: 1.8;
  }
  .bk-actions {
    display: flex;
    flex-wrap: wrap;
    gap: 6px;
    padding-top: 9px;
    border-top: 1px solid var(--border);
  }
</style>
