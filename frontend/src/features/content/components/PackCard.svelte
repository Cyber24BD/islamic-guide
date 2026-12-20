<script lang="ts">
  import { Check, Download, Package, Trash2 } from "lucide-svelte";
  import { t } from "../../../lib/i18n";
  import { bnInt, formatBytes, toBn } from "../../../lib/i18n/format";
  import Button from "../../../lib/ui/forms/Button.svelte";
  import type { ContentPack } from "../types";

  interface Props {
    pack: ContentPack;
    busy: boolean;
    oninstall: (pack: ContentPack) => void;
    onremove: (pack: ContentPack) => void;
  }

  let { pack, busy, oninstall, onremove }: Props = $props();

  const kindKey: Record<string, string> = {
    quran: "content.kindQuran",
    hadith: "content.kindHadith",
    duas: "content.kindDuas",
  };
</script>

<article class="card pack-card {pack.installed ? 'on' : ''}">
  <div class="pack-head">
    <span class="icon-box {pack.installed ? 'done' : ''}">
      {#if pack.installed}<Check size={18} strokeWidth={2} />{:else}<Package size={18} strokeWidth={1.75} />{/if}
    </span>
    <div class="grow pack-main">
      <div class="row-wrap" style="gap:6px">
        <h3 class="pack-title">{pack.title}</h3>
        <span class="chip">{t(kindKey[pack.kind] ?? "content.packs")}</span>
        {#if pack.bundled}<span class="badge badge-primary">{t("content.bundled")}</span>{/if}
      </div>
      <p class="hint pack-desc">{pack.description}</p>
      <div class="pack-meta">
        <span>{t("content.version")} <strong class="tabular">{toBn(pack.version)}</strong></span>
        <span>{t("content.size")} <strong class="tabular">{formatBytes(pack.sizeBytes)}</strong></span>
        <span>{t("content.rows", { count: bnInt(pack.rowCount) })}</span>
        <span>{t("content.source")} <strong dir="ltr">{pack.source}</strong></span>
        <span>{t("content.license")} <strong>{pack.license}</strong></span>
      </div>
    </div>
  </div>
  <footer class="pack-foot">
    {#if pack.installed}
      {#if pack.bundled}
        <span class="badge badge-primary"><Check size={12} strokeWidth={2} />{t("content.builtIn")}</span>
      {:else}
        <Button variant="danger-soft" size="sm" disabled={busy} onclick={() => onremove(pack)}>
          <Trash2 size={14} strokeWidth={1.75} />{t("content.remove")}
        </Button>
      {/if}
    {:else}
      <Button variant="primary" size="sm" disabled={busy} onclick={() => oninstall(pack)}>
        <Download size={14} strokeWidth={1.75} />{busy ? t("content.installing") : t("content.install")}
      </Button>
    {/if}
  </footer>
</article>

<style>
  .pack-card {
    display: flex;
    flex-direction: column;
    gap: 10px;
    border-inline-start: 3px solid transparent;
  }
  .pack-card.on {
    border-inline-start-color: var(--primary);
  }
  .pack-head {
    display: flex;
    align-items: flex-start;
    gap: 11px;
  }
  .icon-box.done {
    background: var(--primary-soft);
    color: var(--primary);
  }
  .pack-main {
    display: flex;
    flex-direction: column;
    gap: 5px;
    min-width: 0;
  }
  .pack-title {
    margin: 0;
    font-size: var(--type-h3);
    font-weight: 700;
    line-height: 1.5;
  }
  .pack-desc {
    margin: 0;
    line-height: 1.7;
  }
  .pack-meta {
    display: flex;
    flex-wrap: wrap;
    gap: 4px 14px;
    font-size: var(--type-caption);
    color: var(--text-muted);
  }
  .pack-meta strong {
    color: var(--text);
    font-weight: 600;
  }
  .pack-foot {
    display: flex;
    align-items: center;
    justify-content: flex-end;
    gap: 8px;
    padding-top: 9px;
    border-top: 1px solid var(--border);
  }
</style>
