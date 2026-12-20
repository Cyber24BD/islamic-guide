<script lang="ts">
  import { assistant } from "../lib/stores/assistant.svelte";
  import { viewport } from "../lib/platform/viewport.svelte";
  import { pushBackHandler } from "../lib/platform/back.svelte";
  import { aiDrawer } from "../features/registry";

  const Drawer = $derived(aiDrawer);

  $effect(() => {
    if (viewport.isMobile || !assistant.open) return;
    const off = pushBackHandler(() => {
      assistant.close();
      return true;
    });
    return () => off();
  });
</script>

{#if !viewport.isMobile && assistant.open && Drawer}
  <div class="ai-scrim" role="presentation" onclick={() => assistant.close()}></div>
  <div class="ai-drawer-host" role="complementary" aria-label="AI">
    <Drawer />
  </div>
{/if}

<style>
  .ai-scrim {
    position: fixed;
    inset: 0;
    z-index: 58;
    background: var(--overlay);
    opacity: 0.35;
    animation: fade-in var(--transition-med) both;
  }
  .ai-drawer-host {
    position: fixed;
    inset-block: 0;
    inset-inline-end: 0;
    z-index: 59;
    width: min(var(--ai-drawer-w), 100vw);
    background: var(--surface);
    border-inline-start: 1px solid var(--border);
    box-shadow: var(--shadow-drawer);
    animation: slide-in-end var(--transition-med) both;
    overflow: hidden;
  }
  @media (min-width: 1280px) {
    .ai-scrim {
      background: transparent;
      opacity: 0;
    }
  }
</style>
