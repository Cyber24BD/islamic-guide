// Per-view AI chat controller: loads providers/sessions, streams replies and approvals.
import {
  approveAI, createAISession, deleteAISession, getAISession, listAIProviders, listAISessions,
  pendingAIApprovals, sendAIMessage, stopAIMessage,
} from "../../../lib/api/ai";
import { errorText } from "../../../lib/api/errors";
import {
  onEvent, type AIApprovalPayload, type AIDeltaPayload, type AIDonePayload, type AIToolPayload,
} from "../../../lib/api/events";
import type { AIChatMessage, AIProvider, AISessionDetail, AISessionSummary, ToolChip } from "../types";

export class ChatController {
  providers = $state<AIProvider[]>([]);
  sessions = $state<AISessionSummary[]>([]);
  sessionId = $state(0);
  title = $state("");
  messages = $state<AIChatMessage[]>([]);
  approvals = $state<AIApprovalPayload[]>([]);
  tools = $state<ToolChip[]>([]);
  loading = $state(true);
  sending = $state(false);
  error = $state("");
  draft = $state("");

  private offs: (() => void)[] = [];
  private disposed = false;
  private started = false;

  async init(): Promise<void> {
    if (this.started) return;
    this.started = true;
    this.subscribe();
    this.loading = true;
    this.error = "";
    try {
      const [provs, sess] = await Promise.all([listAIProviders(), listAISessions(30)]);
      if (this.disposed) return;
      this.providers = provs as AIProvider[];
      this.sessions = sess as AISessionSummary[];
      if (this.sessions.length > 0) {
        await this.select(this.sessions[0].id);
      } else if (this.providers.length > 0) {
        await this.createSession();
      }
    } catch (e) {
      this.error = errorText(e);
    } finally {
      this.loading = false;
    }
  }

  dispose(): void {
    this.disposed = true;
    for (const off of this.offs) off();
    this.offs = [];
  }

  private subscribe(): void {
    this.offs.push(onEvent<AIDeltaPayload>("ai:delta", (p) => this.onDelta(p)));
    this.offs.push(onEvent<AIDonePayload>("ai:done", (p) => this.onDone(p)));
    this.offs.push(onEvent<AIToolPayload>("ai:tool", (p) => this.onTool(p)));
    this.offs.push(onEvent<AIApprovalPayload>("ai:approval-request", (p) => this.onApprovalRequest(p)));
    this.offs.push(
      onEvent<{ id: string; sessionId: number; approved: boolean }>("ai:approval-resolved", (p) => {
        if (p.sessionId !== this.sessionId) return;
        this.approvals = this.approvals.filter((a) => a.id !== p.id);
      }),
    );
  }

  private onDelta(p: AIDeltaPayload): void {
    if (p.sessionId !== this.sessionId) return;
    const idx = this.streamingIndex();
    if (idx < 0) return;
    this.messages = this.messages.map((m, i) => (i === idx ? { ...m, content: m.content + p.delta } : m));
  }

  private onDone(p: AIDonePayload): void {
    if (p.sessionId !== this.sessionId) return;
    const idx = this.streamingIndex();
    if (idx >= 0) {
      this.messages = this.messages.map((m, i) =>
        i === idx
          ? {
              ...m,
              content: p.content ?? m.content,
              status: p.error ? "error" : p.status ?? "done",
              citations: p.citations ?? [],
              streaming: false,
            }
          : m,
      );
    }
    this.sending = false;
    this.tools = [];
    this.approvals = [];
    void this.refreshSessions();
  }

  private onTool(p: AIToolPayload): void {
    if (p.sessionId !== this.sessionId) return;
    this.tools = [...this.tools, { toolName: p.toolName, kind: p.kind, status: p.status, auditId: p.auditId }];
  }

  private onApprovalRequest(p: AIApprovalPayload): void {
    if (p.sessionId !== this.sessionId) return;
    if (this.approvals.some((a) => a.id === p.id)) return;
    this.approvals = [...this.approvals, p];
    this.tools = this.tools.map((t) => (t.toolName === p.toolName && t.status === "pending" ? { ...t, status: "awaiting" } : t));
  }

