<script lang="ts">
  import { onMount } from "svelte";
  import { ArrowUp, CircleAlert, Settings, ShieldAlert, Sparkles, Square, X } from "lucide-svelte";
  import { t } from "../../../lib/i18n";
  import { app } from "../../../lib/stores/app.svelte";
  import { assistant } from "../../../lib/stores/assistant.svelte";
  import Button from "../../../lib/ui/forms/Button.svelte";
  import type { RouteParams } from "../../../lib/routing/types";
  import type { AICitation } from "../../../lib/api/events";
  import MessageBubble from "./MessageBubble.svelte";
  import type { ChatController } from "../state/chat.svelte";

  interface Props {
    chat: ChatController;
    compact?: boolean;
  }

  let { chat, compact = false }: Props = $props();

  let scroller = $state<HTMLDivElement | null>(null);
  let inputEl = $state<HTMLTextAreaElement | null>(null);
  let consumedTick = 0;

  const examples = $derived([t("ai.example1"), t("ai.example2"), t("ai.example3")]);
  const lastLen = $derived(chat.messages.length > 0 ? chat.messages[chat.messages.length - 1].content.length : 0);

  $effect(() => {
    const count = chat.messages.length;
    void lastLen;
    if (scroller) {
      requestAnimationFrame(() => {
        if (scroller) scroller.scrollTop = scroller.scrollHeight;
      });
    }
    void count;
  });

  // Hand off prompts queued from other screens (e.g. the Home ask box).
  $effect(() => {
    const tick = assistant.promptTick;
    if (tick === consumedTick) return;
    if (tick > 0 && !chat.loading) {
      consumedTick = tick;
      const prompt = assistant.consumePrompt();
      if (prompt) void chat.send(prompt);
    }
  });

  onMount(() => {
    void chat.init().then(() => {
      const prompt = assistant.consumePrompt();
      if (prompt) {
        consumedTick = assistant.promptTick;
        void chat.send(prompt);
      } else {
        consumedTick = assistant.promptTick;
      }
    });
    return () => chat.dispose();
  });

  function submit(): void {
    if (chat.sending) return;
    const text = chat.draft.trim();
    if (!text) return;
    void chat.send(text);
  }

  function onKey(e: KeyboardEvent): void {
    if (e.key === "Enter" && !e.shiftKey && !e.isComposing) {
      e.preventDefault();
      submit();
    }
  }

  function useExample(text: string): void {
    void chat.send(text);
  }

  function openCitation(c: AICitation): void {
    app.navigate(c.route, (c.params ?? {}) as RouteParams);
    if (assistant.open) assistant.close();
  }

  function goSettings(): void {
    if (assistant.open) assistant.close();
    app.navigate("ai.settings");
  }

  async function reject(id: string): Promise<void> {
    await chat.resolveApproval(id, false);
  }

  async function approve(id: string): Promise<void> {
    await chat.resolveApproval(id, true);
  }

  function errorMessage(raw: string): string {
    return raw.startsWith("ai.") ? t(raw) : raw;
  }
</script>

