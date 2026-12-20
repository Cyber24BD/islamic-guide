<script lang="ts">
  import { BookOpen, CalendarDays, Check, HeartHandshake, Library, LoaderCircle, Package, Trash2 } from "lucide-svelte";
  import { t } from "../../../lib/i18n";
  import { bnInt, formatBytes, formatDateBn, toBn } from "../../../lib/i18n/format";
  import Button from "../../../lib/ui/forms/Button.svelte";
  import type { ContentPack } from "../types";

  interface Props {
    pack: ContentPack;
    busy?: boolean;
    disabled?: boolean;
    onremove: (pack: ContentPack) => void;
  }

  let { pack, busy = false, disabled = false, onremove }: Props = $props();

  const KIND_META: Record<string, { key: string; icon: typeof BookOpen }> = {
    quran: { key: "content.kindQuran", icon: BookOpen },
    quran_text: { key: "content.kindQuran", icon: BookOpen },
    quran_translation: { key: "content.kindQuran", icon: BookOpen },
    quran_tafsir: { key: "content.kindQuran", icon: BookOpen },
    quran_surah_info: { key: "content.kindQuranInfo", icon: BookOpen },
    hadith: { key: "content.kindHadith", icon: Library },
    hadith_collection: { key: "content.kindHadith", icon: Library },
    duas: { key: "content.kindDuas", icon: HeartHandshake },
  };

  const meta = $derived(KIND_META[pack.kind] ?? { key: "content.packs", icon: Package });
  const Icon = $derived(meta.icon);
</script>

<article class="card tile">
  <header class="tile-head">
    <span class="tile-icon {pack.kind}">
      <Icon size={22} strokeWidth={1.75} />
    </span>
    <div class="tile-titles">
      <h3 class="tile-title">{pack.title}</h3>
      <div class="row-wrap" style="gap:6px">
        <span class="chip">{t(meta.key)}</span>
        {#if pack.bundled}<span class="badge badge-primary">{t("content.bundled")}</span>{/if}
      </div>
    </div>
  </header>

  <p class="tile-desc">{pack.description}</p>

  <div class="tile-stats">
    <div class="stat">
      <strong class="tabular">{bnInt(pack.rowCount)}</strong>
      <span>{t("content.records")}</span>
    </div>
    <div class="stat">
      <strong class="tabular">{formatBytes(pack.sizeBytes)}</strong>
      <span>{t("content.size")}</span>
    </div>
    <div class="stat">
      <strong class="tabular">{toBn(pack.version)}</strong>
      <span>{t("content.version")}</span>
    </div>
  </div>

  <footer class="tile-foot">
    <span class="tile-status">
      <Check size={14} strokeWidth={2.2} />
      {pack.bundled ? t("content.builtIn") : t("content.readyToUse")}
    </span>
    {#if pack.installedAt}
      <span class="tile-date">
        <CalendarDays size={13} strokeWidth={1.75} />
        {t("content.installedOn", { date: formatDateBn(pack.installedAt) })}
      </span>
    {/if}
  </footer>

  {#if !pack.bundled}
    <div class="tile-actions">
      <Button variant="danger-soft" size="sm" disabled={disabled || busy} onclick={() => onremove(pack)}>
        {#if busy}<LoaderCircle size={14} strokeWidth={2} class="spin" />{:else}<Trash2 size={14} strokeWidth={1.75} />{/if}
        {busy ? t("content.removing") : t("content.remove")}
      </Button>
    </div>
  {/if}
</article>

<style>
  .tile {
    display: flex;
    flex-direction: column;
    gap: 10px;
    padding: 16px 18px;
    border-top: 3px solid var(--primary);
    min-width: 0;
  }
  .tile-head {
    display: flex;
    align-items: flex-start;
    gap: 12px;
  }
  .tile-icon {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    flex-shrink: 0;
    width: 46px;
    height: 46px;
    border-radius: var(--radius-md);
    background: var(--primary-soft);
    color: var(--primary);
  }
  .tile-icon.hadith {
    background: var(--accent-soft);
    color: var(--accent);
  }
  .tile-icon.duas {
    background: var(--primary-soft);
    color: var(--success);
  }
  .tile-titles {
    display: flex;
    flex-direction: column;
    gap: 5px;
    min-width: 0;
  }
  .tile-title {
    margin: 0;
    font-size: var(--type-h3);
    font-weight: 700;
    line-height: 1.45;
  }
  .tile-desc {
    margin: 0;
    font-size: var(--type-sm);
    line-height: 1.7;
    color: var(--text-muted);
  }
  .tile-stats {
    display: grid;
    grid-template-columns: repeat(3, minmax(0, 1fr));
    gap: 8px;
    margin-top: auto;
    padding: 10px 0;
    border-top: 1px solid var(--border);
    border-bottom: 1px solid var(--border);
  }
  .stat {
    display: flex;
    flex-direction: column;
    gap: 2px;
    min-width: 0;
  }
  .stat strong {
    font-size: var(--type-sm);
    font-weight: 700;
    color: var(--text);
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }
  .stat span {
    font-size: var(--type-caption);
    color: var(--text-muted);
  }
  .tile-foot {
    display: flex;
    align-items: center;
    justify-content: space-between;
    flex-wrap: wrap;
    gap: 6px 12px;
    font-size: var(--type-caption);
    color: var(--text-muted);
  }
  .tile-status {
    display: inline-flex;
    align-items: center;
    gap: 5px;
    color: var(--primary);
    font-weight: 600;
  }
  .tile-date {
    display: inline-flex;
    align-items: center;
    gap: 5px;
  }
  .tile-actions {
    display: flex;
    justify-content: flex-end;
    gap: 8px;
  }
  :global(.spin) {
    animation: spin 0.9s linear infinite;
  }
  @keyframes spin {
    to {
      transform: rotate(360deg);
    }
  }
</style>
