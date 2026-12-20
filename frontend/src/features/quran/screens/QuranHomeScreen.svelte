<script lang="ts">
  import { onMount } from "svelte";
  import { ArrowUpRight, Bookmark, ChartColumn, Headphones, Play, Search, TriangleAlert } from "lucide-svelte";
  import { getLastRead, listQuranBookmarks, listSurahs } from "../../../lib/api/quran";
  import { errorText } from "../../../lib/api/errors";
  import { t } from "../../../lib/i18n";
  import { toBn } from "../../../lib/i18n/format";
  import { app } from "../../../lib/stores/app.svelte";
  import SearchInput from "../../../lib/ui/forms/SearchInput.svelte";
  import Button from "../../../lib/ui/forms/Button.svelte";
  import PageHeader from "../../../lib/ui/layout/PageHeader.svelte";
  import Skeleton from "../../../lib/ui/layout/Skeleton.svelte";
  import EmptyState from "../../../lib/ui/layout/EmptyState.svelte";
  import SurahListItem from "../components/SurahListItem.svelte";
  import type { LastRead, Surah } from "../types";

  let surahs = $state<Surah[]>([]);
  let lastRead = $state<LastRead | null>(null);
  let bookmarkCount = $state(0);
  let loading = $state(true);
  let error = $state("");
  let filter = $state("");

  const filtered = $derived.by(() => {
    const q = filter.trim().toLowerCase();
    if (!q) return surahs;
    return surahs.filter(
      (s) => s.nameBn.toLowerCase().includes(q) || s.meaningBn.toLowerCase().includes(q) || String(s.id) === q || String(s.id) === q.replace(/[০-৯]/g, (d) => String("০১২৩৪৫৬৭৮৯".indexOf(d))),
    );
  });

  async function load() {
    loading = true;
    error = "";
    try {
      const [list, lr, bms] = await Promise.all([listSurahs(), getLastRead(), listQuranBookmarks()]);
      surahs = list as Surah[];
      lastRead = lr && (lr as LastRead).exists ? (lr as LastRead) : null;
      bookmarkCount = (bms as unknown[]).length;
    } catch (e) {
      error = errorText(e);
    } finally {
      loading = false;
    }
  }

  onMount(() => { void load(); });

  function openSurah(id: number, ayah?: number) {
    app.navigate("quran.surah", ayah ? { surah: id, ayah } : { surah: id });
  }
</script>

