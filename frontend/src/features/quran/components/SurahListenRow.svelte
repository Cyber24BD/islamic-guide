<script lang="ts">
  import { Check, Download, LoaderCircle, Pause, Play, Trash2 } from "lucide-svelte";
  import { t } from "../../../lib/i18n";
  import { toBn } from "../../../lib/i18n/format";
  import type { Surah } from "../types";

  interface Props {
    surah: Surah;
    active: boolean;
    playing: boolean;
    loading: boolean;
    downloaded: boolean;
    downloadPercent: number;
    onplay: () => void;
    ondownload: () => void;
    onremove: () => void;
  }

  let { surah, active, playing, loading, downloaded, downloadPercent, onplay, ondownload, onremove }: Props = $props();

  const playLabel = $derived(active && playing ? t("quran.pause") : t("quran.play"));
  const busyDownload = $derived(downloadPercent >= 0);
</script>

<div class="listen-row {active ? 'active' : ''}">
  <button type="button" class="play-btn {active ? 'active' : ''}" aria-label="{playLabel}: {surah.nameBn}" title={playLabel} onclick={onplay}>
    {#if active && loading}
      <LoaderCircle size={20} strokeWidth={2} class="spin" />
    {:else if active && playing}
      <Pause size={19} strokeWidth={2} fill="currentColor" />
    {:else}
      <Play size={19} strokeWidth={2} fill="currentColor" />
    {/if}
  </button>

  <div class="row-main">
    <div class="row-top">
      <span class="row-num">{toBn(surah.id)}</span>
      <span class="row-name truncate">{surah.nameBn}</span>
      <span class="row-ar" lang="ar" dir="rtl">{surah.nameAr}</span>
    </div>
    <div class="row-meta truncate">
      {surah.meaningBn} · {surah.revelation === "meccan" ? t("quran.meccan") : t("quran.medinan")} · {toBn(surah.ayahCount)} {t("quran.ayahs")}
    </div>
  </div>

  <div class="row-actions">
    {#if downloaded}
      <span class="offline-mark" title={t("quran.offlineReady")} aria-label={t("quran.offlineReady")}>
        <Check size={16} strokeWidth={2.25} />
      </span>
      <button type="button" class="row-btn remove" aria-label="{t('quran.downloadRemove')}: {surah.nameBn}" title={t("quran.downloadRemove")} onclick={onremove}>
        <Trash2 size={16} strokeWidth={1.75} />
      </button>
    {:else if busyDownload}
      <button type="button" class="row-btn progress" disabled aria-label={t("quran.downloading", { percent: toBn(Math.round(downloadPercent)) })}>
        <LoaderCircle size={15} strokeWidth={2} class="spin" />
        <span>{toBn(Math.round(downloadPercent))}%</span>
      </button>
    {:else}
      <button type="button" class="row-btn" aria-label="{t('quran.downloadForOffline')}: {surah.nameBn}" title={t("quran.downloadForOffline")} onclick={ondownload}>
        <Download size={17} strokeWidth={1.75} />
      </button>
    {/if}
  </div>
</div>

<style>
  .listen-row {
    display: flex;
    align-items: center;
    gap: 10px;
    padding: 10px 12px;
    background: var(--surface);
    border: 1px solid var(--border);
    border-radius: var(--radius-md);
    transition: border-color var(--transition-fast), background var(--transition-fast);
  }
  .listen-row:hover {
    border-color: var(--primary);
  }
  .listen-row.active {
    border-color: var(--primary);
    background: var(--primary-soft);
  }
  .play-btn {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 40px;
    height: 40px;
    flex-shrink: 0;
    border: 1px solid var(--border);
    border-radius: 50%;
    background: var(--surface);
    color: var(--primary);
    transition: background var(--transition-fast), border-color var(--transition-fast), color var(--transition-fast);
  }
  .play-btn:hover {
    border-color: var(--primary);
    background: var(--primary);
    color: var(--primary-foreground);
  }
  .play-btn.active {
    background: var(--primary);
    border-color: var(--primary);
    color: var(--primary-foreground);
  }
  .row-main {
    flex: 1;
    min-width: 0;
    display: flex;
    flex-direction: column;
    gap: 2px;
  }
  .row-top {
    display: flex;
    align-items: baseline;
    gap: 8px;
    min-width: 0;
  }
  .row-num {
    font-size: var(--type-caption);
    font-weight: 700;
    color: var(--accent-foreground);
    font-variant-numeric: tabular-nums;
    flex-shrink: 0;
  }
  .row-name {
    font-weight: 600;
    font-size: var(--type-sm);
    min-width: 0;
  }
  .row-ar {
    font-family: var(--font-arabic);
    font-size: 16px;
    color: var(--primary);
    white-space: nowrap;
    flex-shrink: 0;
  }
  .row-meta {
    font-size: var(--type-caption);
    color: var(--text-muted);
  }
  .row-actions {
    display: flex;
    align-items: center;
    gap: 2px;
    flex-shrink: 0;
  }
  .row-btn {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    gap: 4px;
    min-width: 36px;
    height: 36px;
    padding: 0 6px;
    border: 0;
    border-radius: var(--radius-sm);
    background: transparent;
    color: var(--text-muted);
    transition: background var(--transition-fast), color var(--transition-fast);
  }
  .row-btn:hover {
    background: var(--surface-muted);
    color: var(--primary);
  }
  .row-btn.remove:hover {
    color: var(--danger);
  }
  .row-btn.progress {
    font-size: 11px;
    font-weight: 600;
    font-variant-numeric: tabular-nums;
    color: var(--primary);
    cursor: default;
  }
  .offline-mark {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 28px;
    height: 28px;
    border-radius: 50%;
    background: var(--primary-soft);
    color: var(--primary);
  }
  :global(.spin) {
    animation: spin 0.9s linear infinite;
  }
  @keyframes spin {
    to {
      transform: rotate(360deg);
    }
  }
  @media (max-width: 480px) {
    .row-ar {
      display: none;
    }
  }
</style>
