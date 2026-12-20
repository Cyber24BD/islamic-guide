<script lang="ts">
  import { t } from "../../i18n";

  interface Props {
    size?: number;
    class?: string;
  }

  let { size = 34, class: className = "" }: Props = $props();
</script>

<svg viewBox="0 0 48 48" width={size} height={size} class={className} role="img" aria-label={t("common.appName")}>
  <rect width="48" height="48" rx="12" fill="var(--primary)" />
  <polygon
    points="40,24 33.7,28.02 35.31,35.31 28.02,33.7 24,40 19.98,33.7 12.69,35.31 14.3,28.02 8,24 14.3,19.98 12.69,12.69 19.98,14.3 24,8 28.02,14.3 35.31,12.69 33.7,19.98"
    fill="none"
    stroke="var(--bg)"
    stroke-width="1.7"
    stroke-linejoin="round"
    opacity="0.92"
  />
  <path d="M27.6 19.4a5.3 5.3 0 1 0 0 9.2 4.3 4.3 0 0 1 0-9.2Z" fill="var(--accent)" />
  <circle cx="30.2" cy="24" r="1.15" fill="var(--accent)" />
</svg>
