<script lang="ts">
  import { habitIcon } from "../icons";

  let { name, size = 20 }: { name: string; size?: number } = $props();
  const Icon = $derived(habitIcon(name));
</script>

<Icon {size} strokeWidth={1.75} />
