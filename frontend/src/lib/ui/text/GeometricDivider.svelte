<script lang="ts">
  import AppGlyph from "../icons/AppGlyph.svelte";
</script>

<div class="geo-divider" aria-hidden="true">
  <span class="line"></span>
  <AppGlyph name="star8" size={14} />
  <span class="line"></span>
</div>

<style>
  .geo-divider {
    display: flex;
    align-items: center;
    gap: 10px;
    margin: 18px 0;
    color: var(--accent);
  }
  .line {
    flex: 1;
    height: 1px;
    background: var(--border);
  }
</style>
