<script lang="ts">
  import { MessageSquare, Trash2 } from "lucide-svelte";
  import { t } from "../../../lib/i18n";
  import { relativeBn } from "../../../lib/i18n/format";
  import Modal from "../../../lib/ui/overlay/Modal.svelte";
  import EmptyState from "../../../lib/ui/layout/EmptyState.svelte";
  import type { AISessionSummary } from "../types";
  import type { ChatController } from "../state/chat.svelte";

  interface Props {
    open: boolean;
    chat: ChatController;
    onclose: () => void;
  }

  let { open, chat, onclose }: Props = $props();

  async function pick(id: number): Promise<void> {
    await chat.select(id);
    onclose();
  }

  async function remove(id: number, ev: Event): Promise<void> {
    ev.stopPropagation();
    await chat.removeSession(id);
  }
</script>

<Modal {open} title={t("ai.sessionHistory")} onclose={onclose}>
  {#if chat.sessions.length === 0}
    <EmptyState title={t("ai.noSessions")} text={t("ai.emptyText")}><MessageSquare size={24} strokeWidth={1.5} /></EmptyState>
  {:else}
    <div class="stack-sm">
      {#each chat.sessions as s (s.id)}
        <div class="sess-row {s.id === chat.sessionId ? 'on' : ''}">
          <button type="button" class="sess-main" onclick={() => void pick(s.id)}>
            <span class="sess-title">{s.title || t("ai.sessionUntitled")}</span>
            <span class="hint sess-meta">{relativeBn(s.updatedAt || s.createdAt)} · {s.messageCount ?? 0} {t("ai.sessions")}</span>
          </button>
          <button type="button" class="icon-btn del-btn" aria-label={t("ai.deleteSession")} title={t("ai.deleteSession")} onclick={(e) => void remove(s.id, e)}>
            <Trash2 size={16} strokeWidth={1.75} />
          </button>
        </div>
      {/each}
    </div>
  {/if}
</Modal>

<style>
  .sess-row {
    display: flex;
    align-items: center;
    gap: 4px;
    border: 1px solid var(--border);
    border-radius: var(--radius-md);
    padding: 4px 6px 4px 4px;
    background: var(--surface);
  }
  .sess-row.on {
    border-color: var(--primary);
    background: var(--primary-soft);
  }
  .sess-main {
    display: flex;
    flex-direction: column;
    gap: 2px;
    flex: 1;
    min-width: 0;
    padding: 8px 9px;
    border: 0;
    background: transparent;
    color: var(--text);
    text-align: start;
    border-radius: var(--radius-sm);
  }
  .sess-main:hover {
    background: var(--surface-muted);
  }
  .sess-title {
    font-size: var(--type-sm);
    font-weight: 600;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .sess-meta {
    font-size: 11px;
  }
  .del-btn {
    width: 36px;
    height: 36px;
    flex-shrink: 0;
    color: var(--danger);
  }
</style>
