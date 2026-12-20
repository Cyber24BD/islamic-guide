<script lang="ts">
  import { BookOpenText, Bookmark, BookmarkCheck, ChevronRight, Copy, Share2 } from "lucide-svelte";
  import { t } from "../../../lib/i18n";
  import { toBn } from "../../../lib/i18n/format";
  import { excerptText, gradeLabel, gradeTone, segmentScripts } from "../format";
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

  const arExcerpt = $derived(excerptText(hadith.textAr, "ar", compact ? 210 : 520));
  const bnExcerpt = $derived(excerptText(hadith.textBn, "bn", compact ? 250 : 640));
  const bnSegments = $derived(segmentScripts(bnExcerpt));
  const grade = $derived(gradeLabel(hadith.grade, compact ? 1 : 2));
</script>

<article class="card hadith-card {compact ? 'compact' : ''}">
  <header class="row-between h-head">
    <button type="button" class="h-ref" onclick={onopen}>
      <span class="h-coll">{hadith.collectionName}</span>
      <span class="h-num">{t("hadith.hadithNumber", { number: toBn(hadith.hadithNumber) })}</span>
    </button>
    {#if grade}<span class="grade-badge {gradeTone(hadith.grade)}">{grade}</span>{/if}
  </header>

  {#if hadith.bookNameBn}
    <span class="book-chip"><BookOpenText size={13} strokeWidth={1.75} />{hadith.bookNameBn}</span>
  {/if}

  <div class="h-text">
    {#if arExcerpt}
      <p class="h-ar" lang="ar" dir="rtl">{arExcerpt}</p>
    {/if}
    {#if bnExcerpt}
      <p class="h-bn">
        {#each bnSegments as seg, i (i)}
          {#if seg.arabic}<span class="h-inline-ar" lang="ar" dir="rtl">{seg.text}</span>{:else}{seg.text}{/if}
        {/each}
      </p>
    {/if}
  </div>

  <footer class="row-between h-foot">
    {#if hadith.reference}
      <span class="ref-chip">{hadith.reference}</span>
    {:else}
      <span></span>
    {/if}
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
      <button type="button" class="read-btn" onclick={onopen}>
        {t("hadith.readHadith")}<ChevronRight size={16} strokeWidth={2} />
      </button>
    </div>
  </footer>
</article>

<style>
  .hadith-card {
    display: flex;
    flex-direction: column;
    gap: 10px;
    min-width: 0;
    border-inline-start: 3px solid var(--accent-soft);
    transition: border-color var(--transition-fast), background var(--transition-fast);
  }
  .hadith-card:hover {
    border-inline-start-color: var(--primary);
  }
  .h-head {
    gap: 8px;
    align-items: flex-start;
  }
  .h-ref {
    display: flex;
    align-items: center;
    gap: 6px;
    flex-wrap: wrap;
    padding: 0;
    border: 0;
    background: transparent;
    text-align: start;
    min-width: 0;
  }
  .h-coll {
    font-size: var(--type-caption);
    font-weight: 700;
    color: var(--primary);
  }
  .h-num {
    font-size: var(--type-caption);
    font-weight: 600;
    color: var(--text-muted);
  }
  .h-ref:hover .h-coll {
    text-decoration: underline;
  }
  .grade-badge {
    display: inline-flex;
    align-items: center;
    padding: 3px 9px;
    border-radius: var(--radius-pill);
    font-size: 11px;
    font-weight: 700;
    line-height: 1.6;
    flex-shrink: 0;
    max-width: 55%;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .grade-badge.primary {
    background: var(--primary-soft);
    color: var(--primary);
  }
  .grade-badge.accent {
    background: var(--accent-soft);
    color: var(--accent-foreground);
  }
  .grade-badge.warning {
    background: var(--danger-soft);
    color: var(--danger);
  }
  .book-chip {
    display: inline-flex;
    align-items: center;
    gap: 4px;
    align-self: flex-start;
    max-width: 100%;
    padding: 3px 9px;
    border-radius: var(--radius-sm);
    background: var(--surface-muted);
    color: var(--text-muted);
    font-size: 11px;
    font-weight: 600;
    line-height: 1.6;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .h-text {
    display: flex;
    flex-direction: column;
    gap: 12px;
    padding: 12px 14px;
    border-radius: var(--radius-md);
    background: linear-gradient(135deg, var(--surface-muted), var(--surface));
    border: 1px solid var(--border);
  }
  .h-ar {
    margin: 0;
    font-family: var(--font-arabic);
    font-size: 1.42em;
    line-height: 2.15;
    text-align: right;
    direction: rtl;
    color: var(--text);
    word-break: break-word;
  }
  .h-bn {
    margin: 0;
    font-size: var(--type-sm);
    line-height: 1.95;
    color: var(--text);
    word-break: break-word;
  }
  .compact .h-ar {
    font-size: 1.36em;
  }
  .compact .h-text {
    gap: 10px;
    padding: 10px 12px;
  }
  .h-inline-ar {
    font-family: var(--font-arabic);
    font-size: 1.14em;
    line-height: 1.85;
    font-weight: 500;
    color: var(--primary);
    direction: rtl;
    unicode-bidi: isolate;
  }
  .h-foot {
    padding-top: 9px;
    border-top: 1px solid var(--border);
    gap: 8px;
    flex-wrap: wrap;
  }
  .ref-chip {
    display: inline-flex;
    align-items: center;
    max-width: 100%;
    padding: 3px 10px;
    border-radius: var(--radius-pill);
    background: var(--accent-soft);
    color: var(--accent-foreground);
    font-size: var(--type-caption);
    font-weight: 600;
    line-height: 1.6;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .h-actions {
    display: flex;
    align-items: center;
    gap: 2px;
    flex-shrink: 0;
    margin-inline-start: auto;
  }
  .h-btn {
    width: 34px;
    height: 34px;
    color: var(--text-muted);
  }
  .h-btn.on {
    color: var(--accent);
  }
  .read-btn {
    display: inline-flex;
    align-items: center;
    gap: 3px;
    min-height: 34px;
    padding: 0 10px;
    border: 1px solid var(--border);
    border-radius: var(--radius-sm);
    background: var(--surface);
    color: var(--primary);
    font-size: var(--type-caption);
    font-weight: 600;
    transition: background var(--transition-fast), border-color var(--transition-fast);
  }
  .read-btn:hover {
    background: var(--primary-soft);
    border-color: var(--primary);
  }
  @media (max-width: 480px) {
    .h-text {
      padding: 10px 11px;
    }
    .h-btn {
      width: 32px;
      height: 32px;
    }
    .read-btn {
      padding: 0 8px;
    }
  }
</style>
