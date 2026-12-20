<script lang="ts">
  import { onMount } from "svelte";
  import { Trash2 } from "lucide-svelte";
  import { createCalendarEvent, updateCalendarEvent } from "../../../lib/api/calendar";
  import { errorText } from "../../../lib/api/errors";
  import { t } from "../../../lib/i18n";
  import { todayISO } from "../../../lib/utils/time";
  import { notify } from "../../../lib/stores/notifications.svelte";
  import Button from "../../../lib/ui/forms/Button.svelte";
  import Switch from "../../../lib/ui/forms/Switch.svelte";
  import Modal from "../../../lib/ui/overlay/Modal.svelte";
  import type { CalEvent } from "../types";

  interface Props {
    open: boolean;
    event?: CalEvent | null;
    defaultDate?: string;
    onclose: () => void;
    onsaved: () => void;
    ondelete?: (ev: CalEvent) => void;
  }

  let { open, event = null, defaultDate = "", onclose, onsaved, ondelete }: Props = $props();

  let title = $state("");
  let description = $state("");
  let startDate = $state(todayISO());
  let allDay = $state(true);
  let startTime = $state("09:00");
  let reminderMinutes = $state(0);
  let tag = $state("");
  let busy = $state(false);
  let initializedFor = $state<string>("");

  $effect(() => {
    if (!open) {
      initializedFor = "";
      return;
    }
    const key = event ? `e${event.id}` : `n${defaultDate}`;
    if (initializedFor === key) return;
    initializedFor = key;
    if (event) {
      title = event.title;
      description = event.description;
      startDate = event.startDate;
      allDay = event.allDay;
      startTime = event.startTime || "09:00";
      reminderMinutes = event.reminderMinutes;
      tag = event.tag;
    } else {
      title = "";
      description = "";
      startDate = defaultDate || todayISO();
      allDay = true;
      startTime = "09:00";
      reminderMinutes = 0;
      tag = "";
    }
  });

  onMount(() => {});

  async function submit(): Promise<void> {
    if (!title.trim()) {
      notify.toast(t("common.required"), "warning");
      return;
    }
    busy = true;
    try {
      const input = {
        title: title.trim(),
        description: description.trim(),
        startDate,
        startTime: allDay ? "" : startTime,
        endDate: startDate,
        allDay,
        basis: "gregorian",
        reminderMinutes,
        color: event?.color ?? "primary",
        tag: tag.trim(),
      };
      if (event) await updateCalendarEvent(event.id, input);
      else await createCalendarEvent(input);
      notify.toast(t("calendar.eventSaved"), "success");
      onsaved();
      onclose();
    } catch (e) {
      notify.toast(errorText(e), "danger");
    } finally {
      busy = false;
    }
  }

  function remove(): void {
    if (event && ondelete) {
      ondelete(event);
      onclose();
    }
  }
</script>

<Modal {open} title={event ? t("calendar.editEvent") : t("calendar.addEvent")} onclose={onclose}>
  <div class="stack">
    <div class="field">
      <label class="label" for="ce-title">{t("calendar.eventTitle")}</label>
      <input id="ce-title" class="input" type="text" bind:value={title} placeholder={t("calendar.eventTitle")} />
    </div>
    <div class="field">
      <label class="label" for="ce-desc">{t("calendar.description")}</label>
      <textarea id="ce-desc" class="input" rows="2" bind:value={description}></textarea>
    </div>
    <div class="two-col">
      <div class="field">
        <label class="label" for="ce-date">{t("calendar.date")}</label>
        <input id="ce-date" class="input" type="date" bind:value={startDate} />
      </div>
      <div class="field">
        <label class="label" for="ce-tag">{t("calendar.tag")}</label>
        <input id="ce-tag" class="input" type="text" bind:value={tag} />
      </div>
    </div>
    <div class="row-between">
      <span class="label" style="margin:0">{t("calendar.allDay")}</span>
      <Switch checked={allDay} label={t("calendar.allDay")} onchange={(v) => (allDay = v)} />
    </div>
    {#if !allDay}
      <div class="field">
        <label class="label" for="ce-time">{t("calendar.startTime")}</label>
        <input id="ce-time" class="input" type="time" bind:value={startTime} />
      </div>
    {/if}
    <div class="field">
      <label class="label" for="ce-rem">{t("calendar.reminder")}</label>
      <select id="ce-rem" class="select" bind:value={reminderMinutes}>
        <option value={0}>{t("calendar.reminderNone")}</option>
        <option value={5}>{t("calendar.reminder5")}</option>
        <option value={10}>{t("calendar.reminder10")}</option>
        <option value={15}>{t("calendar.reminder15")}</option>
        <option value={30}>{t("calendar.reminder30")}</option>
        <option value={60}>{t("calendar.reminder60")}</option>
      </select>
    </div>
  </div>
  {#snippet footer()}
    {#if event && ondelete}
      <Button variant="danger-soft" size="sm" onclick={remove}><Trash2 size={15} strokeWidth={1.75} />{t("calendar.deleteEvent")}</Button>
    {/if}
    <div class="grow"></div>
    <Button variant="secondary" onclick={onclose}>{t("common.cancel")}</Button>
    <Button variant="primary" disabled={busy} onclick={() => void submit()}>{t("calendar.saveEvent")}</Button>
  {/snippet}
</Modal>

<style>
  .two-col {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 10px;
  }
  @media (max-width: 480px) {
    .two-col {
      grid-template-columns: minmax(0, 1fr);
    }
  }
</style>
