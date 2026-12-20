<script lang="ts">
  import type { Snippet } from "svelte";
  import type { HTMLButtonAttributes } from "svelte/elements";

  interface Props extends HTMLButtonAttributes {
    variant?: "primary" | "secondary" | "ghost" | "danger" | "danger-soft";
    size?: "md" | "sm";
    children?: Snippet;
  }

  let { variant = "primary", size = "md", children, class: className = "", type = "button", ...rest }: Props = $props();
</script>

<button class="btn btn-{variant} {size === 'sm' ? 'btn-sm' : ''} {className}" {type} {...rest}>
  {@render children?.()}
</button>
