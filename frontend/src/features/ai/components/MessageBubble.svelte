<script lang="ts">
  import { Bot, Check, CircleAlert, Copy, Wrench } from "lucide-svelte";
  import { t } from "../../../lib/i18n";
  import { renderMarkdown } from "../../../lib/utils/markdown";
  import { copyText } from "../../../lib/utils/share";
  import { notify } from "../../../lib/stores/notifications.svelte";
  import CitationChip from "../../../lib/ui/text/CitationChip.svelte";
  import type { AICitation } from "../../../lib/api/events";
  import type { AIChatMessage, ToolChip } from "../types";

  interface Props {
    message: AIChatMessage;
    tools?: ToolChip[];
    oncitation?: (c: AICitation) => void;
  }

  let { message, tools = [], oncitation }: Props = $props();
  let copied = $state(false);

  const isUser = $derived(message.role === "user");
  const isStreaming = $derived(Boolean(message.streaming));
  const html = $derived(renderMarkdown(message.content || ""));

  function copy(): void {
    void copyText(message.content).then((ok) => {
      if (ok) {
        copied = true;
        notify.toast(t("ai.copied"), "success");
        setTimeout(() => (copied = false), 1400);
      }
    });
  }

  const TOOL_LABEL: Record<string, string> = {
    pending: "ai.toolRunning",
    awaiting: "ai.approvalTitle",
    applied: "ai.toolDone",
    rejected: "ai.rejected",
    failed: "ai.toolFailed",
  };
</script>

