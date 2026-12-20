<script lang="ts">
  import { onMount } from "svelte";
  import { ArrowUpRight, BookOpenText, NotebookPen, ScrollText, SearchX } from "lucide-svelte";
  import { searchGlobal } from "../../../lib/api/home";
  import { errorText } from "../../../lib/api/errors";
  import { t } from "../../../lib/i18n";
  import { toBn } from "../../../lib/i18n/format";
  import { app } from "../../../lib/stores/app.svelte";
  import SearchInput from "../../../lib/ui/forms/SearchInput.svelte";
  import EmptyState from "../../../lib/ui/layout/EmptyState.svelte";
  import Skeleton from "../../../lib/ui/layout/Skeleton.svelte";
  import PageHeader from "../../../lib/ui/layout/PageHeader.svelte";
  import type { RouteParams } from "../../../lib/routing/types";

  interface Hit {
    kind: string;
    title: string;
    snippet: string;
    ref: string;
    route: string;
    params?: Record<string, unknown> | null;
  }
  interface Group {
    kind: string;
    label: string;
    hits: Hit[];
    total: number;
  }
  interface Result {
    query: string;
    limit: number;
    groups: Group[];
    total: number;
    partial: boolean;
  }

  let { params = {} }: { params?: RouteParams } = $props();

  let query = $state(typeof params.q === "string" ? params.q : "");
  let result = $state<Result | null>(null);
  let loading = $state(false);
  let error = $state("");
  let seq = 0;
  let timer: ReturnType<typeof setTimeout> | undefined;

  const GROUP_KEYS: Record<string, string> = {
    quran: "search.groupQuran",
    hadith: "search.groupHadith",
    duas: "search.groupDuas",
    journal: "search.groupJournal",
  };

  function run(q: string) {
    const trimmed = q.trim();
    if (!trimmed) {
      result = null;
      loading = false;
      error = "";
      return;
    }
    const mine = ++seq;
    loading = true;
    error = "";
    searchGlobal(trimmed, 8)
      .then((res) => {
        if (mine !== seq) return;
        const r = res as Result;
        result = { ...r, groups: r.groups ?? [] };
      })
      .catch((e) => {
        if (mine !== seq) return;
        error = errorText(e);
        result = null;
      })
      .finally(() => {
        if (mine === seq) loading = false;
      });
  }

  function onInput(value: string) {
    if (timer) clearTimeout(timer);
    timer = setTimeout(() => run(value), 260);
  }

  $effect(() => {
    onInput(query);
  });

  onMount(() => {
    if (query.trim()) run(query);
    return () => { if (timer) clearTimeout(timer); };
  });

  function open(hit: Hit) {
    const p: RouteParams = {};
    if (hit.params) {
      for (const [k, v] of Object.entries(hit.params)) {
        if (typeof v === "string" || typeof v === "number" || typeof v === "boolean") p[k] = v;
      }
    }
    app.navigate(hit.route, p);
  }

  function iconFor(kind: string) {
    if (kind === "journal") return NotebookPen;
    if (kind === "hadith") return ScrollText;
    return BookOpenText;
  }

  const showHint = $derived(query.trim().length < 2);
</script>

<div class="page-narrow">
  <PageHeader title={t("nav.titleSearch")} subtitle={t("search.recentHint")} />

  <SearchInput
    bind:value={query}
    placeholder={t("search.placeholder")}
    ariaLabel={t("search.commandTitle")}
    autofocus={true}
  />

  <div class="search-body">
    {#if showHint}
      <div class="search-tips">
        <span class="chip"><BookOpenText size={13} strokeWidth={1.75} />{t("search.groupQuran")}</span>
        <span class="chip"><ScrollText size={13} strokeWidth={1.75} />{t("search.groupHadith")}</span>
        <span class="chip"><NotebookPen size={13} strokeWidth={1.75} />{t("search.groupJournal")}</span>
      </div>
      <p class="hint">{t("search.hint")}</p>
    {:else if loading && !result}
      <div class="stack">
        <div class="card"><Skeleton lines={3} /></div>
        <div class="card"><Skeleton lines={3} /></div>
      </div>
    {:else if error}
      <EmptyState title={error} />
    {:else if result && result.groups.length === 0}
      <EmptyState title={t("search.noResults")} text={t("search.noResultsHint")}>
        <SearchX size={0} />
      </EmptyState>
    {:else if result}
      <p class="hint result-total">{t("search.total", { count: toBn(result.total) })}{loading ? ` · ${t("search.loading")}` : ""}</p>
      {#if result.partial}
        <p class="partial-note">{t("search.partial")}</p>
      {/if}
      <div class="stack-lg">
        {#each result.groups as group (group.kind)}
          {@const Icon = iconFor(group.kind)}
          <section>
            <h2 class="group-head">
              <Icon size={17} strokeWidth={1.75} />
              <span>{t(GROUP_KEYS[group.kind] ?? "")}</span>
              <span class="badge">{toBn(group.total)}</span>
            </h2>
            <div class="row-list">
              {#each group.hits as hit, i (`${group.kind}-${i}-${hit.ref}`)}
                <button type="button" class="list-row result-row" onclick={() => open(hit)}>
                  <span class="result-main">
                    <span class="result-title">{hit.title}</span>
                    {#if hit.snippet}<span class="result-snippet clamp-2">{hit.snippet}</span>{/if}
                    {#if hit.ref}<span class="result-ref">{hit.ref}</span>{/if}
                  </span>
                  <ArrowUpRight size={17} strokeWidth={1.75} class="result-arrow" />
                </button>
              {/each}
            </div>
          </section>
        {/each}
      </div>
    {/if}
  </div>
</div>

<style>
  .search-body {
    margin-top: 16px;
    display: flex;
    flex-direction: column;
    gap: 10px;
  }
  .search-tips {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
    margin-top: 4px;
  }
  .result-total {
    margin: 0;
  }
  .partial-note {
    margin: 0;
    padding: 8px 12px;
    border-radius: var(--radius-md);
    background: var(--accent-soft);
    color: var(--accent-foreground);
    font-size: var(--type-caption);
  }
  .group-head {
    display: flex;
    align-items: center;
    gap: 8px;
    margin: 0 0 10px;
    font-size: var(--type-h3);
    font-weight: 600;
    color: var(--text);
  }
  .group-head :global(svg) {
    color: var(--primary);
  }
  .result-row {
    align-items: flex-start;
    padding: 13px 14px;
  }
  .result-main {
    display: flex;
    flex-direction: column;
    gap: 3px;
    flex: 1;
    min-width: 0;
  }
  .result-title {
    font-weight: 600;
    font-size: var(--type-sm);
    color: var(--text);
  }
  .result-snippet {
    font-size: var(--type-caption);
    color: var(--text-muted);
    line-height: 1.75;
  }
  .result-ref {
    font-size: 11px;
    font-weight: 600;
    color: var(--primary);
  }
  .result-arrow {
    flex-shrink: 0;
    color: var(--text-muted);
    margin-top: 3px;
  }
</style>
