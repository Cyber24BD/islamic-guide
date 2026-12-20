<script lang="ts">
  import { onMount } from "svelte";
  import { ChevronLeft, ChevronRight, History } from "lucide-svelte";
  import {
    dailyByDate, dailyHistory, dailyMarkRead, dailyNext, dailyToggleSaved,
  } from "../../../lib/api/daily";
  import { errorText } from "../../../lib/api/errors";
  import { t } from "../../../lib/i18n";
  import { addDays, formatDateBn } from "../../../lib/i18n/format";
  import { todayISO } from "../../../lib/utils/time";
  import { app } from "../../../lib/stores/app.svelte";
  import { notify } from "../../../lib/stores/notifications.svelte";
  import Button from "../../../lib/ui/forms/Button.svelte";
  import IconButton from "../../../lib/ui/forms/IconButton.svelte";
  import PageHeader from "../../../lib/ui/layout/PageHeader.svelte";
  import DailyCards from "../components/DailyCards.svelte";
  import type { DailyCard, DailyHistoryItem } from "../types";

  const today = todayISO();
  let date = $state(today);
  let card = $state<DailyCard | null>(null);
  let history = $state<DailyHistoryItem[]>([]);
  let loading = $state(true);
  let error = $state("");
  let busyKind = $state("");

  async function loadHistory(): Promise<void> {
    try {
      history = (await dailyHistory(addDays(today, -14), today)) as DailyHistoryItem[];
    } catch {
      history = [];
    }
  }

  async function load(): Promise<void> {
    loading = true;
    error = "";
    try {
      card = (await dailyByDate(date)) as DailyCard;
    } catch (e) {
      error = errorText(e);
      card = null;
    } finally {
      loading = false;
    }
  }

  onMount(() => {
    void load();
    void loadHistory();
  });

  function shift(days: number): void {
    const next = addDays(date, days);
    if (next > today) return;
    date = next;
    void load();
  }

  async function read(kind: "ayah" | "hadith"): Promise<void> {
    if (!card || busyKind) return;
    busyKind = `${kind}-read`;
    try {
      card = (await dailyMarkRead(date, kind)) as DailyCard;
      void loadHistory();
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
      card = (await dailyNext(date, kind)) as DailyCard;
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
      card = (await dailyToggleSaved(date, kind)) as DailyCard;
      notify.toast(t("daily.savedCard"), "success");
      void loadHistory();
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

  const isToday = $derived(date === today);
  const dayLabel = $derived(isToday ? t("common.today") : formatDateBn(date));
</script>

<div class="page narrow">
  <PageHeader title={t("daily.archive")} subtitle={t("daily.archiveHint")} back={true} onback={() => app.goBack()} />

  <div class="stack-lg">
    <section class="card date-nav">
      <IconButton label={t("common.back")} onclick={() => shift(-1)}><ChevronLeft size={20} strokeWidth={1.75} /></IconButton>
      <div class="date-center">
        <strong>{dayLabel}</strong>
        <input class="input date-input" type="date" max={today} bind:value={date} onchange={() => void load()} aria-label={t("daily.pickDate")} />
      </div>
      <IconButton label={t("common.open")} disabled={isToday} onclick={() => shift(1)}><ChevronRight size={20} strokeWidth={1.75} /></IconButton>
    </section>

    <DailyCards
      {card}
      {loading}
      {error}
      {busyKind}
      onretry={() => void load()}
      onread={(k) => void read(k)}
      onsaved={(k) => void toggleSaved(k)}
      onopen={open}
      onnext={(k) => void next(k)}
    />

    <section>
      <h2 class="section-title">{t("daily.history")}</h2>
      {#if history.length === 0}
        <div class="card empty">
          <History size={24} strokeWidth={1.5} />
          <p class="empty-title">{t("daily.noHistory")}</p>
        </div>
      {:else}
        <div class="stack-sm">
          {#each history as h (`${h.date}-${h.kind}`)}
            <button type="button" class="card card-hover hist-row" onclick={() => { date = h.date; void load(); }}>
              <span class="badge badge-primary">{h.kind === "ayah" ? t("daily.ayah") : t("daily.hadith")}</span>
              <span class="grow hist-date">{formatDateBn(h.date)}</span>
              {#if h.saved}<span class="badge badge-accent">{t("daily.savedStatus")}</span>{/if}
              <span class="hint">{t("daily.readStatus")}</span>
            </button>
          {/each}
        </div>
      {/if}
    </section>

    <div class="row" style="justify-content:center">
      <Button variant="secondary" onclick={() => app.navigate("daily.today")}>{t("daily.backToToday")}</Button>
    </div>
  </div>
</div>

<style>
  .narrow {
    max-width: 800px;
  }
  .date-nav {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
    padding: 8px 10px;
  }
  .date-center {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 4px;
    flex: 1;
    min-width: 0;
  }
  .date-center strong {
    font-size: var(--type-body);
    font-weight: 700;
  }
  .date-input {
    width: 150px;
    max-width: 100%;
    min-height: 34px;
    padding-block: 4px;
    font-size: var(--type-caption);
    text-align: center;
  }
  .hist-row {
    display: flex;
    align-items: center;
    gap: 8px;
    width: 100%;
    text-align: start;
    color: var(--text);
    padding: 9px 12px;
    flex-wrap: wrap;
  }
  .hist-date {
    font-size: var(--type-sm);
    font-weight: 600;
    min-width: 120px;
  }
</style>
