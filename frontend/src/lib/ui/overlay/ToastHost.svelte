<script lang="ts">
  import { notify } from "../../stores/notifications.svelte";
  import { CircleCheck, Info, TriangleAlert, X } from "lucide-svelte";
  import { t } from "../../i18n";
</script>

<div class="toast-host" aria-live="polite">
  {#each notify.toasts as toast (toast.id)}
    <div
      class="toast {toast.kind === 'danger' || toast.kind === 'error'
        ? 'toast-error'
        : toast.kind === 'warning'
          ? 'toast-warning'
          : `toast-${toast.kind}`}"
      role="status"
    >
      {#if toast.kind === "success"}
        <CircleCheck size={18} strokeWidth={2} />
      {:else if toast.kind === "error" || toast.kind === "danger" || toast.kind === "warning"}
        <TriangleAlert size={18} strokeWidth={2} />
      {:else}
        <Info size={18} strokeWidth={2} />
      {/if}
      <span class="toast-text">{toast.message}</span>
      <button type="button" class="toast-close" aria-label={t("common.close")} onclick={() => notify.dismiss(toast.id)}>
        <X size={14} strokeWidth={2} />
      </button>
    </div>
  {/each}
</div>

<style>
  .toast-host {
    position: fixed;
    z-index: 120;
    inset-inline: 0;
    bottom: calc(16px + env(safe-area-inset-bottom, 0px));
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 8px;
    pointer-events: none;
    padding: 0 16px;
  }
  .toast {
    display: flex;
    align-items: center;
    gap: 10px;
    max-width: min(100%, 440px);
    padding: 10px 12px 10px 14px;
    border-radius: var(--radius-md);
    border: 1px solid var(--border);
    background: var(--surface);
    color: var(--text);
    box-shadow: var(--shadow-floating);
    font-size: var(--type-sm);
    pointer-events: auto;
    animation: slide-up var(--transition-med) both;
  }
  .toast-success :global(svg):first-child {
    color: var(--success);
  }
  .toast-error {
    border-color: var(--danger);
  }
  .toast-error :global(svg):first-child {
    color: var(--danger);
  }
  .toast-warning {
    border-color: var(--warning);
  }
  .toast-warning :global(svg):first-child {
    color: var(--warning);
  }
  .toast-info :global(svg):first-child {
    color: var(--primary);
  }
  .toast-text {
    flex: 1;
    line-height: 1.6;
  }
  .toast-close {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 24px;
    height: 24px;
    border: 0;
    border-radius: var(--radius-sm);
    background: transparent;
    color: var(--text-muted);
  }
  .toast-close:hover {
    background: var(--surface-muted);
  }
  @media (max-width: 899px) {
    .toast-host {
      bottom: calc(var(--bottomnav-h) + 16px + env(safe-area-inset-bottom, 0px));
    }
  }
</style>
