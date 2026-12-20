// AI assistant view types.
import type { AICitation } from "../../lib/api/events";

export interface AIProvider {
  id: number;
  name: string;
  baseUrl: string;
  defaultModel: string;
  enabled: boolean;
  isKeyRoutePreset: boolean;
  hasKey: boolean;
  createdAt: string;
  updatedAt: string;
}

export interface AIModel {
  id: number;
  providerId: number;
  modelId: string;
  displayName: string;
  enabled: boolean;
  supportsTools: boolean;
  contextLimit: number;
  fetchedAt: string;
}

export interface AISessionSummary {
  id: number;
  title: string;
  providerId: number;
  model: string;
  autoApprove: boolean;
  createdAt: string;
  updatedAt: string;
  messageCount: number;
}

export interface AIChatMessage {
  id: number;
  sessionId: number;
  role: string;
  content: string;
  toolName?: string;
  toolArgs?: string;
  toolResult?: string;
  approvalStatus?: string;
  status?: string;
  citations?: AICitation[] | null;
  createdAt?: string;
  streaming?: boolean;
}

export interface AISessionDetail extends AISessionSummary {
  messages: AIChatMessage[];
}

export interface AIProviderTestResult {
  ok: boolean;
  modelCount: number;
  errorCode: string;
  message: string;
  checkedAt: string;
}

export interface AIAuditRow {
  id: number;
  actor: string;
  sessionId: number;
  toolName: string;
  module: string;
  kind: string;
  entityId: number;
  argsJson: string;
  beforeJson: string | null;
  afterJson: string | null;
  status: string;
  error: string;
  createdAt: string;
  undoneAt: string | null;
}

export interface ToolChip {
  toolName: string;
  kind: string;
  status: string;
  auditId?: number;
}
