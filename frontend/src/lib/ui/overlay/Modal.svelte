<script lang="ts">
  import type { Snippet } from "svelte";
  import { X } from "lucide-svelte";
  import { pushBackHandler } from "../../platform/back.svelte";
  import { t } from "../../i18n";

  interface Props {
    open: boolean;
    title: string;
    size?: "sm" | "md" | "lg";
    onclose: () => void;
    children?: Snippet;
    footer?: Snippet;
  }

  let { open, title, size = "md", onclose, children, footer }: Props = $props();

  let dialogEl: HTMLDivElement | undefined = $state();

  $effect(() => {
    if (!open) return;
    const returnFocus = document.activeElement instanceof HTMLElement ? document.activeElement : null;
    void Promise.resolve().then(() => dialogEl?.focus());
    const off = pushBackHandler(() => {
      onclose();
      return true;
    });
    return () => {
      off();
      returnFocus?.focus?.();
    };
  });

  function cycleFocus(e: KeyboardEvent) {
    if (!dialogEl) return;
    const selector = 'a[href], button:not([disabled]), input:not([disabled]), select:not([disabled]), textarea:not([disabled]), [tabindex]:not([tabindex="-1"])';
    const items = Array.from(dialogEl.querySelectorAll<HTMLElement>(selector)).filter((el) => el.offsetParent !== null);
    if (items.length === 0) {
      e.preventDefault();
      dialogEl.focus();
      return;
    }
    const first = items[0];
    const last = items[items.length - 1];
    const active = document.activeElement;
    if (e.shiftKey && (active === first || active === dialogEl)) {
      e.preventDefault();
      last.focus();
    } else if (!e.shiftKey && active === last) {
      e.preventDefault();
      first.focus();
    }
  }

  function onKey(e: KeyboardEvent) {
    if (!open) return;
    if (e.key === "Escape") {
      e.stopPropagation();
      onclose();
      return;
    }
    if (e.key === "Tab") cycleFocus(e);
  }
</script>

<svelte:window onkeydown={onKey} />

{#if open}
  <div class="modal-backdrop animate-fade" role="presentation" onclick={(e) => e.target === e.currentTarget && onclose()}>
    <div class="modal modal-{size}" role="dialog" aria-modal="true" aria-label={title} tabindex="-1" bind:this={dialogEl}>
      <header class="modal-head">
        <h2 class="modal-title">{title}</h2>
        <button type="button" class="icon-btn" aria-label={t("common.close")} onclick={onclose}>
          <X size={20} strokeWidth={1.75} />
        </button>
      </header>
      <div class="modal-body">
        {@render children?.()}
      </div>
      {#if footer}
        <footer class="modal-foot">
          {@render footer()}
        </footer>
      {/if}
    </div>
  </div>
{/if}

<style>
  .modal-backdrop {
    position: fixed;
    inset: 0;
    z-index: 80;
    display: flex;
    align-items: center;
    justify-content: center;
    padding: 20px;
    background: var(--overlay);
  }
  .modal {
    display: flex;
    flex-direction: column;
    width: min(100%, 560px);
    max-height: min(86dvh, 760px);
    background: var(--surface);
    border: 1px solid var(--border);
    border-radius: var(--radius-xl);
    box-shadow: var(--shadow-drawer);
    overflow: hidden;
    animation: slide-up var(--transition-med) both;
  }
  .modal:focus {
    outline: none;
  }
  .modal-sm {
    width: min(100%, 420px);
  }
  .modal-lg {
    width: min(100%, 760px);
  }
  .modal-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
    padding: 14px 14px 14px 20px;
    border-bottom: 1px solid var(--border);
    flex-shrink: 0;
  }
  .modal-title {
    margin: 0;
    font-size: var(--type-h3);
    font-weight: 600;
  }
  .modal-body {
    padding: 18px 20px;
    overflow-y: auto;
    flex: 1;
  }
  .modal-foot {
    display: flex;
    align-items: center;
    justify-content: flex-end;
    gap: 8px;
    padding: 12px 20px;
    border-top: 1px solid var(--border);
    flex-shrink: 0;
  }
  @media (max-width: 599px) {
    .modal-backdrop {
      padding: 12px;
      align-items: flex-end;
    }
    .modal {
      max-height: 90dvh;
      border-end-start-radius: var(--radius-md);
      border-end-end-radius: var(--radius-md);
    }
  }
</style>
