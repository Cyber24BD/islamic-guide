<script lang="ts">
  import { Bookmark, ChevronLeft, Search, SlidersHorizontal } from "lucide-svelte";
  import { t } from "../../../lib/i18n";

  interface Props {
    title: string;
    subtitle: string;
    onback: () => void;
    onsearch?: () => void;
    onsettings: () => void;
    onbookmarks?: () => void;
  }

  let { title, subtitle, onback, onsearch, onsettings, onbookmarks }: Props = $props();
</script>

<header class="reader-bar">
  <button type="button" class="icon-btn" aria-label={t("common.back")} title={t("common.back")} onclick={onback}>
    <ChevronLeft size={22} strokeWidth={1.75} />
  </button>
  <div class="reader-title-wrap">
    <span class="reader-title truncate">{title}</span>
    {#if subtitle}<span class="reader-sub truncate">{subtitle}</span>{/if}
  </div>
  <div class="reader-actions">
    {#if onsearch}
      <button type="button" class="icon-btn" aria-label={t("quran.search")} title={t("quran.search")} onclick={onsearch}>
        <Search size={19} strokeWidth={1.75} />
      </button>
    {/if}
    {#if onbookmarks}
      <button type="button" class="icon-btn" aria-label={t("quran.bookmarks")} title={t("quran.bookmarks")} onclick={onbookmarks}>
        <Bookmark size={19} strokeWidth={1.75} />
      </button>
    {/if}
    <button type="button" class="icon-btn" aria-label={t("quran.readingSettings")} title={t("quran.readingSettings")} onclick={onsettings}>
      <SlidersHorizontal size={19} strokeWidth={1.75} />
    </button>
  </div>
</header>

<style>
  .reader-bar {
    position: sticky;
    top: -24px;
    z-index: 20;
    display: flex;
    align-items: center;
    gap: 8px;
    margin: -24px -32px 16px;
    padding: 10px 24px;
    background: var(--bg);
    border-bottom: 1px solid var(--border);
  }
  .reader-title-wrap {
    display: flex;
    flex-direction: column;
    flex: 1;
    min-width: 0;
    line-height: 1.35;
  }
  .reader-title {
    font-weight: 700;
    font-size: var(--type-h3);
  }
  .reader-sub {
    font-size: var(--type-caption);
    color: var(--text-muted);
  }
  .reader-actions {
    display: flex;
    align-items: center;
    gap: 2px;
  }
  @media (max-width: 899px) {
    .reader-bar {
      top: -16px;
      margin: -16px -16px 14px;
      padding: 8px 10px;
    }
  }
</style>
