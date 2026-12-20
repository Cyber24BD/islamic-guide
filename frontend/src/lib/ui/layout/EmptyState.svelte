<script lang="ts">
  import type { Snippet } from "svelte";
  import AppGlyph from "../icons/AppGlyph.svelte";

  interface Props {
    title: string;
    text?: string;
    children?: Snippet;
  }

  let { title, text = "", children }: Props = $props();
</script>

<div class="empty">
  <div class="empty-mark" aria-hidden="true">
    <AppGlyph name="star8" size={30} />
  </div>
  <div class="empty-title">{title}</div>
  {#if text}
    <p class="empty-text">{text}</p>
  {/if}
  {#if children}
    <div class="empty-action">{@render children()}</div>
  {/if}
</div>

<style>
  .empty-mark {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 56px;
    height: 56px;
    border-radius: var(--radius-lg);
    background: var(--accent-soft);
    color: var(--accent-foreground);
    margin-bottom: 4px;
  }
  .empty-text {
    margin: 0;
    max-width: 360px;
    font-size: var(--type-sm);
    line-height: 1.75;
  }
  .empty-action {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 10px;
    margin-top: 8px;
  }
</style>
