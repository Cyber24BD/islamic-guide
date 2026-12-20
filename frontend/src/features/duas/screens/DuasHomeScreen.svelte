<script lang="ts">
  import { onMount } from "svelte";
  import { Bookmark, Plus, Search, Sparkles, TriangleAlert } from "lucide-svelte";
  import { getAdhkarProgress, listDuaBookmarks, listDuaCategories } from "../../../lib/api/duas";
  import { errorText } from "../../../lib/api/errors";
  import { t } from "../../../lib/i18n";
  import { toBn } from "../../../lib/i18n/format";
  import { todayISO } from "../../../lib/utils/time";
  import { app } from "../../../lib/stores/app.svelte";
  import Button from "../../../lib/ui/forms/Button.svelte";
  import PageHeader from "../../../lib/ui/layout/PageHeader.svelte";
  import Skeleton from "../../../lib/ui/layout/Skeleton.svelte";
  import ProgressRing from "../../../lib/ui/data/ProgressRing.svelte";
  import DuaCategoryCard from "../components/DuaCategoryCard.svelte";
  import type { AdhkarProgress, DuaCategory } from "../types";

  let categories = $state<DuaCategory[]>([]);
  let progress = $state<AdhkarProgress | null>(null);
  let bookmarkCount = $state(0);
  let loading = $state(true);
  let error = $state("");

  async function load(): Promise<void> {
    loading = true;
    error = "";
    try {
      const [cats, prog, bms] = await Promise.all([listDuaCategories(), getAdhkarProgress(todayISO()), listDuaBookmarks()]);
      categories = cats as DuaCategory[];
      progress = prog as AdhkarProgress;
      bookmarkCount = (bms as unknown[]).length;
    } catch (e) {
      error = errorText(e);
    } finally {
      loading = false;
    }
  }

  onMount(() => { void load(); });

  const percent = $derived(progress && progress.total > 0 ? (progress.done / progress.total) * 100 : 0);
</script>

<div class="page">
  <PageHeader title={t("nav.duas")} subtitle={t("duas.categories")}>
    {#snippet actions()}
      <button type="button" class="icon-btn" aria-label={t("duas.newCustom")} title={t("duas.newCustom")} onclick={() => app.navigate("duas.custom", { id: 0 })}>
        <Plus size={21} strokeWidth={1.9} />
      </button>
      <button type="button" class="icon-btn" aria-label={t("duas.search")} title={t("duas.search")} onclick={() => app.navigate("duas.search")}>
        <Search size={20} strokeWidth={1.75} />
      </button>
      <button type="button" class="icon-btn" aria-label={t("duas.bookmarks")} title={t("duas.bookmarks")} onclick={() => app.navigate("duas.bookmarks")}>
        <Bookmark size={20} strokeWidth={1.75} />
      </button>
    {/snippet}
  </PageHeader>

  {#if loading}
    <div class="stack">
      <div class="card"><Skeleton lines={3} /></div>
      <div class="grid-2">
        {#each Array(4) as _, i (i)}<div class="card"><Skeleton lines={2} /></div>{/each}
      </div>
    </div>
  {:else if error}
    <div class="card empty">
      <TriangleAlert size={26} strokeWidth={1.75} />
      <p class="empty-title">{error}</p>
      <Button variant="secondary" onclick={() => void load()}>{t("common.retry")}</Button>
    </div>
  {:else}
    <div class="stack-lg">
      <section class="card adhkar-card">
        <ProgressRing value={percent} size={82} stroke={8} tone="accent">
          <span class="ring-num">{toBn(progress?.done ?? 0)}/{toBn(progress?.total ?? 0)}</span>
        </ProgressRing>
        <div class="grow">
          <h2 class="adhkar-title">{t("duas.adhkar")}</h2>
          <p class="hint" style="margin:2px 0 8px">{t("duas.adhkarHint")}</p>
          <Button size="sm" onclick={() => app.navigate("duas.adhkar")}>
            <Sparkles size={15} strokeWidth={1.75} />{t("duas.daily")}
          </Button>
        </div>
      </section>

      <div class="row-wrap">
        <button type="button" class="chip quick-chip" onclick={() => app.navigate("duas.search")}>
          <Search size={14} strokeWidth={1.75} />{t("duas.search")}
        </button>
        <button type="button" class="chip quick-chip" onclick={() => app.navigate("duas.bookmarks")}>
          <Bookmark size={14} strokeWidth={1.75} />{t("duas.bookmarks")} · {toBn(bookmarkCount)}
        </button>
      </div>

      <section>
        <h2 class="section-title">{t("duas.categories")}</h2>
        <div class="cat-grid">
          {#each categories as c (c.id)}
            <DuaCategoryCard category={c} onopen={() => app.navigate("duas.category", { categoryId: c.id, title: c.titleBn })} />
          {/each}
        </div>
      </section>
    </div>
  {/if}
</div>

<style>
  .adhkar-card {
    display: flex;
    align-items: center;
    gap: 16px;
  }
  .ring-num {
    font-size: var(--type-caption);
    font-weight: 700;
    color: var(--accent-foreground);
  }
  .adhkar-title {
    margin: 0;
    font-size: var(--type-h3);
    font-weight: 700;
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
  .cat-grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(270px, 1fr));
    gap: 10px;
  }
  @media (max-width: 599px) {
    .cat-grid {
      grid-template-columns: minmax(0, 1fr);
    }
  }
</style>
