<script lang="ts">
  import { onMount } from "svelte";
  import { MapPin, Save, TriangleAlert } from "lucide-svelte";
  import {
    getPrayerSettings, listCities, methodList, setLocationCity, setManualLocation,
    setMethod, setPrayerAdjustments, setPrayerReminders,
  } from "../../../lib/api/prayer";
  import { errorText } from "../../../lib/api/errors";
  import { t } from "../../../lib/i18n";
  import { toBn } from "../../../lib/i18n/format";
  import { app } from "../../../lib/stores/app.svelte";
  import { notify } from "../../../lib/stores/notifications.svelte";
  import Button from "../../../lib/ui/forms/Button.svelte";
  import SearchInput from "../../../lib/ui/forms/SearchInput.svelte";
  import Stepper from "../../../lib/ui/forms/Stepper.svelte";
  import Switch from "../../../lib/ui/forms/Switch.svelte";
  import PageHeader from "../../../lib/ui/layout/PageHeader.svelte";
  import Skeleton from "../../../lib/ui/layout/Skeleton.svelte";
  import type { City, Method, PrayerSettings, ReminderSetting } from "../types";

  const ADJ_KEYS = ["imsak", "fajr", "sunrise", "dhuhr", "asr", "maghrib", "isha", "midnight"];
  const REMINDER_KEYS = ["fajr", "dhuhr", "asr", "maghrib", "isha"];
  const HIGHLAT: { id: string; key: string }[] = [
    { id: "none", key: "prayer.highLatNone" },
    { id: "middle_of_night", key: "prayer.highLatMiddle" },
    { id: "one_seventh", key: "prayer.highLatSeventh" },
    { id: "angle_based", key: "prayer.highLatAngle" },
  ];

  let settings = $state<PrayerSettings | null>(null);
  let methods = $state<Method[]>([]);
  let loading = $state(true);
  let error = $state("");
  let cityQuery = $state("");
  let cities = $state<City[]>([]);
  let busy = $state("");

  let manualName = $state("");
  let manualLat = $state("");
  let manualLon = $state("");

  let adj = $state<Record<string, number>>({});
  let reminders = $state<Record<string, ReminderSetting>>({});

  async function load(): Promise<void> {
    loading = true;
    error = "";
    try {
      const [st, ms] = await Promise.all([getPrayerSettings(), methodList()]);
      settings = st as PrayerSettings;
      methods = ms as Method[];
      adj = { ...settings.adjustments };
      reminders = JSON.parse(JSON.stringify(settings.reminders ?? {})) as Record<string, ReminderSetting>;
      manualName = settings.nameBn;
      manualLat = String(settings.lat);
      manualLon = String(settings.lon);
    } catch (e) {
      error = errorText(e);
    } finally {
      loading = false;
    }
  }

  let cityTimer: ReturnType<typeof setTimeout> | undefined;
  $effect(() => {
    const q = cityQuery;
    if (cityTimer) clearTimeout(cityTimer);
    cityTimer = setTimeout(() => {
      void listCities(q).then((list) => { cities = list as City[]; }).catch(() => undefined);
    }, 250);
  });

  onMount(() => {
    void load();
    return () => { if (cityTimer) clearTimeout(cityTimer); };
  });

  function apply(st: unknown): void {
    settings = st as PrayerSettings;
    adj = { ...settings.adjustments };
    reminders = JSON.parse(JSON.stringify(settings.reminders ?? {})) as Record<string, ReminderSetting>;
  }

  async function run(kind: string, fn: () => Promise<unknown>): Promise<void> {
    busy = kind;
    try {
      apply(await fn());
      notify.toast(t("common.saved"), "success");
    } catch (e) {
      notify.toast(errorText(e), "danger");
    } finally {
      busy = "";
    }
  }

  function saveCity(id: string): void {
    void run("city", () => setLocationCity(id));
  }

  function saveManual(): void {
    const lat = Number(manualLat);
    const lon = Number(manualLon);
    if (!Number.isFinite(lat) || !Number.isFinite(lon) || lat < -90 || lat > 90 || lon < -180 || lon > 180) {
      notify.toast(t("errors.validation"), "danger");
      return;
    }
    void run("manual", () => setManualLocation(manualName.trim() || t("prayer.manualLocation"), lat, lon, settings?.timezone || "Asia/Dhaka"));
  }

  function pickMethod(id: string): void {
    const m = methods.find((x) => x.id === id);
    if (!m || !settings) return;
    void run("method", () => setMethod(m.id, settings?.madhab || m.madhab, settings?.highLat || "angle_based", m.fajrAngle, m.ishaAngle, m.ishaMinutes || null));
  }

  function pickMadhab(v: string): void {
    if (!settings) return;
    void run("method", () => setMethod(settings!.method, v, settings!.highLat, settings!.fajrAngle, settings!.ishaAngle, settings!.ishaMinutes || null));
  }

  function pickHighLat(v: string): void {
    if (!settings) return;
    void run("method", () => setMethod(settings!.method, settings!.madhab, v, settings!.fajrAngle, settings!.ishaAngle, settings!.ishaMinutes || null));
  }

  function setAdj(key: string, value: number): void {
    adj = { ...adj, [key]: value };
  }

  function setRem(key: string, patch: Partial<ReminderSetting>): void {
    reminders = { ...reminders, [key]: { enabled: reminders[key]?.enabled ?? false, offsetMin: reminders[key]?.offsetMin ?? 10, ...patch } };
  }
