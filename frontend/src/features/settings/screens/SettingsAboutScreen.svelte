<script lang="ts">
  import { FolderOpen, Info, Layers, ScrollText, ShieldCheck } from "lucide-svelte";
  import { openDataFolder } from "../../../lib/api/app";
  import { errorText } from "../../../lib/api/errors";
  import { t } from "../../../lib/i18n";
  import { toBn } from "../../../lib/i18n/format";
  import { app } from "../../../lib/stores/app.svelte";
  import { notify } from "../../../lib/stores/notifications.svelte";
  import Button from "../../../lib/ui/forms/Button.svelte";
  import PageHeader from "../../../lib/ui/layout/PageHeader.svelte";
  import AppIconMark from "../../../lib/ui/text/AppIconMark.svelte";
  import GeometricDivider from "../../../lib/ui/text/GeometricDivider.svelte";

  const status = $derived(app.status);

  function osLabel(os: string): string {
    const v = (os || "").toLowerCase();
    if (v.includes("win")) return t("settings.osWindows");
    if (v.includes("linux")) return t("settings.osLinux");
    if (v.includes("android")) return t("settings.osAndroid");
    return t("settings.osWeb");
  }

  async function openFolder(): Promise<void> {
    try {
      await openDataFolder();
    } catch (e) {
      notify.toast(errorText(e), "danger");
    }
  }
</script>

<div class="page-narrow">
  <PageHeader title={t("nav.titleAbout")} subtitle={t("settings.about")} back={true} onback={() => app.goBack()} />

  <div class="stack-lg">
    <section class="card about-hero">
      <AppIconMark size={68} />
      <div class="about-name">{status?.appNameBn || t("common.appName")}</div>
      <span class="badge badge-primary">{t("settings.aboutVersionLine", { version: toBn(status?.version ?? "0.1.0") })}</span>
      <p class="about-text">{t("settings.aboutText")}</p>
      <GeometricDivider />
      <p class="hint" style="margin:0">{t("settings.privacyNote")}</p>
    </section>

    {#if status}
      <section class="card stack">
        <div class="row" style="gap:8px">
          <span class="icon-box"><Info size={18} strokeWidth={1.75} /></span>
          <h2 class="section-title" style="margin:0">{t("settings.systemInfo")}</h2>
        </div>
        <dl class="info-list">
          <div class="info-row">
            <dt>{t("settings.version")}</dt>
            <dd class="tabular">{toBn(status.version)}</dd>
          </div>
          <div class="info-row">
            <dt>{t("settings.platform")}</dt>
            <dd>{osLabel(status.os)} · <span dir="ltr">{status.appId}</span></dd>
          </div>
          <div class="info-row">
            <dt>{t("settings.schema")}</dt>
            <dd class="tabular">{toBn(status.schemaVersion)}</dd>
          </div>
          <div class="info-row">
            <dt>{t("settings.ftsSearch")}</dt>
            <dd>
              {#if status.ftsSearch}
                <span class="badge badge-primary">{t("common.enabled")}</span>
              {:else}
                <span class="badge">{t("common.disabled")}</span>
              {/if}
            </dd>
          </div>
          <div class="info-row">
            <dt>{t("settings.dataDir")}</dt>
            <dd class="dir-value" dir="ltr">{status.dataDir}</dd>
          </div>
        </dl>
        {#if app.platform.openFolder}
          <div class="row-wrap" style="gap:8px">
            <Button variant="secondary" size="sm" onclick={() => void openFolder()}>
              <FolderOpen size={15} strokeWidth={1.75} />{t("settings.openDataFolder")}
            </Button>
          </div>
        {/if}
      </section>

      <section class="card stack">
        <div class="row" style="gap:8px">
          <span class="icon-box"><Layers size={18} strokeWidth={1.75} /></span>
          <h2 class="section-title" style="margin:0">{t("settings.enabledModules")}</h2>
        </div>
        <div class="row-wrap" style="gap:6px">
          {#each status.features as f (f)}
            <span class="chip" dir="ltr">{f}</span>
          {/each}
          {#if status.features.length === 0}<span class="hint">{t("common.noData")}</span>{/if}
        </div>
        <h3 class="section-label" style="margin:6px 0 0">{t("settings.packsInstalled")}</h3>
        <div class="row-wrap" style="gap:6px">
          {#each status.packs as p (p)}
            <span class="chip"><ShieldCheck size={13} strokeWidth={1.75} /><span dir="ltr">{p}</span></span>
          {/each}
          {#if status.packs.length === 0}<span class="hint">{t("common.noData")}</span>{/if}
        </div>
      </section>
    {/if}

    <section class="card stack">
      <div class="row" style="gap:8px">
        <span class="icon-box"><ScrollText size={18} strokeWidth={1.75} /></span>
        <h2 class="section-title" style="margin:0">{t("settings.licensesTitle")}</h2>
      </div>
      <p class="license-line">{t("settings.licenseFonts")}</p>
      <p class="license-line">{t("settings.licenseContent")}</p>
      <p class="hint" style="margin:0" dir="ltr">Baloo Da 2 · Noto Naskh Arabic · Lucide Icons (ISC)</p>
    </section>
  </div>
</div>

<style>
  .about-hero {
    display: flex;
    flex-direction: column;
    align-items: center;
    text-align: center;
    gap: 8px;
    padding: 24px 20px;
  }
  .about-name {
    font-size: var(--type-h1);
    font-weight: 700;
    line-height: 1.5;
    color: var(--text);
  }
  .about-text {
    margin: 6px 0 0;
    max-width: 460px;
    font-size: var(--type-sm);
    line-height: 1.9;
    color: var(--text-muted);
  }
  .about-hero :global(.geo-divider) {
    width: 100%;
    margin: 8px 0;
  }
  .info-list {
    margin: 0;
    display: flex;
    flex-direction: column;
  }
  .info-row {
    display: flex;
    align-items: baseline;
    justify-content: space-between;
    gap: 14px;
    padding: 9px 0;
    border-bottom: 1px solid var(--border);
    flex-wrap: wrap;
  }
  .info-row:last-child {
    border-bottom: 0;
  }
  .info-row dt {
    font-size: var(--type-sm);
    color: var(--text-muted);
    flex-shrink: 0;
  }
  .info-row dd {
    margin: 0;
    font-size: var(--type-sm);
    font-weight: 600;
    color: var(--text);
    text-align: end;
    min-width: 0;
  }
  .dir-value {
    overflow-wrap: anywhere;
    font-weight: 500 !important;
    font-size: 12px !important;
  }
  .license-line {
    margin: 0;
    font-size: var(--type-sm);
    line-height: 1.85;
    color: var(--text);
  }
</style>
