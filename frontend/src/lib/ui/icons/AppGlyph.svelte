<script lang="ts">
  import qibla from "../../../assets/icons/qibla.svg?raw";
  import tasbih from "../../../assets/icons/tasbih.svg?raw";
  import dome from "../../../assets/icons/dome.svg?raw";
  import crescent from "../../../assets/icons/crescent.svg?raw";
  import mushaf from "../../../assets/icons/mushaf.svg?raw";
  import kaaba from "../../../assets/icons/kaaba.svg?raw";
  import star8 from "../../../assets/icons/star8.svg?raw";

  export type GlyphName = "qibla" | "tasbih" | "dome" | "crescent" | "mushaf" | "kaaba" | "star8";

  let { name, size = 20, class: className = "" }: { name: GlyphName; size?: number; class?: string } = $props();

  const glyphs: Record<GlyphName, string> = { qibla, tasbih, dome, crescent, mushaf, kaaba, star8 };
</script>

<span
  class="app-glyph {className}"
  style="display:inline-flex;width:{size}px;height:{size}px;flex-shrink:0"
  aria-hidden="true"
>{@html glyphs[name]}</span>

<style>
  .app-glyph :global(svg) {
    width: 100%;
    height: 100%;
    display: block;
  }
</style>