{#if isUser}
  <div class="msg-row user">
    <div class="bubble user-bubble">{message.content}</div>
  </div>
{:else}
  <div class="msg-row assistant">
    <span class="avatar" aria-hidden="true"><Bot size={17} strokeWidth={1.75} /></span>
    <div class="assistant-col">
      <div class="bubble assistant-bubble">
        {#if tools.length > 0}
          <div class="tool-chips">
            {#each tools as tool, i (i)}
              <span class="tool-chip status-{tool.status}">
                {#if tool.status === "applied"}<Check size={12} strokeWidth={2} />{:else}<Wrench size={12} strokeWidth={2} />{/if}
                {tool.toolName} · {t(TOOL_LABEL[tool.status] ?? "ai.toolRunning")}
              </span>
            {/each}
          </div>
        {/if}

        {#if message.status === "error"}
          <p class="err-line"><CircleAlert size={15} strokeWidth={1.75} /> {message.content || t("ai.errorGeneric")}</p>
        {:else if isStreaming && !message.content}
          <span class="thinking"><i></i><i></i><i></i> {t("ai.thinking")}</span>
        {:else if message.content}
          <div class="md-body">{@html html}</div>
          {#if isStreaming}<span class="cursor" aria-hidden="true"></span>{/if}
        {/if}

        {#if message.status === "stopped" && !isStreaming}
          <p class="stopped-note">{t("ai.stopped")}</p>
        {/if}
      </div>

      {#if !isStreaming && message.content && message.status !== "error"}
        <div class="msg-actions">
          <button type="button" class="link-btn" onclick={copy}>
            {#if copied}<Check size={13} strokeWidth={2} />{:else}<Copy size={13} strokeWidth={1.75} />{/if}
            {copied ? t("ai.copied") : t("ai.copy")}
          </button>
        </div>
      {/if}

      {#if message.citations && message.citations.length > 0}
        <div class="cites">
          <span class="cites-label">{t("ai.citations")}</span>
          <div class="row-wrap" style="gap:6px">
            {#each message.citations as c, i (i)}
              <CitationChip label={c.title || c.reference} kind={c.kind} onclick={() => oncitation?.(c)} />
            {/each}
          </div>
        </div>
      {/if}
    </div>
  </div>
{/if}

<style>
  .msg-row {
    display: flex;
    gap: 9px;
    width: 100%;
  }
  .msg-row.user {
    justify-content: flex-start;
    flex-direction: row-reverse;
  }
  .bubble {
    min-width: 0;
    padding: 10px 13px;
    border-radius: var(--radius-lg);
    font-size: var(--type-sm);
    line-height: 1.9;
    overflow-wrap: anywhere;
  }
  .user-bubble {
    max-width: 86%;
    background: var(--primary);
    color: var(--primary-foreground);
    white-space: pre-wrap;
    border-end-end-radius: var(--radius-sm);
  }
  .avatar {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 30px;
    height: 30px;
    flex-shrink: 0;
    border-radius: 50%;
    background: var(--primary-soft);
    color: var(--primary);
    margin-top: 2px;
  }
  .assistant-col {
    display: flex;
    flex-direction: column;
    gap: 6px;
    flex: 1;
    min-width: 0;
    align-items: flex-start;
  }
  .assistant-bubble {
    max-width: 100%;
    background: var(--surface-muted);
    color: var(--text);
    border-end-start-radius: var(--radius-sm);
  }
  .md-body {
    overflow-wrap: anywhere;
  }
  .md-body :global(p) {
    margin: 0 0 8px;
  }
  .md-body :global(p:last-child) {
    margin-bottom: 0;
  }
  .md-body :global(strong) {
    font-weight: 700;
  }
  .md-body :global(ul),
  .md-body :global(ol) {
    margin: 0 0 8px;
    padding-inline-start: 20px;
  }
  .md-body :global(blockquote) {
    margin: 6px 0;
    padding: 6px 10px;
    border-inline-start: 3px solid var(--primary);
    background: var(--primary-soft);
    border-radius: var(--radius-sm);
  }
  .md-body :global(code) {
    background: var(--surface);
    padding: 1px 5px;
    border-radius: 5px;
    font-size: 0.92em;
  }
  .thinking {
    display: inline-flex;
    align-items: center;
    gap: 4px;
    color: var(--text-muted);
  }
  .thinking i {
    width: 5px;
    height: 5px;
    border-radius: 50%;
    background: var(--primary);
    animation: pulse-dot 1.1s infinite ease-in-out;
  }
  .thinking i:nth-child(2) {
    animation-delay: 0.15s;
  }
  .thinking i:nth-child(3) {
    animation-delay: 0.3s;
  }
  @keyframes pulse-dot {
    0%,
    80%,
    100% {
      opacity: 0.25;
      transform: translateY(0);
    }
    40% {
      opacity: 1;
      transform: translateY(-2px);
    }
  }
  .cursor {
    display: inline-block;
    width: 7px;
    height: 14px;
    margin-inline-start: 2px;
    background: var(--primary);
    border-radius: 1px;
    animation: blink 0.9s steps(2, start) infinite;
    vertical-align: text-bottom;
  }
  @keyframes blink {
    50% {
      opacity: 0;
    }
  }
  .err-line {
    display: flex;
    align-items: center;
    gap: 6px;
    margin: 0;
    color: var(--danger);
    font-weight: 600;
  }
  .stopped-note {
    margin: 6px 0 0;
    font-size: var(--type-caption);
    color: var(--text-muted);
  }
  .tool-chips {
    display: flex;
    flex-wrap: wrap;
    gap: 5px;
    margin-bottom: 8px;
  }
  .tool-chip {
    display: inline-flex;
    align-items: center;
    gap: 4px;
    padding: 2px 8px;
    border-radius: var(--radius-pill);
    background: var(--surface);
    border: 1px solid var(--border);
    font-size: 11px;
    color: var(--text-muted);
    font-weight: 600;
  }
  .tool-chip.status-applied {
    color: var(--primary);
    border-color: var(--primary);
  }
  .tool-chip.status-failed {
    color: var(--danger);
    border-color: var(--danger);
  }
  .msg-actions {
    display: flex;
    gap: 8px;
    padding-inline-start: 2px;
  }
  .msg-actions .link-btn {
    display: inline-flex;
    align-items: center;
    gap: 4px;
    font-size: 11px;
  }
  .cites {
    display: flex;
    flex-direction: column;
    gap: 5px;
    width: 100%;
  }
  .cites-label {
    font-size: 11px;
    font-weight: 700;
    color: var(--text-muted);
  }
</style>
