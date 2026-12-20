<script lang="ts">
  import { onMount } from "svelte";
  import { Check, Plus, Trash2, TriangleAlert } from "lucide-svelte";
  import { addQaza, deleteQaza, markQazaMadeUp, qazaSummary } from "../../../lib/api/worship";
  import { errorText } from "../../../lib/api/errors";
  import { t } from "../../../lib/i18n";
  import { toBn, formatDateBn } from "../../../lib/i18n/format";
  import { todayISO } from "../../../lib/utils/time";
  import { notify } from "../../../lib/stores/notifications.svelte";
  import Button from "../../../lib/ui/forms/Button.svelte";
  import Stepper from "../../../lib/ui/forms/Stepper.svelte";
  import PageHeader from "../../../lib/ui/layout/PageHeader.svelte";
  import Skeleton from "../../../lib/ui/layout/Skeleton.svelte";
  import Modal from "../../../lib/ui/overlay/Modal.svelte";
  import ConfirmDialog from "../../../lib/ui/overlay/ConfirmDialog.svelte";
  import WorshipTabs from "../components/WorshipTabs.svelte";
  import type { QazaEntry, QazaRow, QazaSummary } from "../types";

  const PRAYERS = ["fajr", "dhuhr", "asr", "maghrib", "isha", "witr"];
  const KINDS = ["farz", "sunnah", "witr"];
  const KIND_LABEL: Record<string, string> = {
    farz: "worship.kindFarz",
    sunnah: "worship.kindSunnah",
    witr: "worship.kindWitr",
  };

  let data = $state<QazaSummary | null>(null);
  let loading = $state(true);
  let error = $state("");
  let busy = $state(false);

  let showAdd = $state(false);
  let newPrayer = $state("fajr");
  let newKind = $state("farz");
  let newCount = $state(1);
  let newNote = $state("");

  let makeupRow = $state<QazaRow | null>(null);
  let makeupCount = $state(1);
  let pendingDelete = $state<QazaEntry | null>(null);

  async function load(): Promise<void> {
    loading = true;
    error = "";
    try {
      data = (await qazaSummary()) as QazaSummary;
    } catch (e) {
      error = errorText(e);
    } finally {
      loading = false;
    }
  }

  onMount(() => { void load(); });

  async function submitAdd(): Promise<void> {
    busy = true;
    try {
      await addQaza(newPrayer, newKind, newCount, newNote.trim());
      showAdd = false;
      newCount = 1;
      newNote = "";
      notify.toast(t("worship.qazaAdded"), "success");
      await load();
    } catch (e) {
      notify.toast(errorText(e), "danger");
    } finally {
      busy = false;
    }
  }

  function openMakeup(row: QazaRow): void {
    makeupRow = row;
    makeupCount = 1;
  }

  async function submitMakeup(): Promise<void> {
    if (!makeupRow) return;
    busy = true;
    try {
      await markQazaMadeUp(todayISO(), makeupRow.prayer, makeupRow.kind, makeupCount);
      makeupRow = null;
      notify.toast(t("worship.logSaved"), "success");
      await load();
    } catch (e) {
      notify.toast(errorText(e), "danger");
    } finally {
      busy = false;
    }
  }

  async function confirmDelete(): Promise<void> {
    if (!pendingDelete) return;
    busy = true;
    try {
      await deleteQaza(pendingDelete.id);
      pendingDelete = null;
      await load();
    } catch (e) {
      notify.toast(errorText(e), "danger");
    } finally {
      busy = false;
    }
  }

  const prayerLabel = $derived.by(() => {
    const map: Record<string, string> = {};
    for (const r of data?.rows ?? []) map[`${r.prayer}:${r.kind}`] = r.prayerBn;
    return map;
  });

  function entryPrayer(e: QazaEntry): string {
    return prayerLabel[`${e.prayer}:${e.kind}`] ?? e.prayer;
  }
</script>

