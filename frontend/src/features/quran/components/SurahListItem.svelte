<script lang="ts">
  import { ChevronRight } from "lucide-svelte";
  import { t } from "../../../lib/i18n";
  import { toBn } from "../../../lib/i18n/format";

  let { surah, onopen }: { surah: { id: number; nameBn: string; meaningBn: string; ayahCount: number; revelation: string }; onopen: () => void } = $props();
</script>

<button type="button" class="list-row surah-row" onclick={onopen}>
  <span class="surah-num">{toBn(surah.id)}</span>
  <span class="surah-body">
    <span class="surah-name">{surah.nameBn}</span>
    <span class="surah-meta">{surah.meaningBn} · {surah.revelation === "meccan" ? t("quran.meccan") : t("quran.medinan")}</span>
  </span>
  <span class="surah-count">{toBn(surah.ayahCount)} {t("quran.ayahs")}</span>
  <ChevronRight size={17} strokeWidth={1.75} class="surah-arrow" />
</button>

<style>
  .surah-row {
    gap: 10px;
    padding: 11px 12px;
  }
  .surah-num {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 36px;
    height: 36px;
    flex-shrink: 0;
    border-radius: 11px;
    background: var(--accent-soft);
    color: var(--accent-foreground);
    font-weight: 700;
    font-size: var(--type-sm);
  }
  .surah-body {
    display: flex;
    flex-direction: column;
    gap: 1px;
    flex: 1;
    min-width: 0;
  }
  .surah-name {
    font-weight: 600;
    font-size: var(--type-body);
    line-height: 1.45;
  }
  .surah-meta {
    font-size: var(--type-caption);
    color: var(--text-muted);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .surah-count {
    font-size: 11px;
    color: var(--text-muted);
    white-space: nowrap;
    flex-shrink: 0;
  }
  :global(.surah-arrow) {
    color: var(--text-muted);
    flex-shrink: 0;
  }
  @media (max-width: 420px) {
    .surah-count {
      display: none;
    }
  }
</style>
