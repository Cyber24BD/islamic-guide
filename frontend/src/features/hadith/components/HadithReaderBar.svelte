<script lang="ts">
  import { Bookmark, BookmarkCheck, ChevronLeft, Copy, Share2, SlidersHorizontal } from "lucide-svelte";
  import { t } from "../../../lib/i18n";

  interface Props {
    title: string;
    subtitle: string;
    bookmarked: boolean;
    onback: () => void;
    onbookmark?: () => void;
    oncopy?: () => void;
    onshare?: () => void;
    onsettings: () => void;
  }

  let { title, subtitle, bookmarked, onback, onbookmark, oncopy, onshare, onsettings }: Props = $props();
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
    {#if onbookmark}
      <button
        type="button"
        class="icon-btn {bookmarked ? 'active' : ''}"
        aria-label={bookmarked ? t("hadith.bookmarkRemove") : t("hadith.bookmarkAdd")}
        title={bookmarked ? t("hadith.bookmarkRemove") : t("hadith.bookmarkAdd")}
        onclick={onbookmark}
      >
        {#if bookmarked}<BookmarkCheck size={19} strokeWidth={1.75} />{:else}<Bookmark size={19} strokeWidth={1.75} />{/if}
      </button>
    {/if}
    {#if oncopy}
      <button type="button" class="icon-btn" aria-label={t("common.copy")} title={t("common.copy")} onclick={oncopy}>
        <Copy size={18} strokeWidth={1.75} />
      </button>
    {/if}
    {#if onshare}
      <button type="button" class="icon-btn" aria-label={t("common.share")} title={t("common.share")} onclick={onshare}>
        <Share2 size={18} strokeWidth={1.75} />
      </button>
    {/if}
    <button type="button" class="icon-btn" aria-label={t("hadith.readingSettings")} title={t("hadith.readingSettings")} onclick={onsettings}>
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
    flex-shrink: 0;
  }
  @media (max-width: 899px) {
    .reader-bar {
      top: -16px;
      margin: -16px -16px 14px;
      padding: 8px 10px;
    }
    .reader-actions :global(.icon-btn) {
      width: 38px;
      height: 38px;
    }
  }
  @media (max-width: 420px) {
    .reader-sub {
      display: none;
    }
  }
</style>
