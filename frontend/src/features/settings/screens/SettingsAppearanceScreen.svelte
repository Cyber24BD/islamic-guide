<script lang="ts">
  import { Check, Monitor, Moon, Palette, Sun } from "lucide-svelte";
  import { errorText } from "../../../lib/api/errors";
  import { t } from "../../../lib/i18n";
  import { app } from "../../../lib/stores/app.svelte";
  import { notify } from "../../../lib/stores/notifications.svelte";
  import { theme, type ThemeMode } from "../../../lib/stores/theme.svelte";
  import PageHeader from "../../../lib/ui/layout/PageHeader.svelte";

  const options: { id: ThemeMode; labelKey: string; descKey: string; icon: typeof Sun }[] = [
    { id: "system", labelKey: "settings.themeSystem", descKey: "settings.themeSystemDesc", icon: Monitor },
    { id: "light", labelKey: "settings.themeLight", descKey: "settings.themeLightDesc", icon: Sun },
    { id: "dark", labelKey: "settings.themeDark", descKey: "settings.themeDarkDesc", icon: Moon },
  ];

  let saving = $state("");

  async function choose(mode: ThemeMode): Promise<void> {
    if (mode === theme.mode || saving) return;
    saving = mode;
    try {
      await app.saveSetting("theme", mode);
      notify.toast(t("common.saved"), "success");
    } catch (e) {
      notify.toast(errorText(e), "danger");
      theme.set(app.setting("theme", "system"));
    } finally {
      saving = "";
    }
  }
</script>

<div class="page">
  <PageHeader title={t("nav.titleAppearance")} subtitle={t("settings.appearance")} back={true} onback={() => app.goBack()} />

  <div class="stack-lg">
    <section>
      <h2 class="section-label">{t("settings.selectTheme")}</h2>
      <div class="theme-grid" role="radiogroup" aria-label={t("settings.selectTheme")}>
        {#each options as opt (opt.id)}
          <button
            type="button"
            role="radio"
            aria-checked={theme.mode === opt.id}
            class="card card-hover theme-opt {theme.mode === opt.id ? 'on' : ''}"
            disabled={saving !== ""}
            onclick={() => void choose(opt.id)}
          >
            <div class="theme-swatch {opt.id}" aria-hidden="true">
              {#if opt.id === "system"}
                <span class="sw-half sw-light"></span>
                <span class="sw-half sw-dark"></span>
              {:else}
                <span class="sw-bar sw-head"></span>
                <span class="sw-bar sw-line"></span>
                <span class="sw-bar sw-line short"></span>
              {/if}
            </div>
            <div class="theme-info">
              <span class="theme-title">
                <opt.icon size={17} strokeWidth={1.75} />
                {t(opt.labelKey)}
                {#if theme.mode === opt.id}<span class="check-dot"><Check size={13} strokeWidth={2.4} /></span>{/if}
              </span>
              <span class="hint">{t(opt.descKey)}</span>
            </div>
          </button>
        {/each}
      </div>
      <p class="hint" style="margin:8px 2px 0">{t("settings.themeHint")}</p>
    </section>

    <section>
      <h2 class="section-label">{t("settings.appearancePreview")}</h2>
      <div class="card preview-card">
        <div class="row-between">
          <span class="row" style="gap:8px">
            <span class="icon-box"><Palette size={18} strokeWidth={1.75} /></span>
            <strong>{t("common.appName")}</strong>
          </span>
          <span class="badge badge-primary">{t("settings.currentTheme")}: {t(theme.resolved === "dark" ? "settings.themeDark" : "settings.themeLight")}</span>
        </div>
        <p class="preview-text">{t("settings.previewText")}</p>
        <div class="row-wrap" style="gap:8px">
          <span class="btn btn-primary btn-sm" aria-hidden="true">{t("common.save")}</span>
          <span class="btn btn-secondary btn-sm" aria-hidden="true">{t("common.cancel")}</span>
          <span class="chip"><Check size={13} strokeWidth={2} />{t("settings.languageBn")}</span>
          <span class="badge badge-accent">{t("settings.previewText")}</span>
        </div>
        <div class="swatches" aria-hidden="true">
          <span class="swatch s-bg"></span>
          <span class="swatch s-surface"></span>
          <span class="swatch s-primary"></span>
          <span class="swatch s-accent"></span>
          <span class="swatch s-text"></span>
        </div>
      </div>
    </section>
  </div>
</div>

<style>
  .theme-grid {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(220px, 1fr));
    gap: 12px;
  }
  .theme-opt {
    display: flex;
    flex-direction: column;
    gap: 11px;
    padding: 12px;
    text-align: start;
    color: var(--text);
    align-items: stretch;
  }
  .theme-opt.on {
    border-color: var(--primary);
    box-shadow: 0 0 0 2px var(--primary-soft);
  }
  .theme-swatch {
    position: relative;
    height: 86px;
    border-radius: var(--radius-md);
    border: 1px solid var(--border);
    overflow: hidden;
    display: flex;
    flex-direction: column;
    justify-content: center;
    gap: 7px;
    padding: 12px;
  }
  .theme-swatch.light {
    background: var(--preview-light-bg);
  }
  .theme-swatch.dark {
    background: var(--preview-dark-bg);
  }
  .theme-swatch.system {
    flex-direction: row;
    padding: 0;
    gap: 0;
  }
  .sw-half {
    flex: 1;
    height: 100%;
  }
  .sw-light {
    background: var(--preview-light-bg);
  }
  .sw-dark {
    background: var(--preview-dark-bg);
  }
  .sw-bar {
    height: 8px;
    border-radius: var(--radius-pill);
  }
  .light .sw-bar {
    background: var(--preview-light-line);
  }
  .dark .sw-bar {
    background: var(--preview-dark-line);
  }
  .sw-head {
    width: 42%;
    height: 12px;
  }
  .sw-head.light,
  .light .sw-head {
    background: var(--preview-light-primary);
  }
  .dark .sw-head {
    background: var(--preview-dark-primary);
  }
  .sw-line {
    width: 86%;
  }
  .sw-line.short {
    width: 58%;
  }
  .theme-info {
    display: flex;
    flex-direction: column;
    gap: 3px;
  }
  .theme-title {
    display: flex;
    align-items: center;
    gap: 6px;
    font-size: var(--type-body);
    font-weight: 600;
  }
  .check-dot {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 20px;
    height: 20px;
    border-radius: 50%;
    background: var(--primary);
    color: var(--primary-foreground);
    margin-inline-start: auto;
  }
  .preview-card {
    display: flex;
    flex-direction: column;
    gap: 12px;
  }
  .preview-text {
    margin: 0;
    font-size: var(--type-h3);
    line-height: 1.8;
    color: var(--text);
  }
  .swatches {
    display: flex;
    gap: 6px;
    padding-top: 4px;
  }
  .swatch {
    width: 28px;
    height: 28px;
    border-radius: 8px;
    border: 1px solid var(--border);
  }
  .s-bg {
    background: var(--bg);
  }
  .s-surface {
    background: var(--surface);
  }
  .s-primary {
    background: var(--primary);
  }
  .s-accent {
    background: var(--accent);
  }
  .s-text {
    background: var(--text);
  }
</style>
