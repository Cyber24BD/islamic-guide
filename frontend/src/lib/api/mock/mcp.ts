// Mock handlers: MCP local server and external MCP client settings.
import { emit, emitChanged, nowISO, settings } from "./state";
import { getMcpRuntime, setMcpRuntime } from "./system";

type Handler = (args: any[]) => unknown | Promise<unknown>;
// ---------- MCP ----------
let mcpToken = "ig_live_7c41f0a9e2b84d6fa1c3";
interface ExtServer {
  id: number; name: string; transport: string; command: string; args: string[] | null; env: Record<string, string> | null;
  cwd: string; url: string; headers: Record<string, string> | null; enabled: boolean; createdAt: string; updatedAt: string;
  tools: { serverId: number; toolName: string; registeredName: string; description: string; enabled: boolean; readOnly: boolean; schema: Record<string, unknown> }[];
}

const mcpServers: ExtServer[] = [
  {
    id: 1, name: "time", transport: "http", command: "", args: null, env: null, cwd: "", url: "http://127.0.0.1:8090/mcp", headers: null, enabled: true, createdAt: nowISO(), updatedAt: nowISO(),
    tools: [
      { serverId: 1, toolName: "get_current_time", registeredName: "mcp_time_get_current_time", description: "বর্তমান সময় ও সময় অঞ্চল জানায়।", enabled: true, readOnly: true, schema: { type: "object", properties: { timezone: { type: "string" } } } },
      { serverId: 1, toolName: "convert_time", registeredName: "mcp_time_convert_time", description: "দুই সময় অঞ্চলের মধ্যে সময় রূপান্তর করে।", enabled: true, readOnly: true, schema: { type: "object", properties: {} } },
    ],
  },
  {
    id: 2, name: "filesystem", transport: "stdio", command: "npx", args: ["-y", "@modelcontextprotocol/server-filesystem", "."], env: null, cwd: "", url: "", headers: null, enabled: false, createdAt: nowISO(), updatedAt: nowISO(), tools: [],
  },
];
let nextServer = 10;
const callLog = [
  { id: 3, direction: "client", serverName: "time", toolName: "get_current_time", status: "ok", durationMs: 18, createdAt: nowISO() },
  { id: 2, direction: "server", serverName: "claude-desktop", toolName: "search_quran", status: "ok", durationMs: 42, createdAt: new Date(Date.now() - 3600000).toISOString() },
  { id: 1, direction: "server", serverName: "claude-desktop", toolName: "list_tools", status: "ok", durationMs: 3, createdAt: new Date(Date.now() - 7200000).toISOString() },
];
let nextLog = 10;
let mcpError = "";

function mcpStatus() {
  const rt = getMcpRuntime();
  return {
    available: true, running: rt.running, port: rt.port, url: `http://127.0.0.1:${rt.port}/mcp`, error: mcpError,
    readOnly: settings.mcp_read_only === "1", hasToken: mcpToken.length > 0, tokenPrefix: mcpToken.slice(0, 8),
    clientName: settings.mcp_client_name ?? "Islamic Guide",
  };
}

function pushStatus(): void {
  const st = mcpStatus();
  emit("server:status", { running: st.running, port: st.port, url: st.url, error: st.error });
}

function serverToolsFor(srv: ExtServer) {
  if (srv.name === "time") {
    return [
      { serverId: srv.id, toolName: "get_current_time", registeredName: `mcp_${srv.name}_get_current_time`, description: "বর্তমান সময় ও সময় অঞ্চল জানায়।", enabled: true, readOnly: true, schema: { type: "object", properties: {} } },
      { serverId: srv.id, toolName: "list_timezones", registeredName: `mcp_${srv.name}_list_timezones`, description: "উপলব্ধ সময় অঞ্চলের তালিকা দেয়।", enabled: true, readOnly: true, schema: { type: "object", properties: {} } },
    ];
  }
  return [
    { serverId: srv.id, toolName: "ping", registeredName: `mcp_${srv.name}_ping`, description: `${srv.name} সার্ভারের সাথে সংযোগ পরীক্ষা করে।`, enabled: true, readOnly: true, schema: { type: "object", properties: {} } },
    { serverId: srv.id, toolName: "run", registeredName: `mcp_${srv.name}_run`, description: `${srv.name} সার্ভারে একটি কাজ চালায়।`, enabled: true, readOnly: false, schema: { type: "object", properties: {} } },
  ];
}

function normalizeServerInput(inp: any) {
  const name = String(inp?.name ?? "").trim();
  const transport = inp?.transport === "http" ? "http" : "stdio";
  if (!name) throw new Error("mcp: validation name is required");
  if (transport === "stdio" && !String(inp?.command ?? "").trim()) throw new Error("mcp: validation command is required");
  if (transport === "http" && !String(inp?.url ?? "").trim()) throw new Error("mcp: validation url is required");
  return {
    name, transport, command: String(inp?.command ?? ""), args: Array.isArray(inp?.args) ? inp.args.map(String) : null,
    env: inp?.env && typeof inp.env === "object" ? inp.env : null, cwd: String(inp?.cwd ?? ""), url: String(inp?.url ?? ""),
    headers: inp?.headers && typeof inp.headers === "object" ? inp.headers : null, enabled: inp?.enabled !== false,
  };
}

