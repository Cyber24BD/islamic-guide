<script lang="ts">
  import AppGlyph from "./AppGlyph.svelte";
  let { size = 20, strokeWidth = 1.75 }: { size?: number; strokeWidth?: number } = $props();
  void strokeWidth;
</script>

<AppGlyph name="star8" {size} class="glyph-icon" />
