<script lang="ts">
  import type { IconLike } from "../../../lib/routing/types";
  import {
    Archive, BookOpenText, ChevronRight, Info, Languages, MapPin, Package, Palette, Server, Sparkles, User,
  } from "lucide-svelte";
  import { t } from "../../../lib/i18n";
  import { app } from "../../../lib/stores/app.svelte";
  import PageHeader from "../../../lib/ui/layout/PageHeader.svelte";

  interface Row {
    id: string;
    titleKey: string;
    descKey: string;
    icon: IconLike;
    route?: string;
    trailingKey?: string;
  }

  interface Group {
    id: string;
    labelKey: string;
    rows: Row[];
  }

  const groups: Group[] = [
    {
      id: "general",
      labelKey: "settings.sectionGeneral",
      rows: [
        { id: "profile", titleKey: "nav.titleProfile", descKey: "settings.rowProfileDesc", icon: User, route: "settings.profile" },
        { id: "appearance", titleKey: "nav.titleAppearance", descKey: "settings.rowAppearanceDesc", icon: Palette, route: "settings.appearance" },
        { id: "language", titleKey: "settings.language", descKey: "settings.rowLanguageDesc", icon: Languages, trailingKey: "settings.languageBn" },
        { id: "prayer", titleKey: "prayer.settings", descKey: "settings.rowPrayerDesc", icon: MapPin, route: "prayer.settings" },
      ],
    },
    {
      id: "data",
      labelKey: "settings.sectionData",
      rows: [
        { id: "content", titleKey: "nav.titleContent", descKey: "settings.rowContentDesc", icon: Package, route: "content.storage" },
        { id: "ai", titleKey: "nav.aiSettings", descKey: "settings.rowAiDesc", icon: Sparkles, route: "ai.settings" },
        { id: "mcp", titleKey: "nav.titleMCPServer", descKey: "settings.rowMcpDesc", icon: Server, route: "mcp.settings" },
        { id: "backup", titleKey: "nav.titleBackup", descKey: "settings.rowBackupDesc", icon: Archive, route: "backup.home" },
      ],
    },
    {
      id: "info",
      labelKey: "settings.sectionInfo",
      rows: [
        { id: "about", titleKey: "nav.titleAbout", descKey: "settings.rowAboutDesc", icon: Info, route: "settings.about" },
      ],
    },
  ];

  function open(row: Row): void {
    if (row.route) app.navigate(row.route);
  }
</script>

<div class="page">
  <PageHeader title={t("nav.titleSettings")} subtitle={t("nav.subtitleSettings")} />

  <div class="stack-lg">
    {#each groups as group (group.id)}
      <section>
        <h2 class="section-label">{t(group.labelKey)}</h2>
        <div class="card set-list">
          {#each group.rows as row (row.id)}
            {#if row.route}
              <button type="button" class="set-row" onclick={() => open(row)}>
                <span class="icon-box"><row.icon size={19} strokeWidth={1.75} /></span>
                <span class="set-main">
                  <span class="set-title">{t(row.titleKey)}</span>
                  <span class="set-desc">{t(row.descKey)}</span>
                </span>
                <ChevronRight size={17} strokeWidth={1.75} class="set-arrow" />
              </button>
            {:else}
              <div class="set-row static">
                <span class="icon-box"><row.icon size={19} strokeWidth={1.75} /></span>
                <span class="set-main">
                  <span class="set-title">{t(row.titleKey)}</span>
                  <span class="set-desc">{t(row.descKey)}</span>
                </span>
                {#if row.trailingKey}<span class="badge badge-primary">{t(row.trailingKey)}</span>{/if}
              </div>
            {/if}
          {/each}
        </div>
      </section>
    {/each}

    <div class="card set-foot">
      <BookOpenText size={17} strokeWidth={1.75} />
      <p class="hint" style="margin:0">{t("settings.privacyNote")}</p>
    </div>
  </div>
</div>

<style>
  .set-list {
    display: flex;
    flex-direction: column;
    padding: 4px 6px;
  }
  .set-row {
    display: flex;
    align-items: center;
    gap: 12px;
    width: 100%;
    min-height: 60px;
    padding: 10px 10px;
    border: 0;
    border-radius: var(--radius-md);
    background: transparent;
    color: var(--text);
    text-align: start;
    transition: background var(--transition-fast);
  }
  .set-row:hover:not(.static) {
    background: var(--surface-muted);
  }
  .set-row + .set-row {
    border-top: 1px solid var(--border);
    border-start-start-radius: 0;
    border-start-end-radius: 0;
  }
  .set-main {
    display: flex;
    flex-direction: column;
    gap: 2px;
    flex: 1;
    min-width: 0;
  }
  .set-title {
    font-size: var(--type-body);
    font-weight: 600;
    line-height: 1.5;
  }
  .set-desc {
    font-size: var(--type-caption);
    color: var(--text-muted);
    line-height: 1.6;
  }
  :global(.set-arrow) {
    color: var(--text-muted);
    flex-shrink: 0;
  }
  .set-foot {
    display: flex;
    align-items: center;
    gap: 9px;
    padding: 12px 14px;
    color: var(--primary);
    background: var(--primary-soft);
    border-color: transparent;
  }
  .set-foot .hint {
    color: var(--text);
  }
</style>
