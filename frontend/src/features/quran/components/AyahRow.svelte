<script lang="ts">
  import { Bookmark, BookmarkCheck, Check, Copy, Share2 } from "lucide-svelte";
  import { t } from "../../../lib/i18n";
  import { toBn } from "../../../lib/i18n/format";
  import type { Ayah } from "../types";

  interface Props {
    ayah: Ayah;
    bookmarked: boolean;
    active: boolean;
    showTranslation: boolean;
    onselect: () => void;
    onbookmark: () => void;
    oncopy: () => void;
    onshare: () => void;
  }

  let { ayah, bookmarked, active, showTranslation, onselect, onbookmark, oncopy, onshare }: Props = $props();
  let copied = $state(false);
  let copyTimer: ReturnType<typeof setTimeout> | undefined;

  function handleCopy() {
    oncopy();
    copied = true;
    if (copyTimer) clearTimeout(copyTimer);
    copyTimer = setTimeout(() => (copied = false), 1400);
  }
</script>

<article class="ayah {active ? 'active' : ''}" id="ayah-{ayah.ayah}">
  <p class="ayah-ar" lang="ar" dir="rtl">{ayah.textAr}</p>
  {#if showTranslation}
    <p class="ayah-bn">{ayah.textBn}</p>
  {/if}
  <footer class="ayah-foot">
    <button type="button" class="ayah-num" onclick={onselect} title={t("quran.jumpToAyah")}>
      {toBn(ayah.surahId)}:{toBn(ayah.ayah)}
    </button>
    <div class="ayah-actions">
      <button type="button" class="ayah-btn {bookmarked ? 'on' : ''}" aria-label={bookmarked ? t("quran.bookmarkRemove") : t("quran.bookmarkAdd")} title={bookmarked ? t("quran.bookmarkRemove") : t("quran.bookmarkAdd")} onclick={onbookmark}>
        {#if bookmarked}<BookmarkCheck size={16} strokeWidth={1.75} />{:else}<Bookmark size={16} strokeWidth={1.75} />{/if}
      </button>
      <button type="button" class="ayah-btn" aria-label={t("quran.copyVerse")} title={t("quran.copyVerse")} onclick={handleCopy}>
        {#if copied}<Check size={16} strokeWidth={2} />{:else}<Copy size={16} strokeWidth={1.75} />{/if}
      </button>
      <button type="button" class="ayah-btn" aria-label={t("quran.shareAyah")} title={t("quran.shareAyah")} onclick={onshare}>
        <Share2 size={16} strokeWidth={1.75} />
      </button>
    </div>
  </footer>
</article>

<style>
  .ayah {
    padding: 18px 20px 14px;
    background: var(--surface);
    border: 1px solid var(--border);
    border-radius: var(--radius-lg);
    scroll-margin-top: 16px;
    transition: border-color var(--transition-med), background var(--transition-med);
  }
  .ayah.active {
    border-color: var(--primary);
    background: var(--surface);
    box-shadow: 0 0 0 1px var(--primary);
  }
  .ayah-ar {
    margin: 0;
    font-family: var(--font-arabic);
    font-size: var(--ar-size, 25px);
    line-height: 2.1;
    text-align: right;
    direction: rtl;
    color: var(--text);
    word-break: break-word;
  }
  .ayah-bn {
    margin: 12px 0 0;
    font-size: var(--bn-size, 15.5px);
    line-height: 1.95;
    color: var(--text);
    padding-top: 12px;
    border-top: 1px dashed var(--border);
  }
  .ayah-foot {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
    margin-top: 12px;
  }
  .ayah-num {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    min-height: 30px;
    padding: 0 11px;
    border-radius: var(--radius-pill);
    border: 1px solid var(--border);
    background: var(--accent-soft);
    color: var(--accent-foreground);
    font-size: var(--type-caption);
    font-weight: 700;
    font-variant-numeric: tabular-nums;
  }
  .ayah-num:hover {
    border-color: var(--primary);
  }
  .ayah-actions {
    display: flex;
    align-items: center;
    gap: 2px;
  }
  .ayah-btn {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 36px;
    height: 36px;
    border: 0;
    border-radius: var(--radius-sm);
    background: transparent;
    color: var(--text-muted);
    transition: background var(--transition-fast), color var(--transition-fast);
  }
  .ayah-btn:hover {
    background: var(--surface-muted);
    color: var(--text);
  }
  .ayah-btn.on {
    color: var(--accent);
  }
  @media (max-width: 599px) {
    .ayah {
      padding: 15px 15px 10px;
    }
  }
</style>
