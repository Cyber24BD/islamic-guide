// Mock handlers: AI assistant (providers, sessions, streaming, approvals, audit) and MCP settings.
import type { AIApprovalPayload, AICitation } from "../events";
import { nowISO, emit, emitChanged, settings, sleep, today } from "./state";
import { getMcpRuntime, setMcpRuntime } from "./system";

type Handler = (args: any[]) => unknown | Promise<unknown>;

// ---------- AI providers ----------
interface Provider { id: number; name: string; baseUrl: string; defaultModel: string; enabled: boolean; isKeyRoutePreset: boolean; hasKey: boolean; createdAt: string; updatedAt: string }
interface Model { id: number; providerId: number; modelId: string; displayName: string; enabled: boolean; supportsTools: boolean; contextLimit: number; fetchedAt: string }

const providers: Provider[] = [
  { id: 1, name: "KeyRoute", baseUrl: "http://127.0.0.1:11435/v1", defaultModel: "auto", enabled: true, isKeyRoutePreset: true, hasKey: true, createdAt: nowISO(), updatedAt: nowISO() },
  { id: 2, name: "OpenAI", baseUrl: "https://api.openai.com/v1", defaultModel: "gpt-4o-mini", enabled: false, isKeyRoutePreset: false, hasKey: false, createdAt: nowISO(), updatedAt: nowISO() },
];
const keys: Record<number, string> = { 1: "sk-keyroute-demo" };
const models: Model[] = [
  { id: 1, providerId: 1, modelId: "auto", displayName: "KeyRoute Auto", enabled: true, supportsTools: true, contextLimit: 128000, fetchedAt: nowISO() },
  { id: 2, providerId: 1, modelId: "keyroute-pro", displayName: "KeyRoute Pro", enabled: true, supportsTools: true, contextLimit: 128000, fetchedAt: nowISO() },
  { id: 3, providerId: 1, modelId: "keyroute-fast", displayName: "KeyRoute Fast", enabled: true, supportsTools: true, contextLimit: 32000, fetchedAt: nowISO() },
];
let nextProvider = 10;
let nextModel = 20;

function providerOrThrow(id: number): Provider {
  const p = providers.find((x) => x.id === id);
  if (!p) throw new Error("ai: provider not found");
  return p;
}

function defaultModelsFor(p: Provider): Model[] {
  const ids: [string, string][] = /11435/.test(p.baseUrl)
    ? [["auto", "KeyRoute Auto"], ["keyroute-pro", "KeyRoute Pro"], ["keyroute-fast", "KeyRoute Fast"]]
    : [["gpt-4o-mini", "GPT-4o mini"], ["gpt-4o", "GPT-4o"], ["o4-mini", "o4-mini"]];
  return ids.map(([modelId, displayName]) => ({
    id: nextModel++, providerId: p.id, modelId, displayName, enabled: true, supportsTools: true, contextLimit: 128000, fetchedAt: nowISO(),
  }));
}

// ---------- AI sessions ----------
interface Msg {
  id: number; sessionId: number; role: string; content: string; toolCallId?: string; toolName?: string;
  toolArgs?: string; toolResult?: string; approvalStatus?: string; status?: string; citations?: AICitation[] | null; createdAt: string;
}
interface Session { id: number; title: string; providerId: number; model: string; autoApprove: boolean; createdAt: string; updatedAt: string }

const sessions: Session[] = [];
const messages: Msg[] = [];
let nextSession = 1;
let nextMessage = 1;

function addMessage(sessionId: number, role: string, content: string, extra: Partial<Msg> = {}): Msg {
  const m: Msg = { id: nextMessage++, sessionId, role, content, status: "done", approvalStatus: "none", createdAt: nowISO(), ...extra };
  messages.push(m);
  return m;
}

