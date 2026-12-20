<script lang="ts">
  interface Props {
    label: string;
    size?: number;
  }

  let { label, size = 34 }: Props = $props();
</script>

<span class="star-medallion" style="width:{size}px;height:{size}px;font-size:{Math.max(10, size * 0.34)}px" aria-hidden="true">
  <svg viewBox="0 0 40 40" width={size} height={size}>
    <polygon
      points="33.4,20 28.07,23.3 29.4,29.4 23.3,28.07 20,33.4 16.7,28.07 10.6,29.4 11.93,23.3 6.6,20 11.93,16.7 10.6,10.6 16.7,11.93 20,6.6 23.3,11.93 29.4,10.6 28.07,16.7"
      fill="var(--accent-soft)"
      stroke="var(--accent)"
      stroke-width="1.2"
      stroke-linejoin="round"
    />
  </svg>
  <span class="star-label">{label}</span>
</span>

<style>
  .star-medallion {
    position: relative;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    flex-shrink: 0;
  }
  .star-medallion svg {
    position: absolute;
    inset: 0;
  }
  .star-label {
    position: relative;
    font-weight: 700;
    color: var(--accent-foreground);
    line-height: 1;
    font-variant-numeric: tabular-nums;
  }
</style>
