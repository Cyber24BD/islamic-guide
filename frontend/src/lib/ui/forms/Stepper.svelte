<script lang="ts">
  import { Minus, Plus } from "lucide-svelte";
  import { toBn } from "../../i18n/format";
  import { t } from "../../i18n";

  interface Props {
    value?: number;
    min?: number;
    max?: number;
    step?: number;
    suffix?: string;
    disabled?: boolean;
    onchange?: (value: number) => void;
  }

  let { value = $bindable(0), min = -999, max = 999, step = 1, suffix = "", disabled = false, onchange }: Props = $props();

  function bump(delta: number) {
    if (disabled) return;
    const next = Math.min(max, Math.max(min, value + delta));
    if (next === value) return;
    value = next;
    onchange?.(value);
  }
</script>

<div class="stepper">
  <button type="button" class="icon-btn" aria-label={t("common.decrease")} disabled={disabled || value <= min} onclick={() => bump(-step)}>
    <Minus size={16} strokeWidth={2} />
  </button>
  <span class="value tabular">{toBn(value)}{suffix ? ` ${suffix}` : ""}</span>
  <button type="button" class="icon-btn" aria-label={t("common.increase")} disabled={disabled || value >= max} onclick={() => bump(step)}>
    <Plus size={16} strokeWidth={2} />
  </button>
</div>

<style>
  .stepper {
    display: inline-flex;
    align-items: center;
    gap: 2px;
    padding: 2px;
    border-radius: var(--radius-md);
    border: 1px solid var(--border);
    background: var(--surface);
    flex-shrink: 0;
  }
  .stepper .icon-btn {
    width: 32px;
    height: 32px;
    border-radius: var(--radius-sm);
  }
  .value {
    min-width: 44px;
    text-align: center;
    font-weight: 600;
    font-size: var(--type-sm);
    padding: 0 4px;
  }
</style>
