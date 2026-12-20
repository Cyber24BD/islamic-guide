<script lang="ts">
  import { onMount } from "svelte";
  import { ArrowUpRight, ChevronRight, Plus, TriangleAlert } from "lucide-svelte";
  import { listDuas } from "../../../lib/api/duas";
  import { errorText } from "../../../lib/api/errors";
  import { t } from "../../../lib/i18n";
  import { toBn } from "../../../lib/i18n/format";
  import { app } from "../../../lib/stores/app.svelte";
  import Button from "../../../lib/ui/forms/Button.svelte";
  import PageHeader from "../../../lib/ui/layout/PageHeader.svelte";
  import Skeleton from "../../../lib/ui/layout/Skeleton.svelte";
  import EmptyState from "../../../lib/ui/layout/EmptyState.svelte";
  import type { RouteParams } from "../../../lib/routing/types";
  import type { Dua } from "../types";

  let { params = {} }: { params?: RouteParams } = $props();
  const categoryId = $derived(Number(params.categoryId) || 0);
  const categoryTitle = $derived(typeof params.title === "string" ? params.title : "");
  const isCustom = $derived(categoryId === 1000);

  let items = $state<Dua[]>([]);
  let loading = $state(true);
  let error = $state("");

  const heading = $derived(categoryTitle || items[0]?.categoryTitleBn || (isCustom ? t("duas.customTitle") : t("nav.duas")));

  async function load(): Promise<void> {
    loading = true;
    error = "";
    try {
      items = (await listDuas(categoryId)) as Dua[];
    } catch (e) {
      error = errorText(e);
    } finally {
      loading = false;
    }
  }

  onMount(() => { void load(); });
</script>

<div class="page">
  <PageHeader
    title={heading}
    subtitle={t("duas.duasCount", { count: toBn(items.length) })}
    back={true}
    onback={() => app.goBack()}
  >
    {#snippet actions()}
      {#if isCustom}
        <Button size="sm" onclick={() => app.navigate("duas.custom", { id: 0 })}>
          <Plus size={15} strokeWidth={2} />{t("duas.newCustom")}
        </Button>
      {/if}
    {/snippet}
  </PageHeader>

  {#if loading}
    <div class="stack">
      {#each Array(3) as _, i (i)}<div class="card"><Skeleton lines={4} /></div>{/each}
    </div>
  {:else if error}
    <div class="card empty">
      <TriangleAlert size={26} strokeWidth={1.75} />
      <p class="empty-title">{error}</p>
      <Button variant="secondary" onclick={() => void load()}>{t("common.retry")}</Button>
    </div>
  {:else if items.length === 0 && isCustom}
    <EmptyState title={t("duas.customEmpty")} text={t("duas.customEmptyHint")}>
      <Button onclick={() => app.navigate("duas.custom", { id: 0 })}>
        <Plus size={16} strokeWidth={2} />{t("duas.newCustom")}
      </Button>
    </EmptyState>
  {:else if items.length === 0}
    <EmptyState title={t("duas.noDuas")} text={t("duas.categories")} />
  {:else}
    <div class="stack">
      {#each items as d (d.id)}
        <button type="button" class="card card-hover dua-card" onclick={() => app.navigate("duas.detail", { duaId: d.id })}>
          <div class="row-between" style="width:100%">
            <span class="dua-title">{d.titleBn}</span>
            {#if d.repeatCount > 1}<span class="badge badge-accent">{t("duas.repeat", { count: toBn(d.repeatCount) })}</span>{/if}
          </div>
          {#if d.textAr}<p class="dua-ar clamp-2" lang="ar" dir="rtl">{d.textAr}</p>{/if}
          {#if d.transliterationBn}<p class="dua-translit clamp-2">{d.transliterationBn}</p>{/if}
          {#if d.meaningBn}<p class="dua-bn clamp-2">{d.meaningBn}</p>{/if}
          <span class="dua-open">{t("duas.meaning")} <ArrowUpRight size={14} strokeWidth={2} /><ChevronRight size={14} strokeWidth={2} /></span>
        </button>
      {/each}
    </div>
  {/if}
</div>

<style>
  .dua-card {
    display: flex;
    flex-direction: column;
    gap: 7px;
    width: 100%;
    text-align: start;
    color: var(--text);
    min-width: 0;
  }
  .dua-title {
    font-size: var(--type-body);
    font-weight: 600;
  }
  .dua-ar {
    margin: 0;
    font-family: var(--font-arabic);
    font-size: 1.3em;
    line-height: 2;
    text-align: right;
    color: var(--text);
  }
  .dua-translit {
    margin: 0;
    font-size: var(--type-sm);
    line-height: 1.8;
    color: var(--primary);
    font-style: italic;
  }
  .dua-bn {
    margin: 0;
    font-size: var(--type-sm);
    line-height: 1.8;
    color: var(--text-muted);
  }
  .dua-open {
    display: inline-flex;
    align-items: center;
    gap: 4px;
    font-size: var(--type-caption);
    font-weight: 600;
    color: var(--primary);
  }
</style>
