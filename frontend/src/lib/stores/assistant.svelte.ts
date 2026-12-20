// Cross-feature AI drawer state. The Home Ask-AI box uses this to hand a prompt
// to the AI feature without importing its internals.
import { viewport } from "../platform/viewport.svelte";
import { app } from "./app.svelte";

class AssistantStore {
  open = $state(false);
  pendingPrompt = $state("");
  /** Incremented whenever a new prompt is queued. */
  promptTick = $state(0);

  ask(prompt: string): void {
    this.pendingPrompt = prompt;
    this.promptTick++;
    if (viewport.isMobile) {
      app.navigate("ai.chat");
    } else {
      this.open = true;
    }
  }

  close(): void {
    this.open = false;
  }

  consumePrompt(): string {
    const p = this.pendingPrompt;
    this.pendingPrompt = "";
    return p;
  }
}

export const assistant = new AssistantStore();
