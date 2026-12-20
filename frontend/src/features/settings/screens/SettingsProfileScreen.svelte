<script lang="ts">
  import { onMount } from "svelte";
  import { CalendarDays, Clock, Save, User } from "lucide-svelte";
  import { hijriAdjustment, hijriToday, setHijriAdjustment } from "../../../lib/api/calendar";
  import { errorText } from "../../../lib/api/errors";
  import { t } from "../../../lib/i18n";
  import { app } from "../../../lib/stores/app.svelte";
  import { notify } from "../../../lib/stores/notifications.svelte";
  import Button from "../../../lib/ui/forms/Button.svelte";
  import Stepper from "../../../lib/ui/forms/Stepper.svelte";
  import PageHeader from "../../../lib/ui/layout/PageHeader.svelte";

  const TIMEZONES: { id: string; key: string }[] = [
    { id: "Asia/Dhaka", key: "settings.tzDhaka" },
    { id: "Asia/Kolkata", key: "settings.tzKolkata" },
    { id: "Asia/Karachi", key: "settings.tzKarachi" },
    { id: "Asia/Riyadh", key: "settings.tzRiyadh" },
    { id: "Asia/Dubai", key: "settings.tzDubai" },
    { id: "Asia/Kuala_Lumpur", key: "settings.tzKualaLumpur" },
    { id: "Asia/Jakarta", key: "settings.tzJakarta" },
    { id: "Europe/London", key: "settings.tzLondon" },
    { id: "America/New_York", key: "settings.tzNewYork" },
    { id: "UTC", key: "settings.tzUtc" },
  ];

  let name = $state("");
  let timezone = $state("Asia/Dhaka");
  let adj = $state(0);
  let hijriText = $state("");
  let busy = $state("");

  onMount(() => {
    name = app.setting("profile_name", "");
    const tz = app.setting("timezone", "Asia/Dhaka");
    timezone = TIMEZONES.some((z) => z.id === tz) ? tz : "Asia/Dhaka";
    void loadHijri();
  });

  async function loadHijri(): Promise<void> {
    try {
      const [days, today] = await Promise.all([hijriAdjustment(), hijriToday()]);
      adj = Number(days) || 0;
      hijriText = today?.formatted ?? "";
    } catch {
      /* keep defaults */
    }
  }

  async function saveName(): Promise<void> {
    busy = "name";
    try {
      await app.saveSetting("profile_name", name.trim());
      notify.toast(t("settings.profileSaved"), "success");
    } catch (e) {
      notify.toast(errorText(e), "danger");
    } finally {
      busy = "";
    }
  }

  async function saveTz(): Promise<void> {
    busy = "tz";
    try {
      await app.saveSetting("timezone", timezone);
      notify.toast(t("common.saved"), "success");
    } catch (e) {
      notify.toast(errorText(e), "danger");
    } finally {
      busy = "";
    }
  }

  async function saveAdj(): Promise<void> {
    busy = "adj";
    try {
      await setHijriAdjustment(adj);
      await app.refresh();
      await loadHijri();
      notify.toast(t("common.saved"), "success");
    } catch (e) {
      notify.toast(errorText(e), "danger");
    } finally {
      busy = "";
    }
  }
</script>

<div class="page">
  <PageHeader title={t("nav.titleProfile")} subtitle={t("settings.profile")} back={true} onback={() => app.goBack()} />

  <div class="stack-lg">
    <section class="card stack">
      <div class="row" style="gap:8px">
        <span class="icon-box"><User size={18} strokeWidth={1.75} /></span>
        <h2 class="section-title" style="margin:0">{t("settings.profileName")}</h2>
      </div>
      <div class="field">
        <label class="label" for="pf-name">{t("settings.profileName")}</label>
        <input id="pf-name" class="input" type="text" bind:value={name} placeholder={t("settings.profileNamePlaceholder")} maxlength="60" />
        <p class="hint">{t("settings.profileHint")}</p>
      </div>
      <div>
        <Button variant="primary" size="sm" disabled={busy === "name"} onclick={() => void saveName()}>
          <Save size={15} strokeWidth={1.75} />{t("settings.saveProfile")}
        </Button>
      </div>
    </section>

    <section class="card stack">
      <div class="row" style="gap:8px">
        <span class="icon-box"><Clock size={18} strokeWidth={1.75} /></span>
        <h2 class="section-title" style="margin:0">{t("settings.timezone")}</h2>
      </div>
      <div class="field">
        <label class="label" for="pf-tz">{t("settings.timezoneLabel")}</label>
        <select id="pf-tz" class="select" bind:value={timezone}>
          {#each TIMEZONES as z (z.id)}
            <option value={z.id}>{t(z.key)} — {z.id}</option>
          {/each}
        </select>
        <p class="hint">{t("settings.timezoneHint")}</p>
      </div>
      <div>
        <Button variant="primary" size="sm" disabled={busy === "tz"} onclick={() => void saveTz()}>
          <Save size={15} strokeWidth={1.75} />{t("common.save")}
        </Button>
      </div>
    </section>

    <section class="card stack">
      <div class="row-between">
        <div class="row" style="gap:8px">
          <span class="icon-box"><CalendarDays size={18} strokeWidth={1.75} /></span>
          <h2 class="section-title" style="margin:0">{t("settings.hijriAdjustment")}</h2>
        </div>
        {#if hijriText}<span class="badge badge-accent">{hijriText}</span>{/if}
      </div>
      <p class="hint" style="margin:0">{t("settings.hijriHint")}</p>
      <div class="adj-row">
        <Stepper value={adj} min={-2} max={2} step={1} suffix={t("common.day")} onchange={(v) => (adj = v)} />
        <span class="hint">{adj === 0 ? t("settings.hijriZero") : adj < 0 ? t("settings.hijriMinus") : t("settings.hijriPlus")}</span>
      </div>
      <div>
        <Button variant="primary" size="sm" disabled={busy === "adj"} onclick={() => void saveAdj()}>
          <Save size={15} strokeWidth={1.75} />{t("common.save")}
        </Button>
      </div>
    </section>
  </div>
</div>

<style>
  .adj-row {
    display: flex;
    align-items: center;
    gap: 12px;
    flex-wrap: wrap;
  }
</style>