// Seed a sample conversation for the preview.
{
  const now = nowISO();
  sessions.push({ id: nextSession++, title: "সকালের আযকার সম্পর্কে", providerId: 1, model: "auto", autoApprove: false, createdAt: now, updatedAt: now });
  addMessage(1, "user", "সকালে পড়ার গুরুত্বপূর্ণ দুআ কোনগুলো?");
  addMessage(1, "assistant", "সকালের অন্যতম গুরুত্বপূর্ণ আযকার হলো **সাইয়্যিদুল ইস্তিগফার** ও সকাল-সন্ধ্যার মাসনুন দুআ।\n\nনিয়মিত পড়ার জন্য নিচের দুআটি দেখুন।", {
    citations: [{ kind: "dua", title: "সাইয়্যিদুল ইস্তিগফার", reference: "বুখারি ৬৩০৬", snippet: "اللَّهُمَّ أَنْتَ رَبِّي لَا إِلَهَ إِلَّا أَنْتَ", route: "duas", params: { duaId: 3, categoryId: 1 } }],
  });
}

function sessionOut(s: Session) {
  return { ...s, messageCount: messages.filter((m) => m.sessionId === s.id).length };
}

function sessionDetail(id: number) {
  const s = sessions.find((x) => x.id === id);
  if (!s) throw new Error("ai: session not found");
  return { ...sessionOut(s), messages: messages.filter((m) => m.sessionId === id).map((m) => ({ ...m })) };
}

function touchSession(id: number): void {
  const s = sessions.find((x) => x.id === id);
  if (s) s.updatedAt = nowISO();
}

// ---------- Streaming + approvals ----------
const streaming = new Set<number>();
const stopFlags = new Set<number>();
interface PendingApproval { payload: AIApprovalPayload; resolve: (v: boolean | null) => void }
const pending = new Map<string, PendingApproval>();
let nextReq = 1;
const audit: {
  id: number; actor: string; sessionId: number; toolName: string; module: string; kind: string; entityId: number;
  argsJson: string; beforeJson: string | null; afterJson: string | null; status: string; error: string; createdAt: string; undoneAt: string | null;
}[] = [];
let nextAudit = 1;

const WRITE_INTENT = /(টিক|চিহ্নিত|mark|সম্পন্ন কর|লিখে রাখ|যোগ কর)/i;
const PRAYER_INTENT = /(নামাজ|ফজর|যোহর|আসর|মাগরিব|এশা|ওজু|ওজু|তিলাওয়াত|ইবাদত)/;

