<script lang="ts">
  import { Search, X } from "lucide-svelte";
  import { t } from "../../i18n";

  interface Props {
    value?: string;
    placeholder?: string;
    ariaLabel?: string;
    onsubmit?: (value: string) => void;
    autofocus?: boolean;
  }

  let { value = $bindable(""), placeholder = "", ariaLabel = "", onsubmit, autofocus = false }: Props = $props();

  function onKey(e: KeyboardEvent) {
    if (e.key === "Enter") onsubmit?.(value.trim());
  }

  function focusOnMount(enabled: boolean) {
    return (node: HTMLInputElement) => {
      if (enabled) queueMicrotask(() => node.focus());
    };
  }
</script>

<div class="search-box">
  <Search size={18} strokeWidth={1.75} class="search-icon" />
  <input
    class="input search-input"
    type="search"
    bind:value
    {placeholder}
    aria-label={ariaLabel || placeholder}
    {@attach focusOnMount(autofocus)}
    onkeydown={onKey}
    autocomplete="off"
    spellcheck="false"
  />
  {#if value}
    <button type="button" class="search-clear" aria-label={t("common.clear")} onclick={() => (value = "")}>
      <X size={16} strokeWidth={2} />
    </button>
  {/if}
</div>

<style>
  .search-box {
    position: relative;
    display: flex;
    align-items: center;
    width: 100%;
  }
  .search-box :global(.search-icon) {
    position: absolute;
    inset-inline-start: 12px;
    color: var(--text-muted);
    pointer-events: none;
  }
  .search-input {
    padding-inline-start: 38px;
    padding-inline-end: 36px;
  }
  .search-input::-webkit-search-cancel-button {
    display: none;
  }
  .search-clear {
    position: absolute;
    inset-inline-end: 6px;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 30px;
    height: 30px;
    border: 0;
    border-radius: var(--radius-sm);
    background: transparent;
    color: var(--text-muted);
  }
  .search-clear:hover {
    background: var(--surface-muted);
    color: var(--text);
  }
</style>
