<script lang="ts">
  import { app } from "../lib/stores/app.svelte";
  import { sidebarGroups, isActive } from "./navigation";
  import { t } from "../lib/i18n";
  import { formatBytes } from "../lib/i18n/format";
  import AppIconMark from "../lib/ui/text/AppIconMark.svelte";
  import NavIcon from "./NavIcon.svelte";
  import { HardDrive, ShieldCheck } from "lucide-svelte";

  const groups = sidebarGroups();
  const size = $derived(formatBytes(app.status?.dataDirBytes ?? 0));
</script>

<aside class="sidebar">
  <button type="button" class="brand" onclick={() => app.navigate("home")} aria-label={t("common.appName")}>
    <AppIconMark size={38} />
    <span class="brand-text">
      <span class="brand-name">{t("common.appName")}</span>
      <span class="brand-sub">{t("nav.sidebarFooter")}</span>
    </span>
  </button>

  <nav class="side-nav" aria-label={t("common.menu")}>
    {#each groups as group (group.id)}
      <div class="side-group">
        <div class="side-group-label">{t(group.labelKey)}</div>
        {#each group.items as item (item.name)}
          <button
            type="button"
            class="side-item {isActive(item, app.route.name) ? 'active' : ''}"
            onclick={() => app.navigate(item.name)}
            aria-current={isActive(item, app.route.name) ? "page" : undefined}
          >
            <NavIcon icon={item.route.icon} />
            <span class="truncate">{t(item.labelKey)}</span>
          </button>
        {/each}
      </div>
    {/each}
  </nav>

  <div class="side-foot">
    <div class="storage-row" title={app.status?.dataDir ?? ""}>
      <span class="icon-box"><HardDrive size={17} strokeWidth={1.75} /></span>
      <span class="storage-text">
        <span class="storage-label">{t("nav.storageFooter")}</span>
        <span class="storage-size">{size}</span>
      </span>
    </div>
    <div class="local-note">
      <ShieldCheck size={14} strokeWidth={1.75} />
      <span>{t("nav.sidebarFooter")}</span>
    </div>
  </div>
</aside>

<style>
  .brand {
    display: flex;
    align-items: center;
    gap: 10px;
    padding: 6px 8px 10px;
    border: 0;
    background: transparent;
    text-align: start;
    color: var(--text);
  }
  .brand-text {
    display: flex;
    flex-direction: column;
    min-width: 0;
    line-height: 1.25;
  }
  .brand-name {
    font-weight: 700;
    font-size: 16px;
    white-space: nowrap;
  }
  .brand-sub {
    font-size: 11px;
    color: var(--text-muted);
  }
  .side-nav {
    flex: 1;
    display: flex;
    flex-direction: column;
    gap: 14px;
    overflow-y: auto;
    padding: 4px 0 12px;
  }
  .side-group {
    display: flex;
    flex-direction: column;
    gap: 2px;
  }
  .side-group-label {
    padding: 0 10px 4px;
    font-size: 11px;
    font-weight: 600;
    color: var(--text-muted);
    letter-spacing: 0.03em;
  }
  .side-item {
    display: flex;
    align-items: center;
    gap: 10px;
    width: 100%;
    min-height: 40px;
    padding: 0 10px;
    border: 0;
    border-radius: var(--radius-md);
    background: transparent;
    color: var(--text-muted);
    font-size: var(--type-sm);
    font-weight: 500;
    text-align: start;
    transition: background var(--transition-fast), color var(--transition-fast);
  }
  .side-item:hover {
    background: var(--surface-muted);
    color: var(--text);
  }
  .side-item.active {
    background: var(--primary-soft);
    color: var(--primary);
    font-weight: 600;
  }
  .side-foot {
    display: flex;
    flex-direction: column;
    gap: 8px;
    padding-top: 10px;
    border-top: 1px solid var(--border);
  }
  .storage-row {
    display: flex;
    align-items: center;
    gap: 10px;
    padding: 8px;
    border-radius: var(--radius-md);
    background: var(--surface-muted);
  }
  .storage-row .icon-box {
    width: 34px;
    height: 34px;
  }
  .storage-text {
    display: flex;
    flex-direction: column;
    line-height: 1.35;
    min-width: 0;
  }
  .storage-label {
    font-size: var(--type-caption);
    font-weight: 600;
  }
  .storage-size {
    font-size: 11px;
    color: var(--text-muted);
  }
  .local-note {
    display: flex;
    align-items: center;
    gap: 6px;
    padding: 0 8px;
    font-size: 11px;
    color: var(--text-muted);
  }
</style>