</script>

<div class="page">
  <PageHeader title={t("prayer.settings")} subtitle={t("prayer.location")} back={true} onback={() => app.goBack()} />

  {#if loading && !settings}
    <div class="stack">
      <div class="card"><Skeleton lines={5} /></div>
      <div class="card"><Skeleton lines={6} /></div>
    </div>
  {:else if error && !settings}
    <div class="card empty">
      <TriangleAlert size={26} strokeWidth={1.75} />
      <p class="empty-title">{error}</p>
      <Button variant="secondary" onclick={() => void load()}>{t("common.retry")}</Button>
    </div>
  {:else if settings}
    <div class="settings-grid">
      <section class="card stack">
        <div class="row-between">
          <h2 class="section-title" style="margin:0">{t("prayer.locationSettings")}</h2>
          <span class="chip"><MapPin size={13} strokeWidth={1.75} />{settings.nameBn}</span>
        </div>
        <p class="hint" style="margin:0">{t("prayer.cityLabel")}: <strong>{settings.nameBn}</strong> ({toBn(settings.lat.toFixed(3))}, {toBn(settings.lon.toFixed(3))})</p>
        <SearchInput bind:value={cityQuery} placeholder={t("prayer.searchCity")} ariaLabel={t("prayer.searchCity")} />
        <div class="city-list">
          {#if cities.length === 0}<p class="hint">{t("prayer.noCities")}</p>{/if}
          {#each cities.slice(0, 12) as c (c.id)}
            <button type="button" class="list-row city-row {settings.locationId === c.id ? 'on' : ''}" disabled={busy === "city"} onclick={() => saveCity(c.id)}>
              <span class="city-name">{c.nameBn}</span>
              <span class="hint">{c.countryBn}</span>
            </button>
          {/each}
        </div>
        <details class="manual-box">
          <summary>{t("prayer.manualLocation")}</summary>
          <div class="stack" style="margin-top:10px">
            <div class="field">
              <label class="label" for="manual-name">{t("prayer.cityLabel")}</label>
              <input id="manual-name" class="input" type="text" bind:value={manualName} />
            </div>
            <div class="grid-2">
              <div class="field">
                <label class="label" for="manual-lat">{t("prayer.lat")}</label>
                <input id="manual-lat" class="input" type="number" step="0.0001" bind:value={manualLat} />
              </div>
              <div class="field">
                <label class="label" for="manual-lon">{t("prayer.lon")}</label>
                <input id="manual-lon" class="input" type="number" step="0.0001" bind:value={manualLon} />
              </div>
            </div>
            <Button variant="secondary" onclick={saveManual}>
              <Save size={16} strokeWidth={1.75} />{t("prayer.saveLocation")}
            </Button>
          </div>
        </details>
      </section>

      <section class="card stack">
        <h2 class="section-title" style="margin:0">{t("prayer.methodSettings")}</h2>
        <div class="field">
          <label class="label" for="p-method">{t("prayer.method")}</label>
          <select id="p-method" class="select" value={settings.method} onchange={(e) => pickMethod((e.currentTarget as HTMLSelectElement).value)}>
            {#each methods as m (m.id)}<option value={m.id}>{m.nameBn}</option>{/each}
          </select>
        </div>
        <div class="grid-2">
          <div class="field">
            <label class="label" for="p-madhab">{t("prayer.madhab")}</label>
            <select id="p-madhab" class="select" value={settings.madhab} onchange={(e) => pickMadhab((e.currentTarget as HTMLSelectElement).value)}>
              <option value="hanafi">{t("prayer.madhabHanafi")}</option>
              <option value="shafi">{t("prayer.madhabShafi")}</option>
            </select>
          </div>
          <div class="field">
            <label class="label" for="p-highlat">{t("prayer.highLat")}</label>
            <select id="p-highlat" class="select" value={settings.highLat} onchange={(e) => pickHighLat((e.currentTarget as HTMLSelectElement).value)}>
              {#each HIGHLAT as h (h.id)}<option value={h.id}>{t(h.key)}</option>{/each}
            </select>
          </div>
        </div>

        <h2 class="section-title" style="margin:6px 0 0">{t("prayer.adjustments")}</h2>
        <p class="hint" style="margin:0">{t("prayer.adjustmentsHint")}</p>
        <div class="adj-grid">
          {#each ADJ_KEYS as key (key)}
            <div class="adj-row">
              <span class="label" style="margin:0">{t(`prayer.${key}`)}</span>
              <Stepper value={adj[key] ?? 0} min={-30} max={30} step={1} suffix={t("common.minute")} onchange={(v) => setAdj(key, v)} />
            </div>
          {/each}
        </div>
        <Button variant="secondary" disabled={busy === "adj"} onclick={() => void run("adj", () => setPrayerAdjustments(adj))}>
          <Save size={16} strokeWidth={1.75} />{t("prayer.saveAdjustments")}
        </Button>
      </section>

      <section class="card stack">
        <h2 class="section-title" style="margin:0">{t("prayer.reminders")}</h2>
        <div class="rem-list">
          {#each REMINDER_KEYS as key (key)}
            <div class="rem-row">
              <div class="rem-head">
                <Switch checked={reminders[key]?.enabled ?? false} label={t(`prayer.${key}`)} onchange={(v) => setRem(key, { enabled: v })} />
                <span class="rem-name">{t(`prayer.${key}`)}</span>
              </div>
              <Stepper value={reminders[key]?.offsetMin ?? 10} min={0} max={60} step={5} suffix={t("prayer.minutesBefore")} onchange={(v) => setRem(key, { offsetMin: v })} />
            </div>
          {/each}
        </div>
        <Button variant="primary" disabled={busy === "rem"} onclick={() => void run("rem", () => setPrayerReminders(reminders))}>
          <Save size={16} strokeWidth={1.75} />{t("common.save")}
        </Button>
      </section>
    </div>
  {/if}
</div>

<style>
  .settings-grid {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(300px, 1fr));
    gap: 16px;
    align-items: start;
  }
  .city-list {
    display: flex;
    flex-direction: column;
    gap: 4px;
    max-height: 250px;
    overflow-y: auto;
  }
  .city-row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
    width: 100%;
    padding: 9px 11px;
    text-align: start;
    color: var(--text);
  }
  .city-row.on {
    border-color: var(--primary);
    background: var(--primary-soft);
  }
  .city-name {
    font-size: var(--type-sm);
    font-weight: 600;
  }
  .manual-box summary {
    cursor: pointer;
    font-size: var(--type-sm);
    font-weight: 600;
    color: var(--primary);
  }
  .adj-grid {
    display: flex;
    flex-direction: column;
    gap: 8px;
  }
  .adj-row,
  .rem-row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 10px;
    flex-wrap: wrap;
    padding: 8px 10px;
    border-radius: var(--radius-md);
    background: var(--surface-muted);
  }
  .rem-list {
    display: flex;
    flex-direction: column;
    gap: 8px;
  }
  .rem-head {
    display: flex;
    align-items: center;
    gap: 8px;
  }
  .rem-name {
    font-size: var(--type-sm);
    font-weight: 600;
  }
</style>
