<script lang="ts">
  import { ArrowUp, Sparkles } from "lucide-svelte";
  import { t } from "../../../lib/i18n";
  import { assistant } from "../../../lib/stores/assistant.svelte";
  import { hapticTick } from "../../../lib/platform/haptics";

  let text = $state("");

  function submit() {
    const q = text.trim();
    if (!q) return;
    hapticTick();
    text = "";
    assistant.ask(q);
  }
</script>

<form class="ask-card" onsubmit={(e) => { e.preventDefault(); submit(); }}>
  <div class="ask-icon" aria-hidden="true"><Sparkles size={18} strokeWidth={1.75} /></div>
  <label class="sr-only" for="home-ask">{t("home.askAi")}</label>
  <input
    id="home-ask"
    class="ask-input"
    type="text"
    bind:value={text}
    placeholder={t("home.askAiPlaceholder")}
    autocomplete="off"
  />
  <button type="submit" class="ask-send" aria-label={t("ai.send")} disabled={!text.trim()}>
    <ArrowUp size={18} strokeWidth={2} />
  </button>
</form>

<style>
  .ask-card {
    display: flex;
    align-items: center;
    gap: 10px;
    padding: 8px 8px 8px 14px;
    background: var(--surface);
    border: 1px solid var(--border);
    border-radius: var(--radius-lg);
    box-shadow: var(--shadow-sm);
    transition: border-color var(--transition-fast), box-shadow var(--transition-fast);
  }
  .ask-card:focus-within {
    border-color: var(--primary);
    box-shadow: 0 0 0 3px var(--primary-soft);
  }
  .ask-icon {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 32px;
    height: 32px;
    border-radius: var(--radius-md);
    background: var(--primary-soft);
    color: var(--primary);
    flex-shrink: 0;
  }
  .ask-input {
    flex: 1;
    min-width: 0;
    height: 40px;
    border: 0;
    background: transparent;
    outline: none;
    font-size: var(--type-sm);
    color: var(--text);
  }
  .ask-input::placeholder {
    color: var(--text-muted);
  }
  .ask-send {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 40px;
    height: 40px;
    flex-shrink: 0;
    border: 0;
    border-radius: var(--radius-md);
    background: var(--primary);
    color: var(--primary-foreground);
    transition: background var(--transition-fast), opacity var(--transition-fast);
  }
  .ask-send:hover {
    background: var(--primary-hover);
  }
  .ask-send:disabled {
    opacity: 0.45;
    cursor: not-allowed;
  }
</style>
