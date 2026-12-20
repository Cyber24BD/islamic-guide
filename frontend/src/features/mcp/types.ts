// MCP server/client view types.

export interface McpStatus {
  available: boolean;
  running: boolean;
  port: number;
  url: string;
  error: string;
  readOnly: boolean;
  hasToken: boolean;
  tokenPrefix: string;
  clientName: string;
}

export interface McpTool {
  serverId: number;
  toolName: string;
  registeredName: string;
  description: string;
  enabled: boolean;
  readOnly: boolean;
  schema: Record<string, unknown>;
}

export interface McpServerRow {
  id: number;
  name: string;
  transport: string;
  command: string;
  args: string[] | null;
  env: Record<string, string> | null;
  cwd: string;
  url: string;
  headers: Record<string, string> | null;
  enabled: boolean;
  createdAt: string;
  updatedAt: string;
  tools: McpTool[];
}

export interface McpSyncResult {
  ok: boolean;
  message: string;
  toolCount: number;
  tools: McpTool[];
  checkedAt: string;
}

export interface McpCallLogRow {
  id: number;
  direction: string;
  serverName: string;
  toolName: string;
  status: string;
  durationMs: number;
  createdAt: string;
}
