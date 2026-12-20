<script lang="ts">
  import { t } from "../../../lib/i18n";
  import Button from "../../../lib/ui/forms/Button.svelte";
  import IconButton from "../../../lib/ui/forms/IconButton.svelte";
  import { BookOpen, Bookmark, BookmarkCheck, Check, RotateCw, TriangleAlert } from "lucide-svelte";

  interface Props {
    card: import("../types").DailyCard | null;
    loading?: boolean;
    error?: string;
    onretry?: () => void;
    onread: (kind: "ayah" | "hadith") => void;
    onsaved: (kind: "ayah" | "hadith") => void;
    onopen: (kind: "ayah" | "hadith") => void;
    onnext?: (kind: "ayah" | "hadith") => void;
    busyKind?: string;
  }

  let { card, loading = false, error = "", onretry, onread, onsaved, onopen, onnext, busyKind = "" }: Props = $props();
</script>

{#if loading && !card}
  <div class="stack">
    <div class="card"><div class="skeleton-line"></div></div>
    <div class="card"><div class="skeleton-line"></div></div>
  </div>
{:else if error && !card}
  <div class="card empty">
    <TriangleAlert size={26} strokeWidth={1.75} />
    <p class="empty-title">{error}</p>
    {#if onretry}<Button variant="secondary" onclick={onretry}>{t("common.retry")}</Button>{/if}
  </div>
{:else if card}
  <div class="stack-lg">
    <article class="card daily-card">
      <header class="dc-head">
        <div class="row" style="gap:8px">
          <span class="icon-box"><BookOpen size={18} strokeWidth={1.75} /></span>
          <div>
            <h2 class="dc-title">{t("daily.ayah")}</h2>
            <p class="hint" style="margin:0">{card.ayah.reference}</p>
          </div>
        </div>
        <div class="row dc-tools" style="gap:4px">
          {#if card.ayah.read}<span class="badge badge-primary"><Check size={12} strokeWidth={2} />{t("daily.readStatus")}</span>{/if}
          {#if card.ayah.saved}<span class="badge badge-accent"><BookmarkCheck size={12} strokeWidth={2} />{t("daily.savedStatus")}</span>{/if}
          {#if onnext}
            <IconButton label={t("daily.newOne")} disabled={busyKind === "ayah-next"} onclick={() => onnext("ayah")}>
              <RotateCw size={16} strokeWidth={1.75} />
            </IconButton>
          {/if}
        </div>
      </header>
      <div class="dc-body">
        <p class="dc-ar" lang="ar" dir="rtl">{card.ayah.textAr}</p>
        <p class="dc-bn">{card.ayah.textBn}</p>
      </div>
      <footer class="dc-foot">
        <div class="row" style="gap:6px;flex-wrap:wrap">
          <Button variant={card.ayah.read ? "secondary" : "primary"} size="sm" disabled={busyKind === "ayah-read"} onclick={() => onread("ayah")}>
            <Check size={15} strokeWidth={1.75} />{card.ayah.read ? t("daily.read") : t("daily.markRead")}
          </Button>
          <Button variant="secondary" size="sm" disabled={busyKind === "ayah-save"} onclick={() => onsaved("ayah")}>
            {#if card.ayah.saved}<BookmarkCheck size={15} strokeWidth={1.75} />{:else}<Bookmark size={15} strokeWidth={1.75} />{/if}
            {t("daily.saveAyah")}
          </Button>
        </div>
        <button type="button" class="link-btn" onclick={() => onopen("ayah")}>{t("daily.openInQuran")} →</button>
      </footer>
    </article>

    <article class="card daily-card">
      <header class="dc-head">
        <div class="row" style="gap:8px">
          <span class="icon-box"><BookOpen size={18} strokeWidth={1.75} /></span>
          <div>
            <h2 class="dc-title">{t("daily.hadith")}</h2>
            <p class="hint" style="margin:0">{card.hadith.collectionName} · {card.hadith.reference}</p>
          </div>
        </div>
        <div class="row dc-tools" style="gap:4px">
          {#if card.hadith.grade}<span class="chip">{card.hadith.grade}</span>{/if}
          {#if card.hadith.read}<span class="badge badge-primary"><Check size={12} strokeWidth={2} />{t("daily.readStatus")}</span>{/if}
          {#if card.hadith.saved}<span class="badge badge-accent"><BookmarkCheck size={12} strokeWidth={2} />{t("daily.savedStatus")}</span>{/if}
          {#if onnext}
            <IconButton label={t("daily.newOne")} disabled={busyKind === "hadith-next"} onclick={() => onnext("hadith")}>
              <RotateCw size={16} strokeWidth={1.75} />
            </IconButton>
          {/if}
        </div>
      </header>
      <div class="dc-body">
        <p class="dc-ar" lang="ar" dir="rtl">{card.hadith.textAr}</p>
        <p class="dc-bn">{card.hadith.textBn}</p>
      </div>
      <footer class="dc-foot">
        <div class="row" style="gap:6px;flex-wrap:wrap">
          <Button variant={card.hadith.read ? "secondary" : "primary"} size="sm" disabled={busyKind === "hadith-read"} onclick={() => onread("hadith")}>
            <Check size={15} strokeWidth={1.75} />{card.hadith.read ? t("daily.read") : t("daily.markRead")}
          </Button>
          <Button variant="secondary" size="sm" disabled={busyKind === "hadith-save"} onclick={() => onsaved("hadith")}>
            {#if card.hadith.saved}<BookmarkCheck size={15} strokeWidth={1.75} />{:else}<Bookmark size={15} strokeWidth={1.75} />{/if}
            {t("daily.saveHadith")}
          </Button>
        </div>
        <button type="button" class="link-btn" onclick={() => onopen("hadith")}>{t("daily.openInHadith")} →</button>
      </footer>
    </article>
  </div>
{/if}

<style>
  .skeleton-line {
    height: 92px;
    border-radius: var(--radius-md);
    background: var(--surface-muted);
  }
  .daily-card {
    display: flex;
    flex-direction: column;
    gap: 10px;
  }
  .dc-head {
    display: flex;
    align-items: flex-start;
    justify-content: space-between;
    gap: 8px;
    flex-wrap: wrap;
  }
  .dc-tools {
    align-items: center;
    flex-wrap: wrap;
  }
  .dc-title {
    margin: 0;
    font-size: var(--type-h3);
    font-weight: 700;
  }
  .dc-body {
    display: flex;
    flex-direction: column;
    gap: 10px;
    height: 220px;
    overflow-y: auto;
    padding-inline-end: 6px;
    overscroll-behavior: contain;
    scrollbar-width: thin;
  }
  .dc-ar {
    margin: 0;
    padding: 14px 16px;
    border-radius: var(--radius-lg);
    background: var(--surface-muted);
    font-family: var(--font-arabic);
    font-size: 1.65em;
    line-height: 2.15;
    text-align: right;
    direction: rtl;
    color: var(--text);
    word-break: break-word;
    flex-shrink: 0;
  }
  .dc-bn {
    margin: 0;
    font-size: var(--type-body);
    line-height: 1.95;
    color: var(--text);
  }
  .dc-foot {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
    flex-wrap: wrap;
    padding-top: 10px;
    border-top: 1px solid var(--border);
  }
  @media (max-width: 699px) {
    .dc-body {
      height: 190px;
    }
  }
</style>
