<script lang="ts">
  import { BookOpenText, ScrollText } from "lucide-svelte";

  interface Props {
    label: string;
    kind?: string;
    onclick?: () => void;
  }

  let { label, kind = "", onclick }: Props = $props();
</script>

<button type="button" class="citation-chip" onclick={() => onclick?.()}>
  {#if kind === "hadith"}
    <ScrollText size={13} strokeWidth={1.75} />
  {:else}
    <BookOpenText size={13} strokeWidth={1.75} />
  {/if}
  <span>{label}</span>
</button>

<style>
  .citation-chip {
    display: inline-flex;
    align-items: center;
    gap: 5px;
    padding: 3px 10px;
    border-radius: var(--radius-pill);
    border: 1px solid var(--border);
    background: var(--surface-muted);
    color: var(--primary);
    font-size: var(--type-caption);
    font-weight: 600;
    line-height: 1.6;
    max-width: 100%;
  }
  .citation-chip:hover {
    border-color: var(--primary);
    background: var(--primary-soft);
  }
  .citation-chip span {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
</style>
