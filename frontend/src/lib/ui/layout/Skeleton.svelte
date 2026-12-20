<script lang="ts">
  interface Props {
    lines?: number;
    height?: number;
  }

  let { lines = 3, height = 14 }: Props = $props();
</script>

<div class="stack-sm" aria-hidden="true">
  {#each Array(lines) as _, i}
    <div class="skeleton" style="height:{height}px;width:{i === lines - 1 ? '62%' : '100%'}"></div>
  {/each}
</div>
