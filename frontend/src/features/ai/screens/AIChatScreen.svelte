<script lang="ts">
  import { History, Plus, Settings } from "lucide-svelte";
  import { t } from "../../../lib/i18n";
  import { app } from "../../../lib/stores/app.svelte";
  import IconButton from "../../../lib/ui/forms/IconButton.svelte";
  import PageHeader from "../../../lib/ui/layout/PageHeader.svelte";
  import ChatView from "../components/ChatView.svelte";
  import SessionHistoryModal from "../components/SessionHistoryModal.svelte";
  import { ChatController } from "../state/chat.svelte";

  const chat = new ChatController();
  let showHistory = $state(false);

  function openSettings(): void {
    app.navigate("ai.settings");
  }
</script>

<div class="ai-screen">
  <div class="ai-head">
    <PageHeader title={t("ai.assistant")} subtitle={chat.title || t("ai.emptyTitle")}>
      {#snippet actions()}
        <IconButton label={t("ai.newChat")} onclick={() => void chat.createSession()}>
          <Plus size={20} strokeWidth={1.75} />
        </IconButton>
        <IconButton label={t("ai.sessionHistory")} onclick={() => (showHistory = true)}>
          <History size={20} strokeWidth={1.75} />
        </IconButton>
        <IconButton label={t("ai.settings")} onclick={openSettings}>
          <Settings size={20} strokeWidth={1.75} />
        </IconButton>
      {/snippet}
    </PageHeader>
  </div>

  <div class="ai-body">
    <ChatView {chat} />
  </div>

  <SessionHistoryModal open={showHistory} {chat} onclose={() => (showHistory = false)} />
</div>

<style>
  .ai-screen {
    display: flex;
    flex-direction: column;
    height: 100%;
    min-height: 0;
  }
  .ai-head {
    flex-shrink: 0;
    padding: 16px 20px 0;
    max-width: 920px;
    width: 100%;
    margin: 0 auto;
  }
  .ai-body {
    flex: 1;
    min-height: 0;
    display: flex;
    flex-direction: column;
    width: 100%;
    max-width: 920px;
    margin: 0 auto;
    padding-bottom: 4px;
  }
  @media (max-width: 599px) {
    .ai-head {
      padding: 12px 14px 0;
    }
  }
</style>