<div class="page">
  <PageHeader title={t("nav.worship")} subtitle={t("worship.qaza")}>
    {#snippet actions()}
      <Button size="sm" onclick={() => (showAdd = true)}><Plus size={15} strokeWidth={2} />{t("worship.addQaza")}</Button>
    {/snippet}
  </PageHeader>
  <WorshipTabs active="qaza" />

  {#if loading && !data}
    <div class="stack">
      <div class="card"><Skeleton lines={4} /></div>
      <div class="card"><Skeleton lines={4} /></div>
    </div>
  {:else if error}
    <div class="card empty">
      <TriangleAlert size={26} strokeWidth={1.75} />
      <p class="empty-title">{error}</p>
      <Button variant="secondary" onclick={() => void load()}>{t("common.retry")}</Button>
    </div>
  {:else if data}
    <div class="stack-lg">
      <section class="card">
        <div class="row-between" style="margin-bottom:10px">
          <h2 class="section-title" style="margin:0">{t("worship.qazaSummary")}</h2>
          <span class="badge badge-accent">{t("worship.remaining")}: {toBn(data.totalRemaining)}</span>
        </div>
        {#if data.rows.length === 0}
          <p class="hint" style="margin:0">{t("worship.noQaza")}</p>
        {:else}
          <div class="qaza-rows">
            {#each data.rows as r (`${r.prayer}-${r.kind}`)}
              <div class="qaza-row">
                <div class="qaza-info">
                  <strong>{r.prayerBn}</strong>
                  <span class="chip">{t(KIND_LABEL[r.kind] ?? "worship.kindFarz")}</span>
                </div>
                <div class="qaza-nums">
                  <span class="hint">{t("worship.total")}: {toBn(r.total)}</span>
                  <span class="hint">{t("worship.madeUp")}: {toBn(r.madeUp)}</span>
                  <span class="qaza-rem">{t("worship.remaining")}: {toBn(r.remaining)}</span>
                </div>
                {#if r.remaining > 0}
                  <Button variant="secondary" size="sm" onclick={() => openMakeup(r)}>
                    <Check size={14} strokeWidth={2} />{t("worship.markMadeUp")}
                  </Button>
                {/if}
              </div>
            {/each}
          </div>
        {/if}
      </section>

      <section>
        <h2 class="section-title">{t("worship.qazaLedger")}</h2>
        {#if data.entries.length === 0}
          <p class="hint">{t("worship.noQaza")}</p>
        {:else}
          <div class="stack-sm">
            {#each data.entries as e (e.id)}
              <article class="card entry-row">
                <div class="grow">
                  <div class="entry-title">{entryPrayer(e)} · {t(KIND_LABEL[e.kind] ?? "worship.kindFarz")}</div>
                  <div class="hint">{formatDateBn(e.updatedAt)} · {toBn(e.count)} {t("worship.count")}{e.note ? ` · ${e.note}` : ""}</div>
                </div>
                <button type="button" class="icon-btn del-btn" aria-label={t("worship.deleteQaza")} title={t("worship.deleteQaza")} onclick={() => (pendingDelete = e)}>
                  <Trash2 size={17} strokeWidth={1.75} />
                </button>
              </article>
            {/each}
          </div>
        {/if}
      </section>
    </div>
  {/if}

  <Modal open={showAdd} title={t("worship.addQazaTitle")} size="sm" onclose={() => (showAdd = false)}>
    <div class="stack">
      <div class="field">
        <label class="label" for="q-prayer">{t("worship.selectPrayer")}</label>
        <select id="q-prayer" class="select" bind:value={newPrayer}>
          {#each PRAYERS as p (p)}<option value={p}>{p === "witr" ? t("worship.witr") : t(`prayer.${p}`)}</option>{/each}
        </select>
      </div>
      <div class="field">
        <label class="label" for="q-kind">{t("worship.selectKind")}</label>
        <select id="q-kind" class="select" bind:value={newKind}>
          {#each KINDS as k (k)}<option value={k}>{t(KIND_LABEL[k])}</option>{/each}
        </select>
      </div>
      <div class="row-between">
        <span class="label" style="margin:0">{t("worship.count")}</span>
        <Stepper value={newCount} min={1} max={999} step={1} onchange={(v) => (newCount = v)} />
      </div>
      <div class="field">
        <label class="label" for="q-note">{t("worship.note")}</label>
        <input id="q-note" class="input" type="text" bind:value={newNote} />
      </div>
    </div>
    {#snippet footer()}
      <Button variant="secondary" onclick={() => (showAdd = false)}>{t("common.cancel")}</Button>
      <Button variant="primary" disabled={busy} onclick={() => void submitAdd()}>{t("worship.saveEntry")}</Button>
    {/snippet}
  </Modal>

  <Modal open={makeupRow !== null} title={t("worship.markMadeUp")} size="sm" onclose={() => (makeupRow = null)}>
    {#if makeupRow}
      <div class="stack">
        <p class="hint" style="margin:0">{t("worship.makeUpHint")}</p>
        <div class="row-between">
          <span class="label" style="margin:0">{makeupRow.prayerBn} · {t("worship.remaining")} {toBn(makeupRow.remaining)}</span>
          <Stepper value={makeupCount} min={1} max={makeupRow.remaining} step={1} onchange={(v) => (makeupCount = v)} />
        </div>
      </div>
    {/if}
    {#snippet footer()}
      <Button variant="secondary" onclick={() => (makeupRow = null)}>{t("common.cancel")}</Button>
      <Button variant="primary" disabled={busy} onclick={() => void submitMakeup()}>{t("worship.markMadeUp")}</Button>
    {/snippet}
  </Modal>

  <ConfirmDialog
    open={pendingDelete !== null}
    title={t("worship.deleteQaza")}
    message={t("common.deleteConfirm")}
    confirmLabel={t("common.delete")}
    cancelLabel={t("common.cancel")}
    danger={true}
    {busy}
    onconfirm={() => void confirmDelete()}
    onclose={() => (pendingDelete = null)}
  />
</div>

<style>
  .qaza-rows {
    display: flex;
    flex-direction: column;
    gap: 8px;
  }
  .qaza-row {
    display: flex;
    align-items: center;
    gap: 10px;
    flex-wrap: wrap;
    padding: 10px 12px;
    border-radius: var(--radius-md);
    background: var(--surface-muted);
  }
  .qaza-info {
    display: flex;
    align-items: center;
    gap: 8px;
    min-width: 130px;
  }
  .qaza-nums {
    display: flex;
    align-items: center;
    gap: 10px;
    flex-wrap: wrap;
    flex: 1;
  }
  .qaza-rem {
    font-size: var(--type-caption);
    font-weight: 700;
    color: var(--primary);
  }
  .entry-row {
    display: flex;
    align-items: center;
    gap: 10px;
    padding: 10px 12px;
  }
  .entry-title {
    font-size: var(--type-sm);
    font-weight: 600;
  }
  .del-btn {
    color: var(--danger);
    flex-shrink: 0;
  }
</style>
