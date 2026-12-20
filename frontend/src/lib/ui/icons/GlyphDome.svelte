<script lang="ts">
  import AppGlyph from "./AppGlyph.svelte";
  let { size = 20 }: { size?: number } = $props();
</script>

<AppGlyph name="dome" {size} class="glyph-icon" />
