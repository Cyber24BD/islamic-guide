<script lang="ts">
  import { ArrowUpRight, BookOpenText, NotebookPen, ScrollText } from "lucide-svelte";
  import { t } from "../../../lib/i18n";
  import { toBn } from "../../../lib/i18n/format";

  export interface Hit {
    kind: string;
    title: string;
    snippet: string;
    ref: string;
    route: string;
    params?: Record<string, unknown> | null;
  }
  export interface Group {
    kind: string;
    label: string;
    hits: Hit[];
    total: number;
  }

  interface Props {
    group: Group;
    labelKey: string;
    onopen: (hit: Hit) => void;
  }

  let { group, labelKey, onopen }: Props = $props();

  const Icon = $derived(group.kind === "journal" ? NotebookPen : group.kind === "hadith" ? ScrollText : BookOpenText);
</script>

<section>
  <h2 class="group-head">
    <Icon size={17} strokeWidth={1.75} />
    <span>{t(labelKey)}</span>
    <span class="badge">{toBn(group.total)}</span>
  </h2>
  <div class="row-list">
    {#each group.hits as hit, i (`${group.kind}-${i}-${hit.ref}`)}
      <button type="button" class="list-row result-row" onclick={() => onopen(hit)}>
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

<style>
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
  :global(.result-arrow) {
    flex-shrink: 0;
    color: var(--text-muted);
    margin-top: 3px;
  }
</style>
