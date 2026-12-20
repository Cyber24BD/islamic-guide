<script lang="ts">
  import AppGlyph from "./AppGlyph.svelte";
  let { size = 20 }: { size?: number } = $props();
</script>

<AppGlyph name="crescent" {size} class="glyph-icon" />
