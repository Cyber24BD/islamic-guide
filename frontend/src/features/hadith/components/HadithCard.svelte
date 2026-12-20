<script lang="ts">
  import { Bookmark, BookmarkCheck, ChevronRight, Copy, Share2 } from "lucide-svelte";
  import { t } from "../../../lib/i18n";
  import { toBn } from "../../../lib/i18n/format";
  import type { Hadith } from "../types";

  interface Props {
    hadith: Pick<Hadith, "collectionId" | "collectionName" | "hadithNumber" | "textAr" | "textBn" | "grade" | "reference"> & { bookNameBn?: string };
    onopen: () => void;
    onbookmark?: () => void;
    oncopy?: () => void;
    onshare?: () => void;
    bookmarked?: boolean;
    compact?: boolean;
  }

  let { hadith, onopen, onbookmark, oncopy, onshare, bookmarked = false, compact = false }: Props = $props();
</script>

<article class="card hadith-card">
  <header class="row-between h-head">
    <button type="button" class="h-ref" onclick={onopen}>
      {hadith.collectionName} · {t("hadith.hadithNumber", { number: toBn(hadith.hadithNumber) })}
    </button>
    {#if hadith.grade}<span class="badge badge-primary">{hadith.grade}</span>{/if}
  </header>

  <p class="h-ar {compact ? 'clamp-2' : ''}" lang="ar" dir="rtl">{hadith.textAr}</p>
  <p class="h-bn {compact ? 'clamp-2' : ''}">{hadith.textBn}</p>

  <footer class="row-between h-foot">
    <span class="hint truncate">{hadith.bookNameBn || hadith.reference}</span>
    <div class="h-actions">
      {#if onbookmark}
        <button type="button" class="icon-btn h-btn {bookmarked ? 'on' : ''}" aria-label={bookmarked ? t("hadith.bookmarkRemove") : t("hadith.bookmarkAdd")} title={bookmarked ? t("hadith.bookmarkRemove") : t("hadith.bookmarkAdd")} onclick={onbookmark}>
          {#if bookmarked}<BookmarkCheck size={16} strokeWidth={1.75} />{:else}<Bookmark size={16} strokeWidth={1.75} />{/if}
        </button>
      {/if}
      {#if oncopy}
        <button type="button" class="icon-btn h-btn" aria-label={t("common.copy")} title={t("common.copy")} onclick={oncopy}>
          <Copy size={16} strokeWidth={1.75} />
        </button>
      {/if}
      {#if onshare}
        <button type="button" class="icon-btn h-btn" aria-label={t("common.share")} title={t("common.share")} onclick={onshare}>
          <Share2 size={16} strokeWidth={1.75} />
        </button>
      {/if}
      <button type="button" class="icon-btn h-btn" aria-label={t("hadith.readHadith")} title={t("hadith.readHadith")} onclick={onopen}>
        <ChevronRight size={17} strokeWidth={1.75} />
      </button>
    </div>
  </footer>
</article>

<style>
  .hadith-card {
    display: flex;
    flex-direction: column;
    gap: 9px;
    min-width: 0;
  }
  .h-head {
    gap: 8px;
  }
  .h-ref {
    font-size: var(--type-caption);
    font-weight: 700;
    color: var(--primary);
    text-align: start;
    padding: 0;
  }
  .h-ref:hover {
    text-decoration: underline;
  }
  .h-ar {
    margin: 0;
    font-family: var(--font-arabic);
    font-size: 1.3em;
    line-height: 2;
    text-align: right;
    color: var(--text);
  }
  .h-bn {
    margin: 0;
    font-size: var(--type-sm);
    line-height: 1.9;
    color: var(--text);
  }
  .h-foot {
    padding-top: 8px;
    border-top: 1px solid var(--border);
    gap: 8px;
  }
  .h-foot .hint {
    min-width: 0;
    flex: 1;
  }
  .h-actions {
    display: flex;
    align-items: center;
    gap: 2px;
    flex-shrink: 0;
  }
  .h-btn {
    width: 36px;
    height: 36px;
    color: var(--text-muted);
  }
  .h-btn.on {
    color: var(--accent);
  }
</style>