function replyFor(text: string): { content: string; citations: AICitation[] } {
  const t = text.toLowerCase();
  if (/দুআ|দুয়া|আযকার/.test(t)) {
    return {
      content: "কুরআন ও সহিহ হাদিসে সকাল-সন্ধ্যার অনেক দুআ বর্ণিত হয়েছে। সকালে ঘুম থেকে উঠে ও সন্ধ্যায় প্রবেশের সময় **আল্লাহুম্মা বিকা আমসাইনা...** এবং **সাইয়্যিদুল ইস্তিগফার** পড়া উচিত।\n\nনিচের উৎসগুলো দেখে নিতে পারেন।",
      citations: [
        { kind: "dua", title: "সকালের আযকার", reference: "তিরমিজি ৩৩৯১", snippet: "اللَّهُمَّ بِكَ أَصْبَحْنَا", route: "duas", params: { duaId: 1, categoryId: 1 } },
        { kind: "dua", title: "সাইয়্যিদুল ইস্তিগফার", reference: "বুখারি ৬৩০৬", snippet: "اللَّهُمَّ أَنْتَ رَبِّي", route: "duas", params: { duaId: 3, categoryId: 1 } },
      ],
    };
  }
  if (/নামাজ|ওয়াক্ত|ওয়াক্ত|ফজর|যোহর|আসর|মাগরিব|এশা/.test(t)) {
    return {
      content: "আজকের নামাজের সময়সূচি নামাজ পাতায় দেখতে পাবেন। পাঁচ ওয়াক্ত নামাজ সময়মতো আদায় করা ঈমানের গুরুত্বপূর্ণ অংশ।\n\nপ্রতি ওয়াক্তের আগে প্রস্তুতি নেওয়ার জন্য রিমাইন্ডার চালু করে রাখতে পারেন।",
      citations: [{ kind: "prayer", title: "নামাজের সময়সূচি", reference: "ঢাকা", snippet: "আজকের পাঁচ ওয়াক্তের সময়", route: "prayer.home" }],
    };
  }
  if (/হাদিস|হাদীস/.test(t)) {
    return {
      content: "রাসূলুল্লাহ (সা.) বলেছেন: **নিশ্চয়ই আমলসমূহ নিয়তের উপর নির্ভরশীল।**\n\nএই হাদিসটি সহিহ বুখারির প্রথম হাদিস হিসেবে বর্ণিত হয়েছে।",
      citations: [{ kind: "hadith", title: "সহিহ বুখারি ১", reference: "বুখারি ১", snippet: "إِنَّمَا الْأَعْمَالُ بِالنِّيَّاتِ", route: "hadith.reader", params: { collectionId: "bukhari", number: "1" } }],
    };
  }
  if (/কুরআন|আয়াত|সূরাহ|সূরা/.test(t)) {
    return {
      content: "কুরআনের আয়াতুল কুরসি (সূরাহ বাকারাহ ২৫৫) অত্যন্ত ফজিলতপূর্ণ। রাসূলুল্লাহ (সা.) বলেছেন, যে ব্যক্তি রাতে আয়াতুল কুরসি পড়ে ঘুমায়, আল্লাহর পক্ষ থেকে একজন রক্ষক তার জন্য নিযুক্ত থাকে।\n\nআয়াতটি পড়তে চাইলে নিচের উৎসে যান।",
      citations: [{ kind: "quran", title: "বাকারাহ ২৫৫", reference: "সূরাহ বাকারাহ, আয়াত ২৫৫", snippet: "اللَّهُ لَا إِلَٰهَ إِلَّا هُوَ الْحَيُّ الْقَيُّومُ", route: "quran.reader", params: { surah: 2, ayah: 255 } }],
    };
  }
  if (/ধৈর্য|সब्र|সবর|দুশ্চিন্তা|চিন্তা/.test(t)) {
    return {
      content: "দুশ্চিন্তা ও কষ্টের সময় ধৈর্য ধারণ ও আল্লাহর স্মরণই মুমিনের পথ। কুরআনে বলা হয়েছে, নিশ্চয়ই কষ্টের সাথেই আছে স্বস্তি।\n\nসূরাহ শারহ-এর আয়াতগুলো পড়ে দেখতে পারেন।",
      citations: [{ kind: "quran", title: "সূরাহ আশ-শারহ", reference: "সূরাহ শারহ", snippet: "فَإِنَّ مَعَ الْعُسْرِ يُسْرًا", route: "quran.reader", params: { surah: 94, ayah: 1 } }],
    };
  }
  return {
    content: "আসসালামু আলাইকুম। আমি ইসলামিক সহায়িকার AI সহায়ক। কুরআন, হাদিস, দুআ, নামাজের সময় বা আপনার জার্নাল সম্পর্কে বাংলায় প্রশ্ন করতে পারেন।\n\nআমি কোনো ফতোয়া দিই না; গুরুত্বপূর্ণ দ্বীনি বিষয়ে নির্ভরযোগ্য আলেমের পরামর্শ নেবেন।",
    citations: [],
  };
}

async function streamText(sessionId: number, msgId: number, full: string, citations: AICitation[]): Promise<string> {
  let content = "";
  const chunk = 12;
  for (let i = 0; i < full.length; i += chunk) {
    if (stopFlags.has(sessionId)) {
      const m = messages.find((x) => x.id === msgId);
      if (m) { m.content = content; m.status = "stopped"; m.citations = citations; }
      streaming.delete(sessionId);
      emit("ai:done", { sessionId, messageId: msgId, content, citations, status: "stopped" });
      return content;
    }
    const delta = full.slice(i, i + chunk);
    content += delta;
    emit("ai:delta", { sessionId, delta });
    await sleep(24);
  }
  const m = messages.find((x) => x.id === msgId);
  if (m) { m.content = content; m.status = "done"; m.citations = citations; }
  touchSession(sessionId);
  streaming.delete(sessionId);
  emit("ai:done", { sessionId, messageId: msgId, content, citations, status: "done" });
  return content;
}

