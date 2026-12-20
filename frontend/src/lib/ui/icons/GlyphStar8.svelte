<script lang="ts">
  import AppGlyph from "./AppGlyph.svelte";
  let { size = 20 }: { size?: number } = $props();
</script>

<AppGlyph name="star8" {size} class="glyph-icon" />
