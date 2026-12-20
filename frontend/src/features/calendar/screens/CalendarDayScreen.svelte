<script lang="ts">
  import { onMount } from "svelte";
  import { CalendarDays, Clock, MapPin, Pencil, Plus, Star, Trash2, TriangleAlert } from "lucide-svelte";
  import { calendarEventsOn, convertDate, deleteCalendarEvent } from "../../../lib/api/calendar";
  import { errorText } from "../../../lib/api/errors";
  import { t } from "../../../lib/i18n";
  import { toBn, formatDateBn, formatLongDateBn, formatTimeShort } from "../../../lib/i18n/format";
  import { todayISO } from "../../../lib/utils/time";
  import { app } from "../../../lib/stores/app.svelte";
  import { notify } from "../../../lib/stores/notifications.svelte";
  import Button from "../../../lib/ui/forms/Button.svelte";
  import PageHeader from "../../../lib/ui/layout/PageHeader.svelte";
  import Skeleton from "../../../lib/ui/layout/Skeleton.svelte";
  import ConfirmDialog from "../../../lib/ui/overlay/ConfirmDialog.svelte";
  import EventFormModal from "../components/EventFormModal.svelte";
  import type { RouteParams } from "../../../lib/routing/types";
  import type { CalEvent, ConvertResult } from "../types";

  let { params = {} }: { params?: RouteParams } = $props();
  const date = $derived(typeof params.date === "string" && params.date ? params.date : todayISO());

  let info = $state<ConvertResult | null>(null);
  let events = $state<CalEvent[]>([]);
  let loading = $state(true);
  let error = $state("");
  let busy = $state(false);

  let showForm = $state(false);
  let editing = $state<CalEvent | null>(null);
  let pendingDelete = $state<CalEvent | null>(null);

  async function load(): Promise<void> {
    loading = true;
    error = "";
    try {
      const [c, ev] = await Promise.all([convertDate(date, "gregorian"), calendarEventsOn(date)]);
      info = c as ConvertResult;
      events = ev as CalEvent[];
    } catch (e) {
      error = errorText(e);
    } finally {
      loading = false;
    }
  }

  onMount(() => { void load(); });

  function addEvent(): void {
    editing = null;
    showForm = true;
  }

  function editEvent(ev: CalEvent): void {
    editing = ev;
    showForm = true;
  }

  async function confirmDelete(): Promise<void> {
    if (!pendingDelete) return;
    busy = true;
    try {
      await deleteCalendarEvent(pendingDelete.id);
      notify.toast(t("calendar.eventDeleted"), "info");
      pendingDelete = null;
      await load();
    } catch (e) {
      notify.toast(errorText(e), "danger");
    } finally {
      busy = false;
    }
  }
</script>