export const mcpHandlers: Record<string, Handler> = {
  "MCPService.Status": () => mcpStatus(),
  "MCPService.StartServer": () => {
    const rt = getMcpRuntime();
    try {
      const port = Number(settings.mcp_port ?? rt.port) || rt.port;
      setMcpRuntime(true, port);
      mcpError = "";
      pushStatus();
      return mcpStatus();
    } catch {
      mcpError = "port already in use";
      pushStatus();
      throw new Error("mcp: address already in use");
    }
  },
  "MCPService.StopServer": () => {
    const rt = getMcpRuntime();
    setMcpRuntime(false, rt.port);
    mcpError = "";
    pushStatus();
    return mcpStatus();
  },
  "MCPService.RestartServer": () => {
    const rt = getMcpRuntime();
    setMcpRuntime(true, rt.port);
    mcpError = "";
    pushStatus();
    return mcpStatus();
  },
  "MCPService.SetPort": ([port]) => {
    const p = Number(port);
    if (!Number.isInteger(p) || p < 1024 || p > 65535) throw new Error("mcp: validation port must be 1024-65535");
    if (p === 11437) throw new Error("mcp: address already in use");
    settings.mcp_port = String(p);
    const rt = getMcpRuntime();
    setMcpRuntime(rt.running, p);
    pushStatus();
    return mcpStatus();
  },
  "MCPService.SetReadOnly": ([enabled]) => {
    settings.mcp_read_only = enabled ? "1" : "0";
    emitChanged("mcp", "settings");
    return mcpStatus();
  },
  "MCPService.RevealToken": () => mcpToken,
  "MCPService.RotateToken": () => {
    const bytes = new Uint8Array(24);
    if (typeof crypto !== "undefined" && crypto.getRandomValues) crypto.getRandomValues(bytes);
    else for (let i = 0; i < bytes.length; i++) bytes[i] = Math.floor(Math.random() * 256);
    mcpToken = `ig_live_${Array.from(bytes, (b) => b.toString(16).padStart(2, "0")).join("")}`;
    emitChanged("mcp", "token");
    return mcpToken;
  },
  "MCPService.ListServers": () => mcpServers.map((s) => ({ ...s })),
  "MCPService.GetServer": ([id]) => {
    const s = mcpServers.find((x) => x.id === Number(id));
    if (!s) throw new Error("mcp: server not found");
    return { ...s };
  },
  "MCPService.CreateServer": ([inp]) => {
    const data = normalizeServerInput(inp);
    const s: ExtServer = { id: nextServer++, ...data, createdAt: nowISO(), updatedAt: nowISO(), tools: [] };
    mcpServers.push(s);
    emitChanged("mcp", "server-created", [s.id]);
    return { ...s };
  },
  "MCPService.UpdateServer": ([id, inp]) => {
    const s = mcpServers.find((x) => x.id === Number(id));
    if (!s) throw new Error("mcp: server not found");
    const data = normalizeServerInput(inp);
    Object.assign(s, data, { updatedAt: nowISO() });
    emitChanged("mcp", "server-updated", [s.id]);
    return { ...s };
  },
  "MCPService.DeleteServer": ([id]) => {
    const i = mcpServers.findIndex((x) => x.id === Number(id));
    if (i < 0) throw new Error("mcp: server not found");
    mcpServers.splice(i, 1);
    emitChanged("mcp", "server-deleted", [Number(id)]);
    return null;
  },
  "MCPService.SyncServer": ([id]) => {
    const s = mcpServers.find((x) => x.id === Number(id));
    if (!s) throw new Error("mcp: server not found");
    if (!s.enabled) throw new Error("mcp: server is disabled");
    const tools = serverToolsFor(s);
    s.tools = tools;
    s.updatedAt = nowISO();
    nextLog += 1;
    callLog.unshift({ id: nextLog, direction: "client", serverName: s.name, toolName: "list_tools", status: "ok", durationMs: 24 + Math.floor(Math.random() * 30), createdAt: nowISO() });
    emitChanged("mcp", "server-synced", [s.id]);
    return { ok: true, message: `সিঙ্ক সফল হয়েছে — ${tools.length}টি টুল পাওয়া গেছে।`, toolCount: tools.length, tools, checkedAt: nowISO() };
  },
  "MCPService.ListServerTools": ([id]) => {
    const s = mcpServers.find((x) => x.id === Number(id));
    return s ? s.tools.map((t) => ({ ...t })) : [];
  },
  "MCPService.SetToolEnabled": ([serverId, toolName, enabled]) => {
    const s = mcpServers.find((x) => x.id === Number(serverId));
    const t = s?.tools.find((x) => x.toolName === String(toolName));
    if (!s || !t) throw new Error("mcp: tool not found");
    t.enabled = Boolean(enabled);
    emitChanged("mcp", "tool-updated", [s.id]);
    return null;
  },
  "MCPService.ListCallLog": ([limit]) => callLog.slice(0, Number(limit) || 50),
};
