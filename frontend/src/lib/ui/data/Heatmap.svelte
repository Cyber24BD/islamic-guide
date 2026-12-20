<script lang="ts">
  export interface HeatCell {
    date: string;
    level: number;
    label?: string;
  }

  interface Props {
    cells: HeatCell[];
    cellSize?: number;
  }

  let { cells, cellSize = 13 }: Props = $props();
</script>

<div class="heatmap" role="img" style="--cell:{cellSize}px">
  {#each cells as cell (cell.date)}
    <span class="heat-cell level-{Math.max(0, Math.min(4, cell.level))}" title={cell.label || cell.date}></span>
  {/each}
</div>

<style>
  .heatmap {
    display: grid;
    grid-auto-flow: column;
    grid-template-rows: repeat(7, var(--cell));
    grid-auto-columns: var(--cell);
    gap: 3px;
    overflow-x: auto;
    padding-bottom: 4px;
  }
  .heat-cell {
    width: var(--cell);
    height: var(--cell);
    border-radius: 3px;
    background: var(--surface-muted);
    border: 1px solid transparent;
  }
  .level-1 {
    background: color-mix(in srgb, var(--primary) 28%, var(--surface-muted));
  }
  .level-2 {
    background: color-mix(in srgb, var(--primary) 52%, var(--surface-muted));
  }
  .level-3 {
    background: color-mix(in srgb, var(--primary) 76%, var(--surface-muted));
  }
  .level-4 {
    background: var(--primary);
  }
</style>