<div class="chat-view {compact ? 'compact' : ''}">
  {#if chat.loading}
    <div class="chat-center">
      <span class="thinking"><i></i><i></i><i></i> {t("common.loading")}</span>
    </div>
  {:else if chat.providers.length === 0}
    <div class="chat-center">
      <div class="card setup-card">
        <span class="icon-box"><Sparkles size={20} strokeWidth={1.75} /></span>
        <h2 class="setup-title">{t("ai.setupTitle")}</h2>
        <p class="hint" style="margin:0">{t("ai.setupText")}</p>
        <Button onclick={goSettings}><Settings size={15} strokeWidth={1.75} />{t("ai.goToAiSettings")}</Button>
      </div>
    </div>
  {:else}
    <div class="chat-scroll" bind:this={scroller}>
      {#if chat.messages.length === 0}
        <div class="chat-empty">
          <span class="empty-medallion"><Sparkles size={24} strokeWidth={1.75} /></span>
          <h2 class="empty-title">{t("ai.emptyTitle")}</h2>
          <p class="hint" style="margin:0;max-width:420px">{t("ai.emptyText")}</p>
          <div class="example-list">
            {#each examples as ex (ex)}
              <button type="button" class="example-chip" onclick={() => useExample(ex)}>{ex}</button>
            {/each}
          </div>
        </div>
      {:else}
        <div class="messages">
          {#each chat.messages as m (m.id)}
            <MessageBubble
              message={m}
              tools={m.streaming ? chat.tools : []}
              oncitation={openCitation}
            />
          {/each}
        </div>
      {/if}
    </div>

    {#if chat.error}
      <div class="error-bar" role="alert">
        <CircleAlert size={15} strokeWidth={1.75} />
        <span class="grow">{errorMessage(chat.error)}</span>
        <button type="button" class="icon-btn" aria-label={t("common.close")} onclick={() => (chat.error = "")}>
          <X size={15} strokeWidth={1.75} />
        </button>
      </div>
    {/if}

    {#if chat.approvals.length > 0}
      <div class="approval-stack">
        {#each chat.approvals as a (a.id)}
          <article class="approval-card" role="alertdialog" aria-label={t("ai.approvalTitle")}>
            <div class="row" style="gap:8px;align-items:flex-start">
              <span class="approval-icon {a.kind === 'delete' ? 'danger' : ''}">
                <ShieldAlert size={17} strokeWidth={1.75} />
              </span>
              <div class="grow">
                <strong class="approval-title">{a.kind === "delete" ? t("ai.approveDelete") : t("ai.approveWrite")}</strong>
                <p class="approval-sum" style="margin:2px 0 0">{a.summary || a.title || t("ai.approvalSummaryFallback")}</p>
                {#if a.args}
                  <code class="approval-args">{JSON.stringify(a.args)}</code>
                {/if}
              </div>
            </div>
            <div class="row" style="gap:6px;justify-content:flex-end">
              <Button variant="secondary" size="sm" onclick={() => void reject(a.id)}>{t("ai.reject")}</Button>
              <Button variant={a.kind === "delete" ? "danger" : "primary"} size="sm" onclick={() => void approve(a.id)}>{t("ai.approve")}</Button>
            </div>
          </article>
        {/each}
      </div>
    {/if}

    <form class="composer" onsubmit={(e) => { e.preventDefault(); submit(); }}>
      <textarea
        bind:this={inputEl}
        class="composer-input"
        rows="1"
        bind:value={chat.draft}
        placeholder={t("ai.placeholder")}
        aria-label={t("ai.placeholder")}
        onkeydown={onKey}
      ></textarea>
      {#if chat.sending}
        <button type="button" class="send-btn stop" aria-label={t("ai.stop")} title={t("ai.stop")} onclick={() => void chat.stop()}>
          <Square size={16} strokeWidth={2.2} />
        </button>
      {:else}
        <button type="submit" class="send-btn" aria-label={t("ai.send")} title={t("ai.send")} disabled={!chat.draft.trim()}>
          <ArrowUp size={18} strokeWidth={2.2} />
        </button>
      {/if}
    </form>
    <p class="disclaimer">{t("ai.disclaimer")}</p>
  {/if}
</div>

<style>
  .chat-view {
    display: flex;
    flex-direction: column;
    flex: 1;
    min-height: 0;
    height: 100%;
  }
  .chat-center {
    flex: 1;
    display: flex;
    align-items: center;
    justify-content: center;
    padding: 24px;
  }
  .thinking {
    display: inline-flex;
    align-items: center;
    gap: 5px;
    color: var(--text-muted);
    font-size: var(--type-sm);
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
    }
    40% {
      opacity: 1;
    }
  }
  .setup-card {
    display: flex;
    flex-direction: column;
    align-items: center;
    text-align: center;
    gap: 10px;
    max-width: 420px;
    padding: 24px 20px;
  }
  .setup-title {
    margin: 0;
    font-size: var(--type-h3);
    font-weight: 700;
  }
  .chat-scroll {
    flex: 1;
    min-height: 0;
    overflow-y: auto;
    padding: 14px 16px;
    overscroll-behavior: contain;
  }
  .compact .chat-scroll {
    padding: 12px;
  }
  .chat-empty {
    display: flex;
    flex-direction: column;
    align-items: center;
    text-align: center;
    gap: 8px;
    padding: 28px 8px;
  }
  .empty-medallion {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 54px;
    height: 54px;
    border-radius: 50%;
    background: var(--primary-soft);
    color: var(--primary);
    margin-bottom: 4px;
  }
  .empty-title {
    margin: 0;
    font-size: var(--type-h2);
    font-weight: 700;
  }
  .example-list {
    display: flex;
    flex-direction: column;
    gap: 7px;
    width: 100%;
    max-width: 420px;
    margin-top: 10px;
  }
  .example-chip {
    padding: 9px 12px;
    border-radius: var(--radius-lg);
    border: 1px solid var(--border);
    background: var(--surface);
    color: var(--text);
    font-size: var(--type-sm);
    text-align: start;
    line-height: 1.7;
    transition: border-color var(--transition-fast), background var(--transition-fast);
  }
  .example-chip:hover {
    border-color: var(--primary);
    background: var(--primary-soft);
    color: var(--primary);
  }
  .messages {
    display: flex;
    flex-direction: column;
    gap: 14px;
    max-width: 860px;
    margin: 0 auto;
  }
  .error-bar {
    display: flex;
    align-items: center;
    gap: 8px;
    margin: 0 12px 8px;
    padding: 7px 8px 7px 12px;
    border-radius: var(--radius-md);
    background: var(--danger-soft);
    color: var(--danger);
    font-size: var(--type-caption);
    font-weight: 600;
  }
  .approval-stack {
    display: flex;
    flex-direction: column;
    gap: 8px;
    padding: 0 12px 8px;
    max-height: 45%;
    overflow-y: auto;
  }
  .approval-card {
    display: flex;
    flex-direction: column;
    gap: 9px;
    padding: 11px 12px;
    border-radius: var(--radius-lg);
    border: 1px solid var(--accent);
    background: var(--accent-soft);
  }
  .approval-icon {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 32px;
    height: 32px;
    flex-shrink: 0;
    border-radius: 9px;
    background: var(--surface);
    color: var(--accent-foreground);
  }
  .approval-icon.danger {
    color: var(--danger);
  }
  .approval-title {
    font-size: var(--type-sm);
    font-weight: 700;
  }
  .approval-sum {
    font-size: var(--type-caption);
    color: var(--text-muted);
    line-height: 1.7;
  }
  .approval-args {
    display: block;
    margin-top: 6px;
    padding: 5px 8px;
    border-radius: var(--radius-sm);
    background: var(--surface);
    font-size: 11px;
    color: var(--text-muted);
    overflow-x: auto;
    white-space: nowrap;
  }
  .composer {
    display: flex;
    align-items: flex-end;
    gap: 8px;
    margin: 0 12px;
    padding: 6px 6px 6px 12px;
    border: 1px solid var(--border);
    border-radius: var(--radius-xl);
    background: var(--surface);
    flex-shrink: 0;
  }
  .composer:focus-within {
    border-color: var(--primary);
    box-shadow: 0 0 0 3px var(--primary-soft);
  }
  .composer-input {
    flex: 1;
    min-width: 0;
    min-height: 36px;
    max-height: 132px;
    padding: 7px 0;
    border: 0;
    background: transparent;
    resize: none;
    font-size: var(--type-sm);
    line-height: 1.7;
    outline: none;
    field-sizing: content;
  }
  .send-btn {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 38px;
    height: 38px;
    flex-shrink: 0;
    border: 0;
    border-radius: 50%;
    background: var(--primary);
    color: var(--primary-foreground);
    transition: opacity var(--transition-fast), background var(--transition-fast);
  }
  .send-btn:hover:not(:disabled) {
    background: var(--primary-hover);
  }
  .send-btn:disabled {
    opacity: 0.45;
    cursor: default;
  }
  .send-btn.stop {
    background: var(--danger);
    color: var(--surface);
  }
  .disclaimer {
    margin: 6px 16px 10px;
    text-align: center;
    font-size: 11px;
    color: var(--text-muted);
    line-height: 1.6;
    flex-shrink: 0;
  }
</style>
