<script lang="ts">
  import { History, Plus, Settings, X } from "lucide-svelte";
  import { t } from "../../lib/i18n";
  import { app } from "../../lib/stores/app.svelte";
  import { assistant } from "../../lib/stores/assistant.svelte";
  import IconButton from "../../lib/ui/forms/IconButton.svelte";
  import ChatView from "./components/ChatView.svelte";
  import SessionHistoryModal from "./components/SessionHistoryModal.svelte";
  import { ChatController } from "./state/chat.svelte";

  const chat = new ChatController();
  let showHistory = $state(false);

  function goSettings(): void {
    assistant.close();
    app.navigate("ai.settings");
  }
</script>

<div class="drawer-ai">
  <header class="drawer-head">
    <div class="head-title">
      <span class="head-dot" aria-hidden="true"></span>
      <strong>{t("ai.assistant")}</strong>
    </div>
    <div class="row" style="gap:2px">
      <IconButton label={t("ai.newChat")} onclick={() => void chat.createSession()}>
        <Plus size={19} strokeWidth={1.75} />
      </IconButton>
      <IconButton label={t("ai.sessionHistory")} onclick={() => (showHistory = true)}>
        <History size={19} strokeWidth={1.75} />
      </IconButton>
      <IconButton label={t("ai.settings")} onclick={goSettings}>
        <Settings size={19} strokeWidth={1.75} />
      </IconButton>
      <IconButton label={t("ai.closeDrawer")} onclick={() => assistant.close()}>
        <X size={20} strokeWidth={1.75} />
      </IconButton>
    </div>
  </header>
  <div class="drawer-body">
    <ChatView {chat} compact={true} />
  </div>
  <SessionHistoryModal open={showHistory} {chat} onclose={() => (showHistory = false)} />
</div>

<style>
  .drawer-ai {
    display: flex;
    flex-direction: column;
    height: 100%;
    min-height: 0;
    background: var(--surface);
  }
  .drawer-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
    padding: 10px 8px 10px 16px;
    border-bottom: 1px solid var(--border);
    flex-shrink: 0;
  }
  .head-title {
    display: flex;
    align-items: center;
    gap: 8px;
    font-size: var(--type-h3);
    color: var(--text);
    min-width: 0;
  }
  .head-dot {
    width: 9px;
    height: 9px;
    border-radius: 50%;
    background: var(--primary);
    flex-shrink: 0;
  }
  .drawer-body {
    flex: 1;
    min-height: 0;
    display: flex;
    flex-direction: column;
  }
</style>