<div class="page narrow">
  <PageHeader title={t("calendar.dayDetails")} subtitle={t("calendar.convertHint")} back={true} onback={() => app.goBack()}>
    {#snippet actions()}
      <Button size="sm" onclick={addEvent}><Plus size={15} strokeWidth={2} />{t("calendar.addForDay")}</Button>
    {/snippet}
  </PageHeader>

  {#if loading && !info}
    <div class="stack">
      <div class="card"><Skeleton lines={4} /></div>
      <div class="card"><Skeleton lines={3} /></div>
    </div>
  {:else if error && !info}
    <div class="card empty">
      <TriangleAlert size={26} strokeWidth={1.75} />
      <p class="empty-title">{error}</p>
      <Button variant="secondary" onclick={() => void load()}>{t("common.retry")}</Button>
    </div>
  {:else if info}
    <div class="stack-lg">
      <section class="date-grid">
        <article class="card date-card primary-card">
          <span class="date-label">{t("calendar.hijri")}</span>
          <strong class="date-value">{toBn(info.hijri.day)} {info.hijri.monthBn}</strong>
          <span class="date-sub">{toBn(info.hijri.year)} {t("calendar.hijri")} · {info.hijri.weekdayBn}</span>
        </article>
        <article class="card date-card">
          <span class="date-label">{t("calendar.gregorian")}</span>
          <strong class="date-value">{formatDateBn(date)}</strong>
          <span class="date-sub">{formatLongDateBn(date)}</span>
        </article>
        <article class="card date-card">
          <span class="date-label">{t("calendar.bangla")}</span>
          <strong class="date-value">{toBn(info.bangla.day)} {info.bangla.monthBn}</strong>
          <span class="date-sub">{info.bangla.formatted}</span>
        </article>
      </section>

      {#if info.observances && info.observances.length > 0}
        <section>
          <h2 class="section-title">{t("calendar.observances")}</h2>
          <div class="stack-sm">
            {#each info.observances as o (o.id)}
              <article class="card obs-card">
                <span class="icon-box"><Star size={18} strokeWidth={1.75} /></span>
                <div class="grow">
                  <h3 class="obs-title">{o.titleBn}</h3>
                  <p class="hint" style="margin:2px 0 0">{o.descriptionBn}</p>
                </div>
                <span class="badge badge-accent">{toBn(info.hijri.day)} {info.hijri.monthBn} {toBn(info.hijri.year)}</span>
              </article>
            {/each}
          </div>
        </section>
      {/if}

      <section>
        <div class="row-between" style="margin-bottom:8px">
          <h2 class="section-title" style="margin:0">{t("calendar.events")}</h2>
          <span class="hint">{t("calendar.days")} · {formatDateBn(date)}</span>
        </div>
        {#if events.length === 0}
          <div class="card empty">
            <CalendarDays size={26} strokeWidth={1.5} />
            <p class="empty-title">{t("calendar.noEvents")}</p>
            <Button variant="secondary" size="sm" onclick={addEvent}><Plus size={14} strokeWidth={2} />{t("calendar.addForDay")}</Button>
          </div>
        {:else}
          <div class="stack-sm">
            {#each events as ev (ev.id)}
              <article class="card ev-card">
                <div class="grow ev-body">
                  <div class="row-wrap" style="gap:6px">
                    <h3 class="ev-title">{ev.title}</h3>
                    {#if ev.tag}<span class="badge badge-primary">{ev.tag}</span>{/if}
                  </div>
                  {#if ev.description}<p class="ev-desc">{ev.description}</p>{/if}
                  <div class="row-wrap ev-meta">
                    <span class="hint"><Clock size={13} strokeWidth={1.75} /> {ev.allDay ? t("calendar.allDay") : formatTimeShort(ev.startTime)}</span>
                    {#if ev.reminderMinutes > 0}
                      <span class="hint"><MapPin size={13} strokeWidth={1.75} /> {t("calendar.reminderBefore", { minutes: toBn(ev.reminderMinutes) })}</span>
                    {/if}
                    {#if ev.basis === "hijri"}<span class="chip">{t("calendar.hijri")}</span>{/if}
                  </div>
                </div>
                <div class="ev-actions">
                  <button type="button" class="icon-btn" aria-label={t("calendar.editEvent")} title={t("calendar.editEvent")} onclick={() => editEvent(ev)}>
                    <Pencil size={17} strokeWidth={1.75} />
                  </button>
                  <button type="button" class="icon-btn del" aria-label={t("calendar.deleteEvent")} title={t("calendar.deleteEvent")} onclick={() => (pendingDelete = ev)}>
                    <Trash2 size={17} strokeWidth={1.75} />
                  </button>
                </div>
              </article>
            {/each}
          </div>
        {/if}
      </section>
    </div>
  {/if}

  <EventFormModal
    open={showForm}
    event={editing}
    defaultDate={date}
    onclose={() => (showForm = false)}
    onsaved={() => void load()}
  />
  <ConfirmDialog
    open={pendingDelete !== null}
    title={t("calendar.deleteEvent")}
    message={t("calendar.deleteConfirm")}
    confirmLabel={t("common.delete")}
    cancelLabel={t("common.cancel")}
    danger={true}
    {busy}
    onconfirm={() => void confirmDelete()}
    onclose={() => (pendingDelete = null)}
  />
</div>

<style>
  .narrow {
    max-width: 820px;
  }
  .date-grid {
    display: grid;
    grid-template-columns: repeat(3, minmax(0, 1fr));
    gap: 10px;
  }
  .date-card {
    display: flex;
    flex-direction: column;
    gap: 3px;
    padding: 14px;
    min-width: 0;
  }
  .primary-card {
    border-color: var(--primary);
    background: var(--primary-soft);
  }
  .date-label {
    font-size: var(--type-caption);
    font-weight: 700;
    color: var(--text-muted);
  }
  .date-value {
    font-size: var(--type-h3);
    font-weight: 700;
    color: var(--text);
    line-height: 1.5;
  }
  .primary-card .date-value {
    color: var(--primary);
  }
  .date-sub {
    font-size: var(--type-caption);
    color: var(--text-muted);
    line-height: 1.6;
  }
  .obs-card {
    display: flex;
    align-items: flex-start;
    gap: 11px;
    padding: 12px;
    flex-wrap: wrap;
  }
  .obs-title {
    margin: 0;
    font-size: var(--type-sm);
    font-weight: 700;
  }
  .ev-card {
    display: flex;
    align-items: flex-start;
    gap: 8px;
    padding: 12px;
  }
  .ev-body {
    display: flex;
    flex-direction: column;
    gap: 5px;
    min-width: 0;
  }
  .ev-title {
    margin: 0;
    font-size: var(--type-body);
    font-weight: 700;
  }
  .ev-desc {
    margin: 0;
    font-size: var(--type-sm);
    line-height: 1.8;
    color: var(--text-muted);
  }
  .ev-meta {
    gap: 10px;
  }
  .ev-meta .hint {
    display: inline-flex;
    align-items: center;
    gap: 4px;
  }
  .ev-actions {
    display: flex;
    flex-direction: column;
    gap: 2px;
    flex-shrink: 0;
  }
  .del {
    color: var(--danger);
  }
  @media (max-width: 599px) {
    .date-grid {
      grid-template-columns: minmax(0, 1fr);
    }
  }
</style>
