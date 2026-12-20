<script lang="ts">
  import AppGlyph from "./AppGlyph.svelte";
  let { size = 20 }: { size?: number } = $props();
</script>

<AppGlyph name="kaaba" {size} class="glyph-icon" />
