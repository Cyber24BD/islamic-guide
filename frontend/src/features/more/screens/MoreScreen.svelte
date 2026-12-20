<script lang="ts">
  import { t } from "../../../lib/i18n";
  import { app } from "../../../lib/stores/app.svelte";
  import GlyphTasbih from "../../../lib/ui/icons/GlyphTasbih.svelte";
  import GlyphStar8 from "../../../lib/ui/icons/GlyphStar8.svelte";
  import {
    Archive, BookMarked, BookOpenText, CalendarDays, Clock, HandHeart, ListChecks, NotebookPen,
    Package, ScrollText, Search, Server, Settings, Sparkles,
  } from "lucide-svelte";

  interface Tile {
    name: string;
    titleKey: string;
    descKey: string;
    route: string;
    icon: "glyph" | "quran" | "hadith" | "prayer" | "duas" | "worship" | "journal" | "calendar" | "daily" | "ai" | "mcp" | "backup" | "content" | "search" | "settings";
  }
  interface Group {
    id: string;
    labelKey: string;
    tiles: Tile[];
  }

  const groups: Group[] = [
    {
      id: "study",
      labelKey: "more.groupStudy",
      tiles: [
        { name: "quran", titleKey: "nav.quran", descKey: "more.quranDesc", route: "quran.home", icon: "quran" },
        { name: "hadith", titleKey: "nav.hadith", descKey: "more.hadithDesc", route: "hadith.home", icon: "hadith" },
        { name: "daily", titleKey: "nav.daily", descKey: "more.dailyDesc", route: "daily.today", icon: "daily" },
      ],
    },
    {
      id: "worship",
      labelKey: "more.groupWorship",
      tiles: [
        { name: "prayer", titleKey: "nav.prayer", descKey: "more.prayerDesc", route: "prayer.home", icon: "prayer" },
        { name: "duas", titleKey: "nav.duas", descKey: "more.duasDesc", route: "duas.home", icon: "duas" },
        { name: "tasbih", titleKey: "nav.tasbih", descKey: "more.tasbihDesc", route: "tasbih.home", icon: "glyph" },
        { name: "worship", titleKey: "nav.worship", descKey: "more.worshipDesc", route: "worship.today", icon: "worship" },
        { name: "journal", titleKey: "nav.journal", descKey: "more.journalDesc", route: "journal.list", icon: "journal" },
        { name: "calendar", titleKey: "nav.calendar", descKey: "more.calendarDesc", route: "calendar.month", icon: "calendar" },
      ],
    },
    {
      id: "tools",
      labelKey: "more.groupTools",
      tiles: [
        { name: "search", titleKey: "nav.search", descKey: "more.searchDesc", route: "search", icon: "search" },
        { name: "ai", titleKey: "nav.ai", descKey: "more.aiDesc", route: "ai.chat", icon: "ai" },
        { name: "mcp", titleKey: "nav.mcp", descKey: "more.mcpDesc", route: "mcp.settings", icon: "mcp" },
        { name: "content", titleKey: "nav.content", descKey: "more.contentDesc", route: "content.storage", icon: "content" },
        { name: "backup", titleKey: "nav.backup", descKey: "more.backupDesc", route: "backup.home", icon: "backup" },
      ],
    },
    {
      id: "system",
      labelKey: "more.groupSystem",
      tiles: [
        { name: "settings", titleKey: "nav.settings", descKey: "more.settingsDesc", route: "settings.home", icon: "settings" },
      ],
    },
  ];
</script>

<div class="page-wide">
  <header class="more-head">
    <div>
      <h1 class="page-header-title">{t("nav.titleMore")}</h1>
      <p class="page-header-sub">{t("more.subtitle")}</p>
    </div>
    <span class="more-mark" aria-hidden="true"><GlyphStar8 size={26} /></span>
  </header>

  <div class="stack-lg">
    {#each groups as group (group.id)}
      <section>
        <h2 class="section-title">{t(group.labelKey)}</h2>
        <div class="more-grid">
          {#each group.tiles as tile (tile.name)}
            <button type="button" class="card card-hover more-tile" onclick={() => app.navigate(tile.route)}>
              <span class="icon-box">
                {#if tile.icon === "glyph"}<GlyphTasbih size={20} />
                {:else if tile.icon === "quran"}<BookOpenText size={20} strokeWidth={1.75} />
                {:else if tile.icon === "hadith"}<ScrollText size={20} strokeWidth={1.75} />
                {:else if tile.icon === "prayer"}<Clock size={20} strokeWidth={1.75} />
                {:else if tile.icon === "duas"}<HandHeart size={20} strokeWidth={1.75} />
                {:else if tile.icon === "worship"}<ListChecks size={20} strokeWidth={1.75} />
                {:else if tile.icon === "journal"}<NotebookPen size={20} strokeWidth={1.75} />
                {:else if tile.icon === "calendar"}<CalendarDays size={20} strokeWidth={1.75} />
                {:else if tile.icon === "daily"}<BookMarked size={20} strokeWidth={1.75} />
                {:else if tile.icon === "ai"}<Sparkles size={20} strokeWidth={1.75} />
                {:else if tile.icon === "mcp"}<Server size={20} strokeWidth={1.75} />
                {:else if tile.icon === "backup"}<Archive size={20} strokeWidth={1.75} />
                {:else if tile.icon === "content"}<Package size={20} strokeWidth={1.75} />
                {:else if tile.icon === "search"}<Search size={20} strokeWidth={1.75} />
                {:else}<Settings size={20} strokeWidth={1.75} />{/if}
              </span>
              <span class="more-tile-body">
                <span class="more-tile-title">{t(tile.titleKey)}</span>
                <span class="more-tile-desc">{t(tile.descKey)}</span>
              </span>
            </button>
          {/each}
        </div>
      </section>
    {/each}
  </div>
</div>

<style>
  .more-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
    margin-bottom: 20px;
  }
  .more-mark {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 52px;
    height: 52px;
    border-radius: var(--radius-lg);
    background: var(--accent-soft);
    color: var(--accent-foreground);
    flex-shrink: 0;
  }
  .more-grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(260px, 1fr));
    gap: 12px;
  }
  .more-tile {
    display: flex;
    align-items: flex-start;
    gap: 12px;
    padding: 16px;
    text-align: start;
    color: var(--text);
    min-height: 84px;
  }
  .more-tile-body {
    display: flex;
    flex-direction: column;
    gap: 2px;
    min-width: 0;
  }
  .more-tile-title {
    font-weight: 600;
    font-size: var(--type-body);
  }
  .more-tile-desc {
    color: var(--text-muted);
    font-size: var(--type-caption);
    line-height: 1.6;
  }
  @media (max-width: 599px) {
    .more-grid {
      grid-template-columns: minmax(0, 1fr);
    }
  }
</style>
