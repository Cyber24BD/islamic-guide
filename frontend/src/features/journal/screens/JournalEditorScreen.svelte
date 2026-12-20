<script lang="ts">
  import { onMount } from "svelte";
  import { ArrowLeft, Eye, Pencil, Save, Trash2, TriangleAlert } from "lucide-svelte";
  import {
    createJournalEntry, deleteJournalEntry, getJournalEntry, updateJournalEntry,
  } from "../../../lib/api/journal";
  import { errorText } from "../../../lib/api/errors";
  import { t } from "../../../lib/i18n";
  import { todayISO } from "../../../lib/utils/time";
  import { renderMarkdown } from "../../../lib/utils/markdown";
  import { app } from "../../../lib/stores/app.svelte";
  import { notify } from "../../../lib/stores/notifications.svelte";
  import Button from "../../../lib/ui/forms/Button.svelte";
  import IconButton from "../../../lib/ui/forms/IconButton.svelte";
  import PageHeader from "../../../lib/ui/layout/PageHeader.svelte";
  import Skeleton from "../../../lib/ui/layout/Skeleton.svelte";
  import ConfirmDialog from "../../../lib/ui/overlay/ConfirmDialog.svelte";
  import type { RouteParams } from "../../../lib/routing/types";
  import type { JournalEntry } from "../types";

  let { params = {} }: { params?: RouteParams } = $props();
  const entryId = $derived(Number(params.id) || 0);

  let title = $state("");
  let body = $state("");
  let entryDate = $state(todayISO());
  let tagsText = $state("");
  let loading = $state(true);
  let error = $state("");
  let saving = $state(false);
  let preview = $state(false);
  let confirmDelete = $state(false);
  let dirty = $state(false);
  let loaded = $state(false);

  const rendered = $derived(renderMarkdown(body || t("journal.writePlaceholder")));
  const isNew = $derived(!entryId);

  async function load(): Promise<void> {
    loading = true;
    error = "";
    if (!entryId) {
      loading = false;
      loaded = true;
      return;
    }
    try {
      const e = (await getJournalEntry(entryId)) as JournalEntry;
      title = e.title;
      body = e.body;
      entryDate = e.entryDate;
      tagsText = e.tags.map((x) => x.name).join(", ");
      loaded = true;
    } catch (err) {
      error = errorText(err);
    } finally {
      loading = false;
    }
  }

  onMount(() => { void load(); });

  function parsedTags(): string[] {
    return tagsText.split(/[,،]/).map((s) => s.trim()).filter((s) => s.length > 0);
  }

  async function save(): Promise<void> {
    if (saving) return;
    if (!title.trim() && !body.trim()) {
      notify.toast(t("common.required"), "warning");
      return;
    }
    saving = true;
    try {
      const input = { title: title.trim() || t("journal.untitled"), body, entryDate, tags: parsedTags() };
      if (entryId) await updateJournalEntry(entryId, input);
      else await createJournalEntry(input);
      dirty = false;
      notify.toast(t("common.saved"), "success");
      app.navigate("journal.list", {}, { replace: true });
    } catch (err) {
      notify.toast(errorText(err), "danger");
    } finally {
      saving = false;
    }
  }

  async function doDelete(): Promise<void> {
    if (!entryId) return;
    saving = true;
    try {
      await deleteJournalEntry(entryId);
      confirmDelete = false;
      dirty = false;
      notify.toast(t("common.delete"), "info");
      app.navigate("journal.list", {}, { replace: true });
    } catch (err) {
      notify.toast(errorText(err), "danger");
    } finally {
      saving = false;
    }
  }
</script>

