<script lang="ts">
  import { app } from "../lib/stores/app.svelte";
  import { sidebarGroups, isActive } from "./navigation";
  import { t } from "../lib/i18n";
  import AppIconMark from "../lib/ui/text/AppIconMark.svelte";
  import NavIcon from "./NavIcon.svelte";
  import { X } from "lucide-svelte";
  import { pushBackHandler } from "../lib/platform/back.svelte";

  const groups = sidebarGroups();

  $effect(() => {
    if (!app.drawerOpen) return;
    const off = pushBackHandler(() => {
      app.openDrawer(false);
      return true;
    });
    return () => off();
  });

  function onKey(e: KeyboardEvent) {
    if (app.drawerOpen && e.key === "Escape") app.openDrawer(false);
  }

  function go(name: string) {
    app.navigate(name);
  }
</script>

<svelte:window onkeydown={onKey} />

{#if app.drawerOpen}
  <div class="mobile-drawer-backdrop animate-fade" role="presentation" onclick={() => app.openDrawer(false)}></div>
  <aside class="mobile-drawer" role="dialog" aria-modal="true" aria-label={t("common.menu")}>
    <div class="drawer-head">
      <div class="row grow">
        <AppIconMark size={34} />
        <div class="stack-sm" style="gap:0">
          <span class="drawer-title">{t("common.appName")}</span>
          <span class="drawer-sub">{t("nav.sidebarFooter")}</span>
        </div>
      </div>
      <button type="button" class="icon-btn" aria-label={t("common.closeMenu")} onclick={() => app.openDrawer(false)}>
        <X size={20} strokeWidth={1.75} />
      </button>
    </div>

    <nav class="drawer-nav" aria-label={t("common.menu")}>
      {#each groups as group (group.id)}
        <div class="drawer-group">
          <div class="drawer-group-label">{t(group.labelKey)}</div>
          {#each group.items as item (item.name)}
            <button
              type="button"
              class="drawer-item {isActive(item, app.route.name) ? 'active' : ''}"
              onclick={() => go(item.name)}
            >
              <NavIcon icon={item.route.icon} />
              <span class="truncate">{t(item.labelKey)}</span>
            </button>
          {/each}
        </div>
      {/each}
    </nav>

    <div class="drawer-foot">
      {t("common.appName")} · {t("common.version")} {app.status?.version ?? "0.1.0"}
    </div>
  </aside>
{/if}

<style>
  .drawer-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
    padding: 2px 4px 12px;
    border-bottom: 1px solid var(--border);
  }
  .drawer-title {
    font-weight: 700;
    font-size: 15px;
  }
  .drawer-sub {
    font-size: 11px;
    color: var(--text-muted);
  }
  .drawer-nav {
    flex: 1;
    display: flex;
    flex-direction: column;
    gap: 12px;
    overflow-y: auto;
    padding: 10px 0;
  }
  .drawer-group {
    display: flex;
    flex-direction: column;
    gap: 2px;
  }
  .drawer-group-label {
    padding: 0 10px 4px;
    font-size: 11px;
    font-weight: 600;
    color: var(--text-muted);
  }
  .drawer-item {
    display: flex;
    align-items: center;
    gap: 12px;
    width: 100%;
    min-height: 44px;
    padding: 0 12px;
    border: 0;
    border-radius: var(--radius-md);
    background: transparent;
    color: var(--text-muted);
    font-size: var(--type-body);
    font-weight: 500;
    text-align: start;
  }
  .drawer-item.active {
    background: var(--primary-soft);
    color: var(--primary);
    font-weight: 600;
  }
  .drawer-foot {
    padding-top: 10px;
    border-top: 1px solid var(--border);
    font-size: 11px;
    color: var(--text-muted);
    text-align: center;
  }
</style>