function addAudit(sessionId: number, toolName: string, module: string, kind: string, args: unknown, status: string, after: unknown): number {
  const row = {
    id: nextAudit++, actor: "ai", sessionId, toolName, module, kind, entityId: 1,
    argsJson: JSON.stringify(args ?? {}), beforeJson: null, afterJson: after ? JSON.stringify(after) : null,
    status, error: "", createdAt: nowISO(), undoneAt: null,
  };
  audit.unshift(row);
  return row.id;
}

async function send(sessionId: number, text: string, _screenContext: string): Promise<void> {
  const sess = sessions.find((x) => x.id === sessionId);
  if (!sess) throw new Error("ai: session not found");
  if (streaming.has(sessionId)) throw new Error("ai: busy session already streaming");
  const trimmed = text.trim();
  if (!trimmed) throw new Error("ai: validation message is required");
  if (sess.title === "নতুন কথোপকথন" || !sess.title) sess.title = trimmed.length > 42 ? `${trimmed.slice(0, 42)}…` : trimmed;
  addMessage(sessionId, "user", trimmed);
  touchSession(sessionId);
  const placeholder = addMessage(sessionId, "assistant", "", { status: "streaming" });
  streaming.add(sessionId);
  stopFlags.delete(sessionId);
  await sleep(220);
  if (stopFlags.has(sessionId)) {
    placeholder.status = "stopped";
    streaming.delete(sessionId);
    emit("ai:done", { sessionId, messageId: placeholder.id, content: "", citations: [], status: "stopped" });
    return;
  }

  if (WRITE_INTENT.test(trimmed) && PRAYER_INTENT.test(trimmed)) {
    const args = { date: today(), itemId: 1, status: "done" };
    const toolName = "worship_mark_item";
    const payload: AIApprovalPayload = {
      id: `req-${nextReq++}`, sessionId, toolName, kind: "write",
      title: "ইবাদতের তালিকায় চিহ্নিত করা",
      summary: "ফজরের নামাজ আজকের তালিকায় 'সম্পন্ন' হিসেবে চিহ্নিত করবে।",
      args,
    };
    emit("ai:tool", { sessionId, toolName, kind: "write", status: "pending" });
    if (sess.autoApprove) {
      const auditId = addAudit(sessionId, toolName, "worship", "write", args, "applied", { itemId: 1, status: "done" });
      emit("ai:tool", { sessionId, toolName, kind: "write", status: "applied", result: { ok: true }, auditId });
      const out = await streamText(sessionId, placeholder.id, "আলহামদুলিল্লাহ, ফজরের নামাজ আজকের তালিকায় **সম্পন্ন** হিসেবে চিহ্নিত করা হয়েছে। আপনি ইবাদত পাতায় গিয়ে দেখে নিতে পারেন।", []);
      void out;
      return;
    }
    emit("ai:approval-request", payload);
    const approved = await new Promise<boolean | null>((resolve) => {
      pending.set(payload.id, { payload, resolve });
    });
    await sleep(200);
    if (approved === null) {
      placeholder.status = "stopped";
      streaming.delete(sessionId);
      emit("ai:done", { sessionId, messageId: placeholder.id, content: "", citations: [], status: "stopped" });
      return;
    }
    const auditId = addAudit(sessionId, toolName, "worship", "write", args, approved ? "applied" : "rejected", approved ? { itemId: 1, status: "done" } : null);
    emit("ai:tool", { sessionId, toolName, kind: "write", status: approved ? "applied" : "rejected", result: approved ? { ok: true } : undefined, auditId });
    const doneText = approved
      ? "আলহামদুলিল্লাহ, ফজরের নামাজ আজকের তালিকায় **সম্পন্ন** হিসেবে চিহ্নিত করা হয়েছে। কোনো পরিবর্তন প্রয়োজনে অডিট লগ থেকে ফিরিয়ে নিতে পারবেন।"
      : "ঠিক আছে, অনুমোদন না দেওয়ায় কোনো পরিবর্তন করা হয়নি। আপনি চাইলে পরে আবার অনুরোধ করতে পারেন।";
    await streamText(sessionId, placeholder.id, doneText, []);
    return;
  }

  const { content, citations } = replyFor(trimmed);
  await streamText(sessionId, placeholder.id, content, citations);
}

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

