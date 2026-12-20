<script lang="ts">
  import { palette } from "../lib/stores/palette.svelte";
  import { app } from "../lib/stores/app.svelte";
  import { sidebarGroups } from "./navigation";
  import { searchGlobal } from "../lib/api/home";
  import { errorText } from "../lib/api/errors";
  import { t } from "../lib/i18n";
  import type { RouteParams } from "../lib/routing/types";
  import { pushBackHandler } from "../lib/platform/back.svelte";
  import { ArrowDown, ArrowUp, CornerDownLeft, Search, X } from "lucide-svelte";

  interface Entry {
    id: string;
    kind: "hit" | "link" | "all";
    title: string;
    subtitle: string;
    group?: string;
    route: string;
    params: RouteParams;
  }

  interface Hit { kind: string; title: string; snippet: string; ref: string; route: string; params?: Record<string, unknown> }

  const links = sidebarGroups().flatMap((g) => g.items.map((it) => ({ name: it.name, labelKey: it.labelKey, groupKey: g.labelKey })));

  let hits = $state<{ group: string; list: Hit[] }[]>([]);
  let total = $state(0);
  let loading = $state(false);
  let error = $state("");
  let index = $state(0);
  let seq = 0;
  let timer: ReturnType<typeof setTimeout> | undefined;
  let inputEl = $state<HTMLInputElement | null>(null);

  const q = $derived(palette.query.trim());

  const entries = $derived.by<Entry[]>(() => {
    if (q.length < 2) {
      const needle = q.toLowerCase();
      return links
        .filter((l) => !needle || t(l.labelKey).toLowerCase().includes(needle))
        .map((l) => ({ id: `link:${l.name}`, kind: "link" as const, title: t(l.labelKey), subtitle: t(l.groupKey), route: l.name, params: {} }));
    }
    const out: Entry[] = [];
    for (const g of hits) {
      for (const h of g.list) {
        out.push({
          id: `${g.group}:${h.route}:${h.ref}`, kind: "hit", title: h.title, subtitle: h.snippet, group: g.group,
          route: h.route, params: (h.params ?? {}) as RouteParams,
        });
      }
    }
    if (out.length > 0) {
      out.push({ id: "all", kind: "all", title: t("search.allResults"), subtitle: t("search.total", { count: total }), route: "search", params: { q } });
    }
    return out;
  });

  $effect(() => {
    if (!palette.open) return;
    index = 0;
    const off = pushBackHandler(() => {
      palette.hide();
      return true;
    });
    const raf = requestAnimationFrame(() => inputEl?.focus());
    return () => {
      off();
      cancelAnimationFrame(raf);
    };
  });

  // Debounced global search whenever the query changes.
  $effect(() => {
    const query = q;
    error = "";
    if (timer) clearTimeout(timer);
    if (query.length < 2) {
      hits = [];
      total = 0;
      loading = false;
      return;
    }
    loading = true;
    const mine = ++seq;
    timer = setTimeout(() => {
      searchGlobal(query, 5)
        .then((res) => {
          if (mine !== seq) return;
          hits = (res?.groups ?? []).map((g: { label: string; hits: Hit[] }) => ({ group: g.label, list: g.hits ?? [] }));
          total = res?.total ?? 0;
        })
        .catch((e) => {
          if (mine !== seq) return;
          error = errorText(e);
          hits = [];
        })
        .finally(() => {
          if (mine === seq) loading = false;
        });
    }, 180);
  });

  $effect(() => {
    // Reset selection when the result list changes.
    const max = Math.max(0, entries.length - 1);
    if (index > max) index = max;
  });

  function activate(e?: Entry) {
    const item = e ?? entries[index];
    if (!item) return;
    if (item.kind === "all") {
      const query = q;
      palette.hide();
      app.navigate("search", { q: query });
      return;
    }
    palette.hide();
    app.navigate(item.route, item.params);
  }

  function onKey(e: KeyboardEvent) {
    if (!palette.open) return;
    if (e.key === "ArrowDown") {
      e.preventDefault();
      if (entries.length > 0) index = (index + 1) % entries.length;
    } else if (e.key === "ArrowUp") {
      e.preventDefault();
      if (entries.length > 0) index = (index - 1 + entries.length) % entries.length;
    } else if (e.key === "Enter") {
      e.preventDefault();
      activate();
    }
  }
