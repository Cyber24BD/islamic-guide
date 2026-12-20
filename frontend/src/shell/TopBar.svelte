<script lang="ts">
  import { app } from "../lib/stores/app.svelte";
  import { viewport } from "../lib/platform/viewport.svelte";
  import { palette } from "../lib/stores/palette.svelte";
  import { notify } from "../lib/stores/notifications.svelte";
  import { assistant } from "../lib/stores/assistant.svelte";
  import { t } from "../lib/i18n";
  import { formatDateTimeBn } from "../lib/i18n/format";
  import { hijriToday } from "../lib/api/calendar";
  import AppIconMark from "../lib/ui/text/AppIconMark.svelte";
  import { Bell, CalendarDays, Menu, Search, Sparkles } from "lucide-svelte";

  let hijri = $state<{ formatted: string; banglaDate: string; gregorian: string } | null>(null);

  $effect(() => {
    // Refetch when the Hijri adjustment setting changes.
    const adj = app.settings.hijri_adjustment ?? "0";
    void adj;
    hijriToday()
      .then((h) => (hijri = h))
      .catch(() => (hijri = null));
  });

  function toggleAssistant() {
    if (viewport.isMobile) {
      app.navigate("ai.chat");
    } else {
      assistant.open = !assistant.open;
    }
  }
</script>

<header class="topbar">
  {#if viewport.isMobile}
    <button type="button" class="icon-btn" aria-label={t("common.openMenu")} onclick={() => app.openDrawer(true)}>
      <Menu size={22} strokeWidth={1.75} />
    </button>
    <button type="button" class="mobile-brand grow" onclick={() => app.navigate("home")}>
      <AppIconMark size={28} />
      <span class="truncate">{t("common.appName")}</span>
    </button>
  {:else}
    <button type="button" class="search-trigger" onclick={() => palette.show()} aria-label={t("nav.search")}>
      <Search size={17} strokeWidth={1.75} />
      <span class="search-trigger-text">{t("search.placeholder")}</span>
      <span class="kbd">Ctrl K</span>
    </button>
    <div class="grow"></div>
  {/if}

  {#if viewport.isMobile}
    <button type="button" class="icon-btn" aria-label={t("nav.search")} onclick={() => palette.show()}>
      <Search size={20} strokeWidth={1.75} />
    </button>
  {:else if hijri}
    <button type="button" class="date-chip" onclick={() => app.navigate("calendar.month")} title={hijri.banglaDate}>
      <CalendarDays size={16} strokeWidth={1.75} />
      <span>{hijri.formatted}</span>
      <span class="date-sep">·</span>
      <span class="date-bn">{hijri.banglaDate}</span>
    </button>
  {/if}

  <button
    type="button"
    class="icon-btn ai-toggle"
    class:active={assistant.open}
    aria-label={t("nav.ai")}
    title={t("nav.ai")}
    onclick={toggleAssistant}
  >
    <Sparkles size={20} strokeWidth={1.75} />
  </button>

  <div class="notif-wrap">
    <button
      type="button"
      class="icon-btn"
      aria-label={t("common.notifications")}
      title={t("common.notifications")}
      onclick={() => notify.togglePanel()}
    >
      <Bell size={20} strokeWidth={1.75} />
      {#if notify.unread > 0}
        <span class="dot" aria-hidden="true"></span>
      {/if}
    </button>

    {#if notify.panelOpen}
      <div class="notif-backdrop" role="presentation" onclick={() => notify.togglePanel(false)}></div>
      <div class="notif-panel" role="dialog" aria-label={t("common.notifications")}>
        <div class="row-between notif-head">
          <strong>{t("common.notifications")}</strong>
          {#if notify.reminders.length > 0}
            <button type="button" class="link-btn" onclick={() => notify.clearReminders()}>{t("common.clearAll")}</button>
          {/if}
        </div>
        {#if notify.reminders.length === 0}
          <p class="notif-empty">{t("common.noNotifications")}</p>
        {:else}
          <ul class="notif-list">
            {#each notify.reminders as r (r.id)}
              <li class="notif-item">
                <div class="notif-title">{r.title}</div>
                <div class="notif-body">{r.body}</div>
                <div class="notif-time">{formatDateTimeBn(r.at)}{r.dueTime ? ` · ${r.dueTime}` : ""}</div>
              </li>
            {/each}
          </ul>
        {/if}
      </div>
    {/if}
  </div>
</header>

<style>
  .search-trigger {
    display: flex;
    align-items: center;
    gap: 10px;
    width: min(360px, 40vw);
    height: 38px;
    padding: 0 10px 0 14px;
    border-radius: var(--radius-md);
    border: 1px solid var(--border);
    background: var(--surface-muted);
    color: var(--text-muted);
    font-size: var(--type-sm);
    transition: border-color var(--transition-fast), background var(--transition-fast);
  }
  .search-trigger:hover {
    border-color: var(--primary);
    background: var(--surface);
  }
  .search-trigger-text {
    flex: 1;
    text-align: start;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .mobile-brand {
    display: flex;
    align-items: center;
    gap: 8px;
    min-width: 0;
    border: 0;
    background: transparent;
    color: var(--text);
    font-weight: 700;
    font-size: 15px;
    text-align: start;
    padding: 0 2px;
  }
  .date-chip {
    display: inline-flex;
    align-items: center;
    gap: 7px;
    height: 36px;
    padding: 0 12px;
    border-radius: var(--radius-pill);
    border: 1px solid var(--border);
    background: var(--surface);
    color: var(--text);
    font-size: var(--type-caption);
    font-weight: 600;
    white-space: nowrap;
  }
  .date-chip:hover {
    border-color: var(--primary);
    background: var(--primary-soft);
  }
  .date-chip :global(svg) {
    color: var(--accent);
  }
  .date-sep {
    color: var(--text-muted);
  }
  .date-bn {
    color: var(--text-muted);
    font-weight: 500;
  }
  .ai-toggle {
    color: var(--primary);
  }
  .notif-wrap {
    position: relative;
  }
  .dot {
    position: absolute;
    top: 8px;
    inset-inline-end: 8px;
    width: 8px;
    height: 8px;
    border-radius: 50%;
    background: var(--accent);
    border: 2px solid var(--surface);
  }
  .notif-backdrop {
    position: fixed;
    inset: 0;
    z-index: 55;
  }
  .notif-panel {
    position: absolute;
    top: calc(100% + 10px);
    inset-inline-end: -8px;
    z-index: 56;
    width: min(340px, calc(100vw - 24px));
    padding: 14px;
    background: var(--surface);
    border: 1px solid var(--border);
    border-radius: var(--radius-lg);
    box-shadow: var(--shadow-floating);
  }
  .notif-head {
    margin-bottom: 8px;
  }
  .notif-empty {
    margin: 8px 0 4px;
    color: var(--text-muted);
    font-size: var(--type-sm);
  }
  .notif-list {
    list-style: none;
    margin: 0;
    padding: 0;
    display: flex;
    flex-direction: column;
    gap: 8px;
    max-height: 320px;
    overflow-y: auto;
  }
  .notif-item {
    padding: 10px 12px;
    border-radius: var(--radius-md);
    background: var(--surface-muted);
  }
  .notif-title {
    font-weight: 600;
    font-size: var(--type-sm);
  }
  .notif-body {
    font-size: var(--type-caption);
    color: var(--text-muted);
    line-height: 1.6;
  }
  .notif-time {
    margin-top: 4px;
    font-size: 11px;
    color: var(--text-muted);
  }
  @media (max-width: 1099px) {
    .date-bn,
    .date-sep {
      display: none;
    }
  }
</style>
