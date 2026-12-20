<script lang="ts">
  import Modal from "./Modal.svelte";
  import Button from "../forms/Button.svelte";
  import { t } from "../../i18n";

  interface Props {
    open: boolean;
    title: string;
    message: string;
    confirmLabel?: string;
    cancelLabel?: string;
    danger?: boolean;
    busy?: boolean;
    onconfirm: () => void;
    onclose: () => void;
  }

  let {
    open,
    title,
    message,
    confirmLabel = "",
    cancelLabel = "",
    danger = false,
    busy = false,
    onconfirm,
    onclose,
  }: Props = $props();
</script>

<Modal {open} {title} size="sm" {onclose}>
  <p class="confirm-text">{message}</p>
  {#snippet footer()}
    <Button variant="secondary" onclick={onclose} disabled={busy}>{cancelLabel || t("common.cancel")}</Button>
    <Button variant={danger ? "danger" : "primary"} onclick={onconfirm} disabled={busy}>{confirmLabel || t("common.confirm")}</Button>
  {/snippet}
</Modal>

<style>
  .confirm-text {
    margin: 0;
    color: var(--text-muted);
    line-height: 1.8;
  }
</style>
