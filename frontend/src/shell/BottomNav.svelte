<script lang="ts">
  import { app } from "../lib/stores/app.svelte";
  import { bottomItems, isActive } from "./navigation";
  import { t } from "../lib/i18n";
  import { hapticTick } from "../lib/platform/haptics";
  import NavIcon from "./NavIcon.svelte";

  const items = bottomItems();

  function go(name: string) {
    hapticTick();
    app.navigate(name);
  }
</script>

<nav class="bottom-nav" aria-label={t("common.menu")}>
  {#each items as item (item.name)}
    <button
      type="button"
      class="bottom-nav-item {isActive(item, app.route.name) ? 'active' : ''}"
      onclick={() => go(item.name)}
      aria-current={isActive(item, app.route.name) ? "page" : undefined}
    >
      <NavIcon icon={item.route.icon} size={21} />
      <span>{t(item.labelKey)}</span>
    </button>
  {/each}
</nav>
