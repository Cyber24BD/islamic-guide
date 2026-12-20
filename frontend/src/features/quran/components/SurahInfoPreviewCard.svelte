<script lang="ts">
  import { ArrowUpRight, ScrollText } from "lucide-svelte";
  import { getSurahInfo } from "../../../lib/api/quran";
  import { t } from "../../../lib/i18n";
  import { toBn } from "../../../lib/i18n/format";
  import { app } from "../../../lib/stores/app.svelte";
  import type { SurahInfo } from "../types";

  interface Props {
    surahId: number;
  }

  let { surahId }: Props = $props();
  let info = $state<SurahInfo | null>(null);

  $effect(() => {
    const id = surahId;
    info = null;
    if (!id) return;
    let cancelled = false;
    void getSurahInfo(id)
      .then((res) => {
        if (!cancelled) info = res as SurahInfo;
      })
      .catch(() => {
        /* info card is optional; hide when unavailable */
      });
    return () => {
      cancelled = true;
    };
  });

  function open(): void {
    app.navigate("quran.surahInfo", { surah: surahId });
  }
</script>

{#if info}
  <button type="button" class="info-preview" onclick={open}>
    <span class="ip-icon"><ScrollText size={19} strokeWidth={1.75} /></span>
    <span class="ip-body">
      <span class="ip-head">
        <span class="ip-title">{t("quran.surahInfoTitle")}</span>
        <span class="ip-chip">
          {info.revelation === "meccan" ? t("quran.surahInfoMeccan") : t("quran.surahInfoMedinan")}
        </span>
        {#if info.revelationOrder > 0}
          <span class="ip-chip">{t("quran.surahInfoOrderValue", { n: toBn(info.revelationOrder) })}</span>
        {/if}
      </span>
      <span class="ip-theme clamp-2">{info.centralThemeBn}</span>
      <span class="ip-hint">{t("quran.surahInfoPreviewHint")}</span>
    </span>
    <span class="ip-open">
      {t("quran.surahInfoOpenFull")}
      <ArrowUpRight size={15} strokeWidth={2} />
    </span>
  </button>
{/if}

<style>
  .info-preview {
    display: flex;
    align-items: center;
    gap: 12px;
    width: 100%;
    padding: 13px 15px;
    margin-bottom: 14px;
    text-align: start;
    background: linear-gradient(135deg, var(--primary-soft) 0%, var(--surface) 55%, var(--accent-soft) 100%);
    border: 1px solid var(--border);
    border-radius: var(--radius-lg);
    color: var(--text);
    transition: border-color var(--transition-fast);
  }
  .info-preview:hover {
    border-color: var(--primary);
  }
  .ip-icon {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 40px;
    height: 40px;
    flex-shrink: 0;
    border-radius: var(--radius-md);
    background: var(--primary);
    color: var(--primary-foreground);
  }
  .ip-body {
    flex: 1;
    min-width: 0;
    display: flex;
    flex-direction: column;
    gap: 3px;
  }
  .ip-head {
    display: flex;
    align-items: center;
    gap: 6px;
    flex-wrap: wrap;
  }
  .ip-title {
    font-size: var(--type-sm);
    font-weight: 700;
  }
  .ip-chip {
    padding: 1px 8px;
    border-radius: var(--radius-pill);
    background: var(--surface);
    border: 1px solid var(--border);
    color: var(--text-muted);
    font-size: 11px;
    font-weight: 600;
    line-height: 1.7;
  }
  .ip-theme {
    font-size: var(--type-caption);
    color: var(--text-muted);
    line-height: 1.7;
  }
  .ip-hint {
    display: none;
    font-size: var(--type-caption);
    color: var(--primary);
    font-weight: 600;
  }
  .ip-open {
    display: inline-flex;
    align-items: center;
    gap: 4px;
    flex-shrink: 0;
    font-size: var(--type-caption);
    font-weight: 700;
    color: var(--primary);
  }
  @media (max-width: 599px) {
    .info-preview {
      flex-wrap: wrap;
      padding: 11px 12px;
    }
    .ip-open {
      width: 100%;
      justify-content: flex-end;
    }
  }
</style>