<div class="page">
  <PageHeader title={t("nav.quran")} subtitle={t("quran.allSurahs")}>
    {#snippet actions()}
      <button type="button" class="icon-btn" aria-label={t("quran.listen")} title={t("quran.listen")} onclick={() => app.navigate("quran.listen")}>
        <Headphones size={20} strokeWidth={1.75} />
      </button>
      <button type="button" class="icon-btn" aria-label={t("quran.search")} title={t("quran.search")} onclick={() => app.navigate("quran.search")}>
        <Search size={20} strokeWidth={1.75} />
      </button>
      <button type="button" class="icon-btn" aria-label={t("quran.bookmarks")} title={t("quran.bookmarks")} onclick={() => app.navigate("quran.bookmarks")}>
        <Bookmark size={20} strokeWidth={1.75} />
      </button>
    {/snippet}
  </PageHeader>

  <div class="stack-lg">
    <section class="card listen-card">
      <span class="icon-box"><Headphones size={20} strokeWidth={1.75} /></span>
      <div class="grow">
        <div class="listen-title">{t("quran.listenPromptTitle")}</div>
        <p class="listen-text">{t("quran.listenPromptTextShort")}</p>
      </div>
      <Button size="sm" onclick={() => app.navigate("quran.listen")}>
        <Play size={14} strokeWidth={2} fill="currentColor" />{t("quran.listenStart")}
      </Button>
    </section>

    {#if lastRead}
      <section class="card last-card">
        <div class="row-between">
          <span class="section-label" style="margin:0">{t("quran.lastRead")}</span>
          <span class="badge badge-primary">{lastRead.surahNameBn} · {toBn(lastRead.ayah)}</span>
        </div>
        <p class="last-ar" lang="ar" dir="rtl">{lastRead.textAr}</p>
        <p class="last-bn clamp-2">{lastRead.textBn}</p>
        <div class="row-between last-foot">
          <span class="hint">{toBn(bookmarkCount)} {t("quran.bookmarks")}</span>
          <Button size="sm" onclick={() => openSurah(lastRead?.surahId ?? 1, lastRead?.ayah ?? 1)}>
            {t("quran.continueReading")}<ArrowUpRight size={15} strokeWidth={2} />
          </Button>
        </div>
      </section>
    {:else if !loading}
      <section class="card last-empty">
        <span class="icon-box"><Bookmark size={19} strokeWidth={1.75} /></span>
        <div class="grow">
          <div class="empty-line">{t("quran.lastReadEmpty")}</div>
          <div class="hint">{t("quran.continueReading")} · {toBn(bookmarkCount)} {t("quran.bookmarks")}</div>
        </div>
        <Button variant="secondary" size="sm" onclick={() => openSurah(1)}>{t("home.startReading")}</Button>
      </section>
    {/if}

    <div class="row-wrap">
      <button type="button" class="chip quick-chip" onclick={() => app.navigate("quran.search")}>
        <Search size={14} strokeWidth={1.75} />{t("quran.searchInQuran")}
      </button>
      <button type="button" class="chip quick-chip" onclick={() => app.navigate("quran.bookmarks")}>
        <Bookmark size={14} strokeWidth={1.75} />{t("quran.bookmarks")} · {toBn(bookmarkCount)}
      </button>
      <button type="button" class="chip quick-chip" onclick={() => app.navigate("quran.tracker")}>
        <ChartColumn size={14} strokeWidth={1.75} />{t("quran.tracker")}
      </button>
    </div>

    <section>
      <h2 class="section-title">{t("quran.surahs")}</h2>
      <SearchInput bind:value={filter} placeholder={t("quran.filterPlaceholder")} ariaLabel={t("quran.filterPlaceholder")} />

      {#if loading}
        <div class="surah-grid" style="margin-top:12px">
          {#each Array(8) as _, i (i)}<div class="card"><Skeleton lines={2} height={12} /></div>{/each}
        </div>
      {:else if error}
        <div class="card empty" style="margin-top:12px">
          <TriangleAlert size={26} strokeWidth={1.75} />
          <p class="empty-title">{error}</p>
          <Button variant="secondary" onclick={() => void load()}>{t("common.retry")}</Button>
        </div>
      {:else if filtered.length === 0}
        <EmptyState title={t("search.noResults")} text={t("search.noResultsHint")} />
      {:else}
        <p class="hint count-line">{toBn(filtered.length)} / {toBn(surahs.length)} {t("quran.surahs")}</p>
        <div class="surah-grid">
          {#each filtered as s (s.id)}
            <SurahListItem surah={s} onopen={() => openSurah(s.id)} />
          {/each}
        </div>
      {/if}
    </section>
  </div>
</div>

<style>
  .listen-card {
    display: flex;
    align-items: center;
    gap: 12px;
    flex-wrap: wrap;
    border-color: var(--accent-soft);
    background: linear-gradient(135deg, var(--accent-soft), var(--surface));
  }
  .listen-title {
    font-weight: 700;
    font-size: var(--type-sm);
    line-height: 1.5;
  }
  .listen-text {
    margin: 2px 0 0;
    font-size: var(--type-caption);
    line-height: 1.7;
    color: var(--text-muted);
  }
  .last-card {
    display: flex;
    flex-direction: column;
    gap: 8px;
  }
  .last-ar {
    margin: 4px 0 0;
    font-family: var(--font-arabic);
    font-size: 1.4em;
    line-height: 2;
    text-align: right;
    color: var(--text);
  }
  .last-bn {
    margin: 0;
    color: var(--text-muted);
    font-size: var(--type-sm);
    line-height: 1.8;
  }
  .last-foot {
    margin-top: 6px;
    padding-top: 10px;
    border-top: 1px solid var(--border);
  }
  .last-empty {
    display: flex;
    align-items: center;
    gap: 12px;
    flex-wrap: wrap;
  }
  .empty-line {
    font-weight: 600;
    font-size: var(--type-sm);
  }
  .quick-chip {
    min-height: 36px;
    padding: 0 12px;
    cursor: pointer;
  }
  .quick-chip:hover {
    border-color: var(--primary);
    background: var(--primary-soft);
    color: var(--primary);
  }
  .count-line {
    margin: 10px 0 8px;
  }
  .surah-grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(290px, 1fr));
    gap: 8px;
  }
  @media (max-width: 599px) {
    .surah-grid {
      grid-template-columns: minmax(0, 1fr);
    }
  }
</style>