export const aiHandlers: Record<string, Handler> = {
  "AIService.ListProviders": () => providers.map((p) => ({ ...p })),
  "AIService.GetProvider": ([id]) => ({ ...providerOrThrow(Number(id)) }),
  "AIService.CreateProvider": ([inp]) => {
    const name = String(inp?.name ?? "").trim();
    const baseUrl = String(inp?.baseUrl ?? "").trim();
    if (!name || !/^https?:\/\//.test(baseUrl)) throw new Error("ai: validation name and baseUrl are required");
    const p: Provider = {
      id: nextProvider++, name, baseUrl, defaultModel: String(inp?.defaultModel ?? ""), enabled: inp?.enabled !== false,
      isKeyRoutePreset: false, hasKey: Boolean(inp?.apiKey), createdAt: nowISO(), updatedAt: nowISO(),
    };
    if (inp?.apiKey) keys[p.id] = String(inp.apiKey);
    providers.push(p);
    return { ...p };
  },
  "AIService.UpdateProvider": ([id, inp]) => {
    const p = providerOrThrow(Number(id));
    if (inp?.name != null) p.name = String(inp.name);
    if (inp?.baseUrl != null) p.baseUrl = String(inp.baseUrl);
    if (inp?.defaultModel != null) p.defaultModel = String(inp.defaultModel);
    if (inp?.enabled != null) p.enabled = Boolean(inp.enabled);
    if (inp?.clearKey) { delete keys[p.id]; p.hasKey = false; }
    else if (inp?.apiKey) { keys[p.id] = String(inp.apiKey); p.hasKey = true; }
    p.updatedAt = nowISO();
    return { ...p };
  },
  "AIService.DeleteProvider": ([id]) => {
    const i = providers.findIndex((x) => x.id === Number(id));
    if (i < 0) throw new Error("ai: provider not found");
    providers.splice(i, 1);
    delete keys[Number(id)];
    return null;
  },
  "AIService.SetProviderKey": ([id, key]) => {
    const p = providerOrThrow(Number(id));
    keys[p.id] = String(key ?? "");
    p.hasKey = keys[p.id].length > 0;
    p.updatedAt = nowISO();
    return { ...p };
  },
  "AIService.SetDefaultModel": ([id, model]) => {
    const p = providerOrThrow(Number(id));
    p.defaultModel = String(model ?? "");
    p.updatedAt = nowISO();
    return { ...p };
  },
  "AIService.ListModels": ([id]) => models.filter((m) => m.providerId === Number(id)).map((m) => ({ ...m })),
  "AIService.FetchModels": ([id]) => {
    const p = providerOrThrow(Number(id));
    if (!keys[p.id]) throw new Error("ai: provider api key is missing");
    const existing = models.filter((m) => m.providerId === p.id);
    if (existing.length > 0) return existing.map((m) => ({ ...m }));
    const list = defaultModelsFor(p);
    models.push(...list);
    return list.map((m) => ({ ...m }));
  },
  "AIService.TestProvider": ([id]) => {
    const p = providerOrThrow(Number(id));
    const count = models.filter((m) => m.providerId === p.id).length;
    if (!keys[p.id]) return { ok: false, modelCount: 0, errorCode: "no_key", message: "API Key সংরক্ষিত নেই।", checkedAt: nowISO() };
    return { ok: true, modelCount: count || 3, message: "সংযোগ সফল হয়েছে।", checkedAt: nowISO() };
  },
  "AIService.SystemPrompt": () => "",
  "AIService.ListSessions": ([limit]) => sessions.map(sessionOut).sort((a, b) => b.updatedAt.localeCompare(a.updatedAt)).slice(0, Number(limit) || 30),
  "AIService.GetSession": ([id]) => sessionDetail(Number(id)),
  "AIService.CreateSession": ([inp]) => {
    const prov = providers.find((p) => p.id === Number(inp?.providerId)) ?? providers.find((p) => p.enabled) ?? providers[0];
    const s: Session = {
      id: nextSession++, title: String(inp?.title || "নতুন কথোপকথন"), providerId: prov?.id ?? 0,
      model: String(inp?.model || prov?.defaultModel || "auto"), autoApprove: Boolean(inp?.autoApprove),
      createdAt: nowISO(), updatedAt: nowISO(),
    };
    sessions.push(s);
    return sessionOut(s);
  },
  "AIService.DeleteSession": ([id]) => {
    const i = sessions.findIndex((s) => s.id === Number(id));
    if (i < 0) throw new Error("ai: session not found");
    sessions.splice(i, 1);
    for (let j = messages.length - 1; j >= 0; j--) if (messages[j].sessionId === Number(id)) messages.splice(j, 1);
    return null;
  },
  "AIService.RenameSession": ([id, title]) => {
    const s = sessions.find((x) => x.id === Number(id));
    if (!s) throw new Error("ai: session not found");
    s.title = String(title || s.title);
    s.updatedAt = nowISO();
    return null;
  },
  "AIService.SetSessionOptions": ([id, providerId, model, autoApprove]) => {
    const s = sessions.find((x) => x.id === Number(id));
    if (!s) throw new Error("ai: session not found");
    s.providerId = Number(providerId) || s.providerId;
    s.model = String(model || s.model);
    s.autoApprove = Boolean(autoApprove);
    s.updatedAt = nowISO();
    return sessionOut(s);
  },
  "AIService.SetSessionAutoApprove": ([id, auto]) => {
    const s = sessions.find((x) => x.id === Number(id));
    if (!s) throw new Error("ai: session not found");
    s.autoApprove = Boolean(auto);
    s.updatedAt = nowISO();
    return sessionOut(s);
  },
  "AIService.Send": async ([sessionId, text, screenContext]) => { void send(Number(sessionId), String(text ?? ""), String(screenContext ?? "")); return null; },
  "AIService.Stop": ([sessionId]) => {
    const sid = Number(sessionId);
    stopFlags.add(sid);
    for (const [rid, p] of pending) {
      if (p.payload.sessionId === sid) {
        pending.delete(rid);
        emit("ai:approval-resolved", { id: rid, sessionId: sid, approved: false });
        p.resolve(null);
      }
    }
    return null;
  },
  "AIService.Active": ([sessionId]) => streaming.has(Number(sessionId)),
  "AIService.PendingApprovals": ([sessionId]) => [...pending.values()].filter((p) => p.payload.sessionId === Number(sessionId)).map((p) => p.payload),
  "AIService.Approve": ([requestId, approved]) => {
    const id = String(requestId);
    const p = pending.get(id);
    if (!p) throw new Error("ai: approval request not found or expired");
    pending.delete(id);
    emit("ai:approval-resolved", { id, sessionId: p.payload.sessionId, approved: Boolean(approved) });
    p.resolve(Boolean(approved));
    return null;
  },
  "AIService.ListAudit": ([limit, offset]) => audit.slice(Number(offset) || 0, (Number(offset) || 0) + (Number(limit) || 50)).map((r) => ({ ...r })),
  "AIService.GetAudit": ([id]) => {
    const r = audit.find((x) => x.id === Number(id));
    if (!r) throw new Error("ai: audit row not found");
    return { ...r };
  },
  "AIService.UndoAudit": ([id]) => {
    const r = audit.find((x) => x.id === Number(id));
    if (!r) throw new Error("ai: audit row not found");
    if (r.kind !== "write" || r.status !== "applied") throw new Error("ai: validation audit row cannot be undone");
    r.status = "undone";
    r.undoneAt = nowISO();
    emitChanged("ai", "audit-undone", [r.id]);
    return null;
  },
};
