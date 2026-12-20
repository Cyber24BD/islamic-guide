<script lang="ts">
  import type { IconLike } from "../lib/routing/types";

  interface Props {
    icon?: IconLike;
    size?: number;
  }

  let { icon, size = 19 }: Props = $props();

  const Icon = $derived(icon);
</script>

{#if Icon}<Icon {size} strokeWidth={1.75} />{/if}