</script>

<svelte:window onkeydown={onKey} />

{#if palette.open}
  <div class="cmdk-backdrop animate-fade" role="presentation" onclick={(e) => e.target === e.currentTarget && palette.hide()}>
    <div class="cmdk" role="dialog" aria-modal="true" aria-label={t("search.commandTitle")}>
      <div class="cmdk-input-row">
        <Search size={20} strokeWidth={1.75} class="cmdk-icon" />
        <input
          bind:this={inputEl}
          class="cmdk-input"
          type="text"
          bind:value={palette.query}
          placeholder={t("search.placeholder")}
          aria-label={t("search.commandTitle")}
          autocomplete="off"
          spellcheck="false"
        />
        <button type="button" class="icon-btn" aria-label={t("search.close")} onclick={() => palette.hide()}>
          <X size={18} strokeWidth={1.75} />
        </button>
      </div>

      <div class="cmdk-body">
        {#if q.length < 2}
          <div class="cmdk-hint">{t("search.recentHint")}</div>
          {#each entries as item, i (item.id)}
            <button type="button" class="cmdk-item {i === index ? 'sel' : ''}" onmouseenter={() => (index = i)} onclick={() => activate(item)}>
              <span class="cmdk-item-main">
                <span class="cmdk-item-title">{item.title}</span>
                <span class="cmdk-item-sub">{item.subtitle}</span>
              </span>
              <CornerDownLeft size={15} strokeWidth={1.75} />
            </button>
          {/each}
          {#if entries.length === 0}
            <div class="cmdk-empty">{t("search.noResults")}</div>
          {/if}
        {:else if loading && entries.length === 0}
          <div class="cmdk-empty">{t("search.loading")}</div>
        {:else if error}
          <div class="cmdk-empty">{error}</div>
        {:else if entries.length === 0}
          <div class="cmdk-empty">
            <strong>{t("search.noResults")}</strong>
            <span>{t("search.noResultsHint")}</span>
          </div>
        {:else}
          {#each entries as item, i (item.id)}
            {#if item.group && (i === 0 || entries[i - 1]?.group !== item.group)}
              <div class="cmdk-group">{item.group}</div>
            {/if}
            <button
              type="button"
              class="cmdk-item {i === index ? 'sel' : ''} {item.kind === 'all' ? 'all' : ''}"
              onmouseenter={() => (index = i)}
              onclick={() => activate(item)}
            >
              <span class="cmdk-item-main">
                <span class="cmdk-item-title">{item.title}</span>
                {#if item.subtitle}<span class="cmdk-item-sub">{item.subtitle}</span>{/if}
              </span>
              {#if item.kind === "all"}
                <CornerDownLeft size={15} strokeWidth={1.75} />
              {:else if item.group}
                <span class="cmdk-ref">{item.subtitle}</span>
              {/if}
            </button>
          {/each}
        {/if}
      </div>

      <div class="cmdk-foot">
        <span class="row"><span class="kbd"><ArrowUp size={12} strokeWidth={2} /></span><span class="kbd"><ArrowDown size={12} strokeWidth={2} /></span> {t("search.openHint")}</span>
        <span class="row"><span class="kbd">Esc</span> {t("common.close")}</span>
      </div>
    </div>
  </div>
{/if}

<style>
  .cmdk-backdrop {
    position: fixed;
    inset: 0;
    z-index: 90;
    display: flex;
    justify-content: center;
    align-items: flex-start;
    padding: 10vh 16px 16px;
    background: var(--overlay);
  }
  .cmdk {
    display: flex;
    flex-direction: column;
    width: min(100%, 620px);
    max-height: min(78dvh, 640px);
    background: var(--surface);
    border: 1px solid var(--border);
    border-radius: var(--radius-xl);
    box-shadow: var(--shadow-drawer);
    overflow: hidden;
    animation: slide-up var(--transition-med) both;
  }
  .cmdk-input-row {
    display: flex;
    align-items: center;
    gap: 10px;
    padding: 10px 10px 10px 16px;
    border-bottom: 1px solid var(--border);
    flex-shrink: 0;
  }
  :global(.cmdk-icon) {
    color: var(--primary);
    flex-shrink: 0;
  }
  .cmdk-input {
    flex: 1;
    min-width: 0;
    height: 40px;
    border: 0;
    background: transparent;
    font-size: var(--type-h3);
    outline: none;
  }
  .cmdk-input::placeholder {
    color: var(--text-muted);
    font-weight: 400;
  }
  .cmdk-body {
    flex: 1;
    overflow-y: auto;
    padding: 8px;
  }
  .cmdk-hint {
    padding: 4px 10px 8px;
    font-size: var(--type-caption);
    color: var(--text-muted);
  }
  .cmdk-group {
    padding: 10px 10px 4px;
    font-size: 11px;
    font-weight: 600;
    color: var(--text-muted);
    letter-spacing: 0.03em;
  }
  .cmdk-item {
    display: flex;
    align-items: center;
    gap: 12px;
    width: 100%;
    padding: 9px 10px;
    border: 0;
    border-radius: var(--radius-md);
    background: transparent;
    color: var(--text);
    text-align: start;
  }
  .cmdk-item :global(svg) {
    flex-shrink: 0;
    color: var(--text-muted);
  }
  .cmdk-item.sel {
    background: var(--primary-soft);
  }
  .cmdk-item.sel :global(svg) {
    color: var(--primary);
  }
  .cmdk-item.all {
    border-top: 1px dashed var(--border);
    border-radius: 0 0 var(--radius-md) var(--radius-md);
    margin-top: 4px;
    color: var(--primary);
    font-weight: 600;
  }
  .cmdk-item-main {
    display: flex;
    flex-direction: column;
    gap: 2px;
    flex: 1;
    min-width: 0;
  }
  .cmdk-item-title {
    font-size: var(--type-sm);
    font-weight: 600;
    line-height: 1.5;
  }
  .cmdk-item-sub {
    font-size: var(--type-caption);
    color: var(--text-muted);
    line-height: 1.6;
    display: -webkit-box;
    -webkit-line-clamp: 1;
    line-clamp: 1;
    -webkit-box-orient: vertical;
    overflow: hidden;
  }
  .cmdk-item.all .cmdk-item-sub {
    color: var(--text-muted);
  }
  .cmdk-ref {
    flex-shrink: 0;
    font-size: 11px;
    color: var(--text-muted);
    background: var(--surface-muted);
    border-radius: var(--radius-pill);
    padding: 2px 8px;
    max-width: 130px;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .cmdk-empty {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 4px;
    padding: 32px 16px;
    color: var(--text-muted);
    font-size: var(--type-sm);
    text-align: center;
  }
  .cmdk-empty strong {
    color: var(--text);
  }
  .cmdk-foot {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
    padding: 8px 14px;
    border-top: 1px solid var(--border);
    background: var(--surface-muted);
    font-size: 11px;
    color: var(--text-muted);
    flex-shrink: 0;
  }
  @media (max-width: 599px) {
    .cmdk-backdrop {
      padding: 12px;
      padding-top: calc(12px + env(safe-area-inset-top, 0px));
    }
    .cmdk {
      max-height: 84dvh;
    }
    .cmdk-foot {
      display: none;
    }
  }
</style>
