<script lang="ts">
  interface Props {
    checked?: boolean;
    label?: string;
    disabled?: boolean;
    onchange?: (value: boolean) => void;
  }

  let { checked = $bindable(false), label = "", disabled = false, onchange }: Props = $props();

  function toggle() {
    if (disabled) return;
    checked = !checked;
    onchange?.(checked);
  }
</script>

<button
  type="button"
  class="switch {checked ? 'on' : ''}"
  role="switch"
  aria-checked={checked}
  aria-label={label}
  title={label}
  {disabled}
  onclick={toggle}
>
  <span class="knob"></span>
</button>

<style>
  .switch {
    position: relative;
    width: 42px;
    height: 24px;
    flex-shrink: 0;
    border-radius: var(--radius-pill);
    border: 1px solid var(--border);
    background: var(--surface-muted);
    padding: 0;
    transition: background var(--transition-fast), border-color var(--transition-fast);
  }
  .switch.on {
    background: var(--primary);
    border-color: var(--primary);
  }
  .switch:disabled {
    opacity: 0.5;
    cursor: not-allowed;
  }
  .knob {
    position: absolute;
    top: 2px;
    inset-inline-start: 2px;
    width: 18px;
    height: 18px;
    border-radius: 50%;
    background: var(--surface);
    box-shadow: var(--shadow-sm);
    transition: transform var(--transition-fast);
  }
  .switch.on .knob {
    transform: translateX(18px);
    background: var(--primary-foreground);
  }
</style>