  private streamingIndex(): number {
    for (let i = this.messages.length - 1; i >= 0; i--) {
      if (this.messages[i].role === "assistant" && this.messages[i].streaming) return i;
    }
    return -1;
  }

  private async refreshSessions(): Promise<void> {
    try {
      const list = (await listAISessions(30)) as AISessionSummary[];
      if (!this.disposed) this.sessions = list;
    } catch {
      /* keep list */
    }
  }

  async select(id: number): Promise<void> {
    this.error = "";
    this.sending = false;
    this.tools = [];
    this.approvals = [];
    try {
      const [detail, pending] = await Promise.all([getAISession(id), pendingAIApprovals(id)]);
      if (this.disposed) return;
      const d = detail as AISessionDetail;
      this.sessionId = d.id;
      this.title = d.title;
      this.messages = (d.messages ?? []).map((m) => ({ ...m, streaming: false }));
      this.approvals = pending as AIApprovalPayload[];
    } catch (e) {
      this.error = errorText(e);
    }
  }

  async createSession(): Promise<void> {
    this.error = "";
    try {
      const enabled = this.providers.find((p) => p.enabled) ?? this.providers[0];
      const s = (await createAISession({
        providerId: enabled?.id ?? 0,
        model: enabled?.defaultModel ?? "",
        autoApprove: false,
      })) as AISessionSummary;
      if (this.disposed) return;
      this.sessions = [s, ...this.sessions.filter((x) => x.id !== s.id)];
      this.sessionId = s.id;
      this.title = s.title;
      this.messages = [];
      this.approvals = [];
      this.tools = [];
      this.sending = false;
      this.draft = "";
    } catch (e) {
      this.error = errorText(e);
    }
  }

  async removeSession(id: number): Promise<void> {
    try {
      await deleteAISession(id);
      this.sessions = this.sessions.filter((s) => s.id !== id);
      if (id === this.sessionId) {
        if (this.sessions.length > 0) await this.select(this.sessions[0].id);
        else if (this.providers.length > 0) await this.createSession();
        else {
          this.sessionId = 0;
          this.messages = [];
          this.title = "";
        }
      }
    } catch (e) {
      this.error = errorText(e);
    }
  }

  async send(text?: string): Promise<void> {
    const content = (text ?? this.draft).trim();
    if (!content || this.sending) return;
    if (this.providers.length === 0) {
      this.error = "ai.enableProviderFirst";
      return;
    }
    if (!this.sessionId) await this.createSession();
    if (!this.sessionId) return;
    this.draft = "";
    this.error = "";
    this.sending = true;
    this.tools = [];
    const now = Date.now();
    const userMsg: AIChatMessage = { id: -now, sessionId: this.sessionId, role: "user", content, status: "done" };
    const streamMsg: AIChatMessage = {
      id: -(now + 1), sessionId: this.sessionId, role: "assistant", content: "", status: "streaming",
      citations: [], streaming: true,
    };
    this.messages = [...this.messages, userMsg, streamMsg];
    try {
      await sendAIMessage(this.sessionId, content, "");
    } catch (e) {
      this.error = errorText(e);
      this.sending = false;
      this.messages = this.messages.map((m) =>
        m.streaming ? { ...m, streaming: false, status: "error" } : m,
      );
    }
  }

  async stop(): Promise<void> {
    if (!this.sessionId || !this.sending) return;
    try {
      await stopAIMessage(this.sessionId);
    } catch {
      /* done event will settle the placeholder */
    }
  }

  async resolveApproval(id: string, approved: boolean): Promise<void> {
    this.approvals = this.approvals.filter((a) => a.id !== id);
    try {
      await approveAI(id, approved);
    } catch (e) {
      this.error = errorText(e);
      void this.select(this.sessionId);
    }
  }
}
