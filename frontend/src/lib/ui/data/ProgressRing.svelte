<script lang="ts">
  import type { Snippet } from "svelte";

  interface Props {
    value: number;
    size?: number;
    stroke?: number;
    tone?: "primary" | "accent" | "success" | "warning";
    children?: Snippet;
  }

  let { value, size = 84, stroke = 7, tone = "primary", children }: Props = $props();

  const radius = $derived((size - stroke) / 2);
  const circumference = $derived(2 * Math.PI * radius);
  const pct = $derived(Math.max(0, Math.min(100, Number.isFinite(value) ? value : 0)));
  const offset = $derived(circumference * (1 - pct / 100));
  const color = $derived(
    tone === "accent" ? "var(--accent)" : tone === "success" ? "var(--success)" : tone === "warning" ? "var(--warning)" : "var(--primary)",
  );
</script>

<div class="pr-ring" style="width:{size}px;height:{size}px">
  <svg width={size} height={size} viewBox="0 0 {size} {size}" aria-hidden="true">
    <circle cx={size / 2} cy={size / 2} r={radius} fill="none" stroke="var(--surface-muted)" stroke-width={stroke} />
    <circle
      cx={size / 2}
      cy={size / 2}
      r={radius}
      fill="none"
      stroke={color}
      stroke-width={stroke}
      stroke-linecap="round"
      stroke-dasharray={circumference}
      stroke-dashoffset={offset}
      transform="rotate(-90 {size / 2} {size / 2})"
      style="transition: stroke-dashoffset var(--transition-med)"
    />
  </svg>
  <div class="pr-ring-center">
    {@render children?.()}
  </div>
</div>

<style>
  .pr-ring {
    position: relative;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    flex-shrink: 0;
  }
  .pr-ring svg {
    position: absolute;
    inset: 0;
  }
  .pr-ring-center {
    position: relative;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    text-align: center;
    line-height: 1.25;
    width: 100%;
    padding: 0 10px;
    box-sizing: border-box;
  }
</style>
