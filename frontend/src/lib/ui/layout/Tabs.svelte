<script lang="ts">
  export interface TabItem {
    id: string;
    label: string;
  }

  interface Props {
    tabs: TabItem[];
    active: string;
    onselect: (id: string) => void;
  }

  let { tabs, active, onselect }: Props = $props();
</script>

<div class="tabs" role="tablist">
  {#each tabs as tab (tab.id)}
    <button
      type="button"
      role="tab"
      aria-selected={tab.id === active}
      class="tab {tab.id === active ? 'active' : ''}"
      onclick={() => onselect(tab.id)}
    >
      {tab.label}
    </button>
  {/each}
</div>