<div class="page narrow">
  <PageHeader
    title={isNew ? t("journal.newEntry") : t("journal.editEntry")}
    subtitle={entryDate ? t("journal.savedAt", { time: entryDate }) : ""}
    back={true}
    onback={() => app.goBack()}
  >
    {#snippet actions()}
      {#if entryId > 0}
        <IconButton label={t("journal.deleteEntry")} onclick={() => (confirmDelete = true)}>
          <Trash2 size={19} strokeWidth={1.75} />
        </IconButton>
      {/if}
      <Button size="sm" variant={preview ? "secondary" : "primary"} onclick={() => (preview = !preview)}>
        {#if preview}<Pencil size={15} strokeWidth={1.75} />{t("common.edit")}{:else}<Eye size={15} strokeWidth={1.75} />{t("journal.readMore")}{/if}
      </Button>
    {/snippet}
  </PageHeader>

  {#if loading}
    <div class="card"><Skeleton lines={6} height={18} /></div>
  {:else if error}
    <div class="card empty">
      <TriangleAlert size={26} strokeWidth={1.75} />
      <p class="empty-title">{error}</p>
      <Button variant="secondary" onclick={() => void load()}>{t("common.retry")}</Button>
    </div>
  {:else if loaded}
    <div class="stack">
      {#if preview}
        <article class="card j-preview">
          <h1 class="jp-title">{title || t("journal.untitled")}</h1>
          <p class="hint" style="margin:0 0 10px">{entryDate}</p>
          <div class="md-body">{@html rendered}</div>
        </article>
        <div class="row-between">
          <Button variant="secondary" onclick={() => (preview = false)}><Pencil size={15} strokeWidth={1.75} />{t("common.edit")}</Button>
          <Button disabled={saving} onclick={() => void save()}><Save size={15} strokeWidth={1.75} />{t("journal.saveEntry")}</Button>
        </div>
      {:else}
        <form class="card stack" onsubmit={(ev) => { ev.preventDefault(); void save(); }}>
          <div class="field">
            <label class="label" for="j-title">{t("journal.titleLabel")}</label>
            <input
              id="j-title"
              class="input title-input"
              type="text"
              bind:value={title}
              oninput={() => (dirty = true)}
              placeholder={t("journal.titlePlaceholder")}
            />
          </div>
          <div class="two-col">
            <div class="field">
              <label class="label" for="j-date">{t("journal.dateLabel")}</label>
              <input id="j-date" class="input" type="date" bind:value={entryDate} oninput={() => (dirty = true)} />
            </div>
            <div class="field">
              <label class="label" for="j-tags">{t("journal.tagsLabel")}</label>
              <input id="j-tags" class="input" type="text" bind:value={tagsText} oninput={() => (dirty = true)} placeholder={t("journal.allTags")} />
            </div>
          </div>
          <div class="field">
            <label class="label" for="j-body">{t("journal.bodyLabel")}</label>
            <textarea
              id="j-body"
              class="input body-input"
              rows="12"
              bind:value={body}
              oninput={() => (dirty = true)}
              placeholder={t("journal.writePlaceholder")}
            ></textarea>
            <p class="hint">Markdown</p>
          </div>
          <div class="row-between">
            <Button variant="secondary" onclick={() => app.goBack()}><ArrowLeft size={15} strokeWidth={1.75} />{t("common.back")}</Button>
            <Button type="submit" disabled={saving}>
              <Save size={15} strokeWidth={1.75} />{saving ? t("common.saving") : t("journal.saveEntry")}
            </Button>
          </div>
        </form>
      {/if}
    </div>
  {/if}

  <ConfirmDialog
    open={confirmDelete}
    title={t("journal.deleteEntry")}
    message={t("journal.confirmDelete")}
    confirmLabel={t("common.delete")}
    cancelLabel={t("common.cancel")}
    danger={true}
    busy={saving}
    onconfirm={() => void doDelete()}
    onclose={() => (confirmDelete = false)}
  />
</div>

<style>
  .narrow {
    max-width: 820px;
  }
  .two-col {
    display: grid;
    grid-template-columns: minmax(0, 180px) minmax(0, 1fr);
    gap: 10px;
  }
  .title-input {
    font-size: var(--type-h3);
    font-weight: 700;
  }
  .body-input {
    min-height: 240px;
    resize: vertical;
    line-height: 1.9;
    font-family: inherit;
  }
  .j-preview {
    padding: 20px;
  }
  .jp-title {
    margin: 0 0 4px;
    font-size: var(--type-h2);
    font-weight: 700;
  }
  .md-body {
    font-size: var(--type-body);
    line-height: 1.95;
    color: var(--text);
    overflow-wrap: anywhere;
  }
  .md-body :global(h1),
  .md-body :global(h2),
  .md-body :global(h3) {
    margin: 14px 0 6px;
    font-weight: 700;
    line-height: 1.5;
  }
  .md-body :global(p) {
    margin: 0 0 10px;
  }
  .md-body :global(ul),
  .md-body :global(ol) {
    margin: 0 0 10px;
    padding-inline-start: 22px;
  }
  .md-body :global(blockquote) {
    margin: 10px 0;
    padding: 8px 14px;
    border-inline-start: 3px solid var(--primary);
    background: var(--primary-soft);
    border-radius: var(--radius-sm);
    color: var(--text-muted);
  }
  .md-body :global(code) {
    background: var(--surface-muted);
    padding: 1px 5px;
    border-radius: 5px;
    font-size: 0.92em;
  }
  @media (max-width: 520px) {
    .two-col {
      grid-template-columns: minmax(0, 1fr);
    }
  }
</style>
