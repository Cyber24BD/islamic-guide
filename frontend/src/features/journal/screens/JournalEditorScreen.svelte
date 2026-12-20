<script lang="ts">
  import { onMount, tick } from "svelte";
  import {
    ArrowLeft, Bold, Code, Eye, Heading2, Italic, List, ListChecks, ListOrdered, Minus, NotebookPen, Pencil,
    Quote, Save, Trash2, TriangleAlert,
  } from "lucide-svelte";
  import {
    createJournalEntry, deleteJournalEntry, getJournalEntry, updateJournalEntry,
  } from "../../../lib/api/journal";
  import { errorText } from "../../../lib/api/errors";
  import { t } from "../../../lib/i18n";
  import { toBn } from "../../../lib/i18n/format";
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
  let bodyEl = $state<HTMLTextAreaElement | null>(null);

  const rendered = $derived(body.trim() ? renderMarkdown(body) : "");
  const isNew = $derived(!entryId);
  const wordCount = $derived(body.trim() ? body.trim().split(/\s+/).length : 0);

  interface EditResult { text: string; start: number; end: number }

  function applyEdit(fn: (value: string, start: number, end: number) => EditResult): void {
    const start = bodyEl?.selectionStart ?? body.length;
    const end = bodyEl?.selectionEnd ?? body.length;
    const res = fn(body, start, end);
    body = res.text;
    dirty = true;
    void tick().then(() => {
      if (!bodyEl) return;
      bodyEl.focus();
      bodyEl.setSelectionRange(res.start, res.end);
    });
  }

  function wrap(before: string, after: string, placeholder: string): void {
    applyEdit((v, s, e) => {
      const sel = v.slice(s, e) || placeholder;
      return {
        text: v.slice(0, s) + before + sel + after + v.slice(e),
        start: s + before.length,
        end: s + before.length + sel.length,
      };
    });
  }

  function prefixLines(prefix: string, placeholder: string): void {
    applyEdit((v, s, e) => {
      const lineStart = v.lastIndexOf("\n", s - 1) + 1;
      let lineEnd = v.indexOf("\n", e);
      if (lineEnd < 0) lineEnd = v.length;
      const block = v.slice(lineStart, lineEnd) || placeholder;
      const out = block.split("\n").map((ln) => prefix + (ln || "")).join("\n");
      return { text: v.slice(0, lineStart) + out + v.slice(lineEnd), start: lineStart + out.length, end: lineStart + out.length };
    });
  }

  function insertBlock(snippet: string): void {
    applyEdit((v, s, e) => {
      const before = v.slice(0, s);
      const pad = before && !before.endsWith("\n") ? "\n" : "";
      const after = v.slice(e);
      const tail = after && !after.startsWith("\n") ? "\n" : "";
      const text = before + pad + snippet + tail + after;
      const caret = before.length + pad.length + snippet.length;
      return { text, start: caret, end: caret };
    });
  }

  const TOOLS: { labelKey: string; icon: typeof Bold; run: () => void }[] = [
    { labelKey: "journal.toolBold", icon: Bold, run: () => wrap("**", "**", t("journal.toolBoldText")) },
    { labelKey: "journal.toolItalic", icon: Italic, run: () => wrap("*", "*", t("journal.toolItalicText")) },
    { labelKey: "journal.toolHeading", icon: Heading2, run: () => prefixLines("## ", t("journal.toolHeadingText")) },
    { labelKey: "journal.toolList", icon: List, run: () => prefixLines("- ", t("journal.toolListText")) },
    { labelKey: "journal.toolOrdered", icon: ListOrdered, run: () => prefixLines("1. ", t("journal.toolListText")) },
    { labelKey: "journal.toolCheck", icon: ListChecks, run: () => prefixLines("- [ ] ", t("journal.toolListText")) },
    { labelKey: "journal.toolQuote", icon: Quote, run: () => prefixLines("> ", t("journal.toolQuoteText")) },
    { labelKey: "journal.toolCode", icon: Code, run: () => insertBlock("```\n" + t("journal.toolCodeText") + "\n```") },
    { labelKey: "journal.toolDivider", icon: Minus, run: () => insertBlock("\n---\n") },
  ];

  function onBodyKeydown(ev: KeyboardEvent): void {
    if (!(ev.ctrlKey || ev.metaKey) || ev.altKey) return;
    const k = ev.key.toLowerCase();
    if (k === "b") {
      ev.preventDefault();
      wrap("**", "**", t("journal.toolBoldText"));
    } else if (k === "i") {
      ev.preventDefault();
      wrap("*", "*", t("journal.toolItalicText"));
    }
  }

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

  $effect(() => {
    void body;
    if (bodyEl) {
      bodyEl.style.height = "auto";
      bodyEl.style.height = `${Math.max(300, bodyEl.scrollHeight)}px`;
    }
  });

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
        {#if preview}<Pencil size={15} strokeWidth={1.75} />{t("common.edit")}{:else}<Eye size={15} strokeWidth={1.75} />{t("journal.preview")}{/if}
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
          <p class="jp-date">{entryDate}</p>
          {#if rendered}
            <div class="md-body">{@html rendered}</div>
          {:else}
            <div class="preview-empty">
              <span class="preview-icon"><NotebookPen size={30} strokeWidth={1.5} /></span>
              <p class="empty-title">{t("journal.previewEmpty")}</p>
              <p class="hint" style="margin:0">{t("journal.writePlaceholder")}</p>
            </div>
          {/if}
        </article>
        <div class="row-between">
          <Button variant="secondary" onclick={() => (preview = false)}><Pencil size={15} strokeWidth={1.75} />{t("common.edit")}</Button>
          <Button disabled={saving} onclick={() => void save()}><Save size={15} strokeWidth={1.75} />{t("journal.saveEntry")}</Button>
        </div>
      {:else}
        <form class="card stack editor-card" onsubmit={(ev) => { ev.preventDefault(); void save(); }}>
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
            <div class="row-between">
              <label class="label" for="j-body">{t("journal.bodyLabel")}</label>
              <span class="hint tabular">{toBn(wordCount)} {t("journal.words")} · {toBn(body.length)} {t("journal.chars")}</span>
            </div>
            <div class="editor-shell">
              <div class="md-toolbar" role="toolbar" aria-label={t("journal.formatting")}>
                {#each TOOLS as tool (tool.labelKey)}
                  <button type="button" class="md-tool" title={t(tool.labelKey)} aria-label={t(tool.labelKey)} onclick={tool.run}>
                    <tool.icon size={17} strokeWidth={1.9} />
                  </button>
                {/each}
              </div>
              <textarea
                id="j-body"
                bind:this={bodyEl}
                class="body-input"
                rows="12"
                bind:value={body}
                oninput={() => (dirty = true)}
                onkeydown={onBodyKeydown}
                placeholder={t("journal.writePlaceholder")}
              ></textarea>
            </div>
            <p class="hint editor-hint">{t("journal.markdownHint")}</p>
          </div>
          <div class="row-between editor-foot">
            <Button variant="secondary" type="button" onclick={() => app.goBack()}><ArrowLeft size={15} strokeWidth={1.75} />{t("common.back")}</Button>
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
    max-width: 840px;
  }
  .editor-card {
    gap: 14px;
    padding: 20px 22px;
  }
  .two-col {
    display: grid;
    grid-template-columns: minmax(0, 190px) minmax(0, 1fr);
    gap: 12px;
  }
  .title-input {
    font-size: var(--type-h3);
    font-weight: 700;
    padding: 11px 14px;
  }
  .editor-shell {
    border: 1px solid var(--control-border);
    border-radius: var(--radius-md);
    background: var(--surface);
    overflow: hidden;
    transition: border-color var(--transition-fast), box-shadow var(--transition-fast);
  }
  .editor-shell:focus-within {
    border-color: var(--primary);
    box-shadow: 0 0 0 3px var(--primary-soft);
  }
  .md-toolbar {
    display: flex;
    align-items: center;
    flex-wrap: wrap;
    gap: 4px;
    padding: 6px 8px;
    background: var(--surface-muted);
    border-bottom: 1px solid var(--border);
  }
  .md-tool {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 36px;
    height: 36px;
    border: 0;
    border-radius: var(--radius-sm);
    background: transparent;
    color: var(--text-muted);
    transition: background var(--transition-fast), color var(--transition-fast);
  }
  .md-tool:hover {
    background: var(--surface);
    color: var(--primary);
  }
  .md-tool:active {
    background: var(--primary-soft);
  }
  .body-input {
    display: block;
    width: 100%;
    min-height: 300px;
    padding: 14px 16px;
    border: 0;
    border-radius: 0;
    background: transparent;
    box-shadow: none;
    resize: vertical;
    font-family: var(--font-ui);
    font-size: var(--type-body);
    line-height: 1.95;
    color: var(--text);
  }
  .body-input:focus {
    outline: none;
    border: 0;
    box-shadow: none;
  }
  .editor-hint {
    margin: 0;
    line-height: 1.7;
  }
  .editor-foot {
    gap: 10px;
    padding-top: 12px;
    border-top: 1px solid var(--border);
  }
  .j-preview {
    padding: 26px 30px;
    min-height: 320px;
  }
  .jp-title {
    margin: 0 0 4px;
    font-size: var(--type-h1);
    font-weight: 700;
    line-height: 1.4;
    color: var(--text);
  }
  .jp-date {
    display: inline-flex;
    margin: 0 0 14px;
    padding: 3px 10px;
    border-radius: var(--radius-pill);
    background: var(--primary-soft);
    color: var(--primary);
    font-size: var(--type-caption);
    font-weight: 600;
  }
  .preview-empty {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: 6px;
    min-height: 220px;
    text-align: center;
    color: var(--text-muted);
  }
  .preview-icon {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 72px;
    height: 72px;
    margin-bottom: 6px;
    border-radius: 50%;
    background: var(--primary-soft);
    color: var(--primary);
  }
  .md-body {
    font-size: var(--type-body);
    line-height: 2;
    color: var(--text);
    overflow-wrap: anywhere;
  }
  .md-body :global(h1),
  .md-body :global(h2),
  .md-body :global(h3) {
    margin: 16px 0 8px;
    font-weight: 700;
    line-height: 1.5;
    color: var(--text);
  }
  .md-body :global(h1) { font-size: var(--type-h1); }
  .md-body :global(h2) { font-size: var(--type-h2); }
  .md-body :global(h3) { font-size: var(--type-h3); }
  .md-body :global(p) {
    margin: 0 0 12px;
  }
  .md-body :global(ul),
  .md-body :global(ol) {
    margin: 0 0 12px;
    padding-inline-start: 24px;
  }
  .md-body :global(li) {
    margin-bottom: 4px;
  }
  .md-body :global(li input[type="checkbox"]) {
    margin-inline-end: 6px;
  }
  .md-body :global(blockquote) {
    margin: 12px 0;
    padding: 10px 16px;
    border-inline-start: 3px solid var(--primary);
    background: var(--primary-soft);
    border-radius: var(--radius-sm);
    color: var(--text);
  }
  .md-body :global(code) {
    background: var(--surface-muted);
    padding: 2px 6px;
    border-radius: 5px;
    font-size: 0.92em;
  }
  .md-body :global(pre) {
    margin: 12px 0;
    padding: 12px 14px;
    border-radius: var(--radius-md);
    background: var(--surface-muted);
    overflow-x: auto;
  }
  .md-body :global(pre code) {
    padding: 0;
    background: transparent;
  }
  .md-body :global(hr) {
    border: 0;
    border-top: 1px solid var(--border);
    margin: 18px 0;
  }
  .md-body :global(a) {
    color: var(--primary);
    text-decoration: underline;
  }
  .md-body :global(strong) { font-weight: 700; }
  .md-body :global(em) { font-style: italic; }
  @media (max-width: 600px) {
    .editor-card { padding: 16px; }
    .j-preview { padding: 18px; }
    .two-col {
      grid-template-columns: minmax(0, 1fr);
    }
  }
</style>
