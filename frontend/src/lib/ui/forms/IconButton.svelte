<script lang="ts">
  import type { Snippet } from "svelte";
  import type { HTMLButtonAttributes } from "svelte/elements";

  interface Props extends HTMLButtonAttributes {
    label: string;
    active?: boolean;
    children?: Snippet;
  }

  let { label, active = false, children, class: className = "", type = "button", ...rest }: Props = $props();
</script>

<button class="icon-btn {active ? 'active' : ''} {className}" aria-label={label} title={label} {type} {...rest}>
  {@render children?.()}
</button>
