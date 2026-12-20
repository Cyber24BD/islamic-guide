// Typed wrappers over Wails events + the mock-event fallback used in preview.
import { inWails } from "./client";

export interface ChangedPayload {
  module: string;
  action: string;
  ids?: number[];
}
export interface AIApprovalPayload {
  id: string;
  sessionId: number;
  toolName: string;
  kind: string;
  title: string;
  summary: string;
  args?: Record<string, unknown>;
}
export interface AIDeltaPayload {
  sessionId: number;
  delta: string;
}
export interface AIToolPayload {
  sessionId: number;
  toolName: string;
  kind: string;
  status: string;
  result?: unknown;
  error?: string;
  auditId?: number;
}
export interface AICitation {
  kind: string;
  title: string;
  reference: string;
  snippet: string;
  route: string;
  params?: Record<string, unknown>;
}
export interface AIDonePayload {
  sessionId: number;
  messageId?: number;
  content?: string;
  citations?: AICitation[];
  status?: string;
  error?: string;
}
export interface BackupProgressPayload {
  runId: number;
  stage: string;
  percent: number;
  message?: string;
}
export interface ContentProgressPayload {
  operation: string;
  current: number;
  total: number;
  percent: number;
  message?: string;
  done: boolean;
  error?: string;
}
export interface ReminderPayload {
  module: string;
  entityId: number;
  title: string;
  body: string;
  dueDate?: string;
  dueTime?: string;
}
export interface ServerStatusPayload {
  running: boolean;
  port: number;
  url?: string;
  error?: string;
}
export interface AudioProgressPayload {
  reciterId: string;
  surahId: number;
  current: number;
  total: number;
  percent: number;
  done: boolean;
  error?: string;
}
export interface TrackerEventPayload {
  mode?: string;
  action: string;
  cycleId?: number;
  completedSurahs?: number;
  khatmCompleted?: boolean;
}

const MOCK_EVENT = "ig:event";

/** Subscribes to a backend event. Returns an unsubscribe function. */
export function onEvent<T = unknown>(name: string, handler: (payload: T) => void): () => void {
  if (inWails()) {
    let off: (() => void) | null = null;
    let cancelled = false;
    void import("@wailsio/runtime").then((mod) => {
      if (cancelled) return;
      const events = mod.Events as unknown as {
        On: (n: string, cb: (ev: { data: unknown }) => void) => () => void;
      };
      off = events.On(name, (ev) => handler(ev.data as T));
    });
    return () => {
      cancelled = true;
      if (off) off();
    };
  }
  const listener = (ev: Event) => {
    const detail = (ev as CustomEvent<{ name: string; payload: unknown }>).detail;
    if (detail && detail.name === name) handler(detail.payload as T);
  };
  window.addEventListener(MOCK_EVENT, listener);
  return () => window.removeEventListener(MOCK_EVENT, listener);
}

/** Emits a mock event (no-op in Wails). Used by the in-browser mock backend. */
export function emitMockEvent(name: string, payload: unknown): void {
  if (typeof window === "undefined") return;
  window.dispatchEvent(new CustomEvent(MOCK_EVENT, { detail: { name, payload } }));
}
