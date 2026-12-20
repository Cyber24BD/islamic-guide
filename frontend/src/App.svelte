<script lang="ts">
  import { onMount } from "svelte";
  import { app } from "./lib/stores/app.svelte";
  import { viewport } from "./lib/platform/viewport.svelte";
  import { palette } from "./lib/stores/palette.svelte";
  import { notify } from "./lib/stores/notifications.svelte";
  import { assistant } from "./lib/stores/assistant.svelte";
  import { runTopBackHandler } from "./lib/platform/back.svelte";
  import { onEvent, type ChangedPayload, type ReminderPayload, type ServerStatusPayload } from "./lib/api/events";
  import { inWails } from "./lib/api/client";
  import type { RouteParams } from "./lib/routing/types";
  import { routes, quranPlayer, QuranMiniPlayer } from "./features/registry";
  import { t } from "./lib/i18n";
  import { errorText } from "./lib/api/errors";
  import Sidebar from "./shell/Sidebar.svelte";
  import TopBar from "./shell/TopBar.svelte";
  import BottomNav from "./shell/BottomNav.svelte";
  import MobileDrawer from "./shell/MobileDrawer.svelte";
  import CommandPalette from "./shell/CommandPalette.svelte";
  import AIDrawerHost from "./shell/AIDrawerHost.svelte";
  import ToastHost from "./lib/ui/overlay/ToastHost.svelte";
  import AppIconMark from "./lib/ui/text/AppIconMark.svelte";
  import Button from "./lib/ui/forms/Button.svelte";
  import { TriangleAlert } from "lucide-svelte";

  const currentRoute = $derived(routes.find((r) => r.name === app.route.name) ?? routes[0]);
  const Current = $derived(currentRoute?.component);

  let scroller = $state<HTMLElement | null>(null);

  $effect(() => {
    void app.navTick;
    if (scroller) scroller.scrollTop = 0;
  });

  $effect(() => {
    const title = currentRoute ? t(currentRoute.titleKey) : t("common.appName");
    document.title = `${title} · ${t("common.appName")}`;
  });

  /** Consumes the back action; returns false only when already at home. */
  function handleBack(): boolean {
    if (runTopBackHandler()) return true;
    if (palette.open) {
      palette.hide();
      return true;
    }
    if (assistant.open) {
      assistant.close();
      return true;
    }
    if (app.drawerOpen) {
      app.openDrawer(false);
      return true;
    }
    const canGoBack = app.stack.length > 0 || app.route.name !== "home";
    app.goBack();
    return canGoBack;
  }

  function onKeydown(e: KeyboardEvent): void {
    if ((e.ctrlKey || e.metaKey) && !e.altKey && e.key.toLowerCase() === "k") {
      e.preventDefault();
      if (palette.open) palette.hide();
      else palette.show();
      return;
    }
    if (e.key === "Escape" && !palette.open && !app.drawerOpen) {
      const target = e.target as HTMLElement | null;
      if (target && /^(INPUT|TEXTAREA|SELECT)$/.test(target.tagName)) return;
      if (assistant.open || app.stack.length > 0) handleBack();
    }
  }

  /** Web preview only: `#/route.name?key=value` deep links for isolated browser QA. */
  function applyHash(): boolean {
    const raw = window.location.hash.replace(/^#\/?/, "");
    if (!raw) return false;
    const [name, qs] = raw.split("?");
    if (!name) return false;
    const params: RouteParams = {};
    for (const [k, v] of new URLSearchParams(qs ?? "")) params[k] = v;
    app.replace(decodeURIComponent(name), params);
    return true;
  }

  onMount(() => {
    viewport.init();
    if (!inWails()) {
      applyHash();
    }
    void app.boot();

    const onHash = () => {
      if (!inWails() && !applyHash()) app.replace("home");
    };
    window.addEventListener("hashchange", onHash);

    const offs = [
      onEvent<ChangedPayload>("islamic-guide:changed", (p) => {
        void app.refresh();
        if (p?.module === "backup" || p?.module === "content") void app.refresh();
      }),
      onEvent<ReminderPayload>("reminder:fired", (p) => {
        if (!p) return;
        notify.pushReminder({
          module: p.module,
          entityId: p.entityId,
          title: p.title,
          body: p.body,
          dueDate: p.dueDate,
          dueTime: p.dueTime,
        });
      }),
      onEvent<ServerStatusPayload>("server:status", () => {
        void app.refresh();
      }),
    ];

    const onPlatformBack = (e: Event) => {
      if (handleBack()) e.preventDefault();
    };
    window.addEventListener("islamic-guide:back", onPlatformBack);

    return () => {
      for (const off of offs) off();
      window.removeEventListener("islamic-guide:back", onPlatformBack);
      window.removeEventListener("hashchange", onHash);
    };
  });
</script>

<svelte:window onkeydown={onKeydown} />

{#if !app.ready}
  <div class="boot-screen" role="status" aria-live="polite">
    <AppIconMark size={56} />
    <span class="boot-text">{t("common.loading")}</span>
  </div>
{:else if app.bootError && !app.status}
  <div class="boot-screen" role="alert">
    <span class="boot-error-icon"><TriangleAlert size={30} strokeWidth={1.75} /></span>
    <strong class="boot-error-title">{t("common.loadFailed")}</strong>
    <p class="boot-error-text">{errorText(app.bootError)}</p>
    <Button variant="primary" onclick={() => void app.load()}>{t("common.retry")}</Button>
  </div>
{:else}
  <div class="app-shell">
    {#if !viewport.isMobile}
      <Sidebar />
    {/if}

    <div class="main-col">
      <TopBar />
      <main class="main-scroll {quranPlayer.track ? 'has-player' : ''}" bind:this={scroller} id="main-content">
        {#key app.route.name + JSON.stringify(app.route.params)}
          {#if Current}
            <Current params={app.route.params} />
          {/if}
        {/key}
      </main>
    </div>
  </div>

  {#if viewport.isMobile}
    <MobileDrawer />
    <BottomNav />
  {/if}

  <AIDrawerHost />
  <CommandPalette />
  <QuranMiniPlayer />
  <ToastHost />
{/if}

<style>
  .boot-screen {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: 14px;
    min-height: 100dvh;
    padding: 24px;
    background: var(--bg);
    color: var(--text);
    text-align: center;
  }
  .boot-text {
    font-size: var(--type-sm);
    color: var(--text-muted);
  }
  .boot-error-icon {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 60px;
    height: 60px;
    border-radius: 50%;
    background: var(--danger-soft);
    color: var(--danger);
  }
  .boot-error-title {
    font-size: var(--type-h2);
  }
  .boot-error-text {
    margin: 0;
    max-width: 420px;
    font-size: var(--type-sm);
    line-height: 1.8;
    color: var(--text-muted);
  }
</style>
