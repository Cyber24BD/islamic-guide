<script lang="ts">
  import type { Snippet } from "svelte";
  import { ChevronLeft } from "lucide-svelte";
  import { t } from "../../i18n";

  interface Props {
    title: string;
    subtitle?: string;
    back?: boolean;
    onback?: () => void;
    actions?: Snippet;
  }

  let { title, subtitle = "", back = false, onback, actions }: Props = $props();
</script>

<header class="page-header">
  {#if back}
    <button type="button" class="icon-btn" aria-label={t("common.back")} title={t("common.back")} onclick={onback}>
      <ChevronLeft size={22} strokeWidth={1.75} />
    </button>
  {/if}
  <div class="grow">
    <h1 class="page-header-title">{title}</h1>
    {#if subtitle}
      <p class="page-header-sub">{subtitle}</p>
    {/if}
  </div>
  {#if actions}
    <div class="row">{@render actions()}</div>
  {/if}
</header>
