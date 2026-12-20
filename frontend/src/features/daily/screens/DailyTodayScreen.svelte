<script lang="ts">
  import { onMount } from "svelte";
  import { Archive, BellRing } from "lucide-svelte";
  import {
    dailyMarkRead, dailyNext, dailyReminderSettings, dailyToday, dailyToggleSaved, setDailyReminderSettings,
  } from "../../../lib/api/daily";
  import { errorText } from "../../../lib/api/errors";
  import { t } from "../../../lib/i18n";
  import { app } from "../../../lib/stores/app.svelte";
  import { notify } from "../../../lib/stores/notifications.svelte";
  import Button from "../../../lib/ui/forms/Button.svelte";
  import Switch from "../../../lib/ui/forms/Switch.svelte";
  import PageHeader from "../../../lib/ui/layout/PageHeader.svelte";
  import DailyCards from "../components/DailyCards.svelte";
  import type { DailyCard, DailyReminder } from "../types";

  let card = $state<DailyCard | null>(null);
  let loading = $state(true);
  let error = $state("");
  let busyKind = $state("");
  let reminder = $state<DailyReminder>({ enabled: true, time: "08:00" });
  let savingReminder = $state(false);

  async function load(): Promise<void> {
    loading = true;
    error = "";
    try {
      const [c, r] = await Promise.all([dailyToday(), dailyReminderSettings()]);
      card = c as DailyCard;
      reminder = r as DailyReminder;
    } catch (e) {
      error = errorText(e);
    } finally {
      loading = false;
    }
  }

  onMount(() => { void load(); });

  async function read(kind: "ayah" | "hadith"): Promise<void> {
    if (!card || busyKind) return;
    busyKind = `${kind}-read`;
    try {
      card = (await dailyMarkRead(card.date, kind)) as DailyCard;
    } catch (e) {
      notify.toast(errorText(e), "danger");
    } finally {
      busyKind = "";
    }
  }

  async function next(kind: "ayah" | "hadith"): Promise<void> {
    if (!card || busyKind) return;
    busyKind = `${kind}-next`;
    try {
      card = (await dailyNext(card.date, kind)) as DailyCard;
    } catch (e) {
      notify.toast(errorText(e), "danger");
    } finally {
      busyKind = "";
    }
  }

  async function toggleSaved(kind: "ayah" | "hadith"): Promise<void> {
    if (!card || busyKind) return;
    busyKind = `${kind}-save`;
    try {
      card = (await dailyToggleSaved(card.date, kind)) as DailyCard;
      notify.toast(t("daily.savedCard"), "success");
    } catch (e) {
      notify.toast(errorText(e), "danger");
    } finally {
      busyKind = "";
    }
  }

  function open(kind: "ayah" | "hadith"): void {
    if (!card) return;
    if (kind === "ayah") app.navigate("quran.surah", { surah: card.ayah.surah, ayah: card.ayah.ayah });
    else app.navigate("hadith.reader", { collectionId: card.hadith.collectionId, number: card.hadith.hadithNumber });
  }

  async function saveReminder(): Promise<void> {
    savingReminder = true;
    try {
      reminder = (await setDailyReminderSettings({ enabled: reminder.enabled, time: reminder.time || "08:00" })) as DailyReminder;
      notify.toast(t("common.saved"), "success");
    } catch (e) {
      notify.toast(errorText(e), "danger");
    } finally {
      savingReminder = false;
    }
  }
</script>

<div class="page narrow">
  <PageHeader title={t("nav.daily")} subtitle={t("daily.today")}>
    {#snippet actions()}
      <Button variant="secondary" size="sm" onclick={() => app.navigate("daily.archive")}>
        <Archive size={15} strokeWidth={1.75} />{t("daily.archive")}
      </Button>
    {/snippet}
  </PageHeader>

  <div class="stack-lg">
    {#if card?.bothRead}
      <div class="card done-banner">
        <span class="badge badge-primary">{t("daily.bothRead")}</span>
      </div>
    {/if}

    <DailyCards {card} {loading} {error} {busyKind} onretry={() => void load()} onread={(k) => void read(k)} onsaved={(k) => void toggleSaved(k)} onopen={open} onnext={(k) => void next(k)} />

    <section class="card rem-card">
      <div class="row-between">
        <div class="row" style="gap:10px">
          <span class="icon-box"><BellRing size={18} strokeWidth={1.75} /></span>
          <div>
            <h2 class="rem-title">{t("daily.reminder")}</h2>
            <p class="hint" style="margin:0">{t("daily.enableReminder")}</p>
          </div>
        </div>
        <Switch checked={reminder.enabled} label={t("daily.enableReminder")} onchange={(v) => (reminder.enabled = v)} />
      </div>
      <div class="row-between rem-time">
        <label class="label" for="dr-time" style="margin:0">{t("daily.reminderTime")}</label>
        <input id="dr-time" class="input time-input" type="time" bind:value={reminder.time} disabled={!reminder.enabled} />
      </div>
      <div class="row" style="justify-content:flex-end">
        <Button variant="primary" size="sm" disabled={savingReminder} onclick={() => void saveReminder()}>{t("common.save")}</Button>
      </div>
    </section>
  </div>
</div>

<style>
  .narrow {
    max-width: 800px;
  }
  .done-banner {
    display: flex;
    justify-content: center;
    padding: 10px;
  }
  .rem-card {
    display: flex;
    flex-direction: column;
    gap: 12px;
  }
  .rem-title {
    margin: 0;
    font-size: var(--type-body);
    font-weight: 700;
  }
  .rem-time {
    padding-top: 10px;
    border-top: 1px solid var(--border);
    gap: 10px;
  }
  .time-input {
    width: 140px;
    max-width: 50%;
  }
</style>
