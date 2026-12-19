// API client: calls Wails-bound Go services by name when running inside the
// desktop/mobile shell, and falls back to the in-browser mock backend for
// isolated UI testing at http://127.0.0.1:9247.

export interface Status {
  version: string;
  appName: string;
  appNameBn: string;
  appId: string;
  dataDir: string;
  os: string;
  schemaVersion: number;
  ftsSearch: boolean;
  features: string[];
  packs: string[];
  serverSupported: boolean;
  serverRunning: boolean;
  serverUrl: string;
  serverPort: number;
  startedAt: string;
  dataDirBytes: number;
  tasbihEnabled: boolean;
  notifications: boolean;
}

type Caller = (method: string, args: unknown[]) => Promise<unknown>;

let caller: Caller | null = null;
let mockModule: Promise<typeof import("./mock")> | null = null;

/** Detects whether the Wails runtime is present. */
export function inWails(): boolean {
  if (typeof window === "undefined") return false;
  const w = window as unknown as Record<string, unknown>;
  return Boolean(w._wails || w.wails || (w.chrome && (w.chrome as Record<string, unknown>).webview));
}

/** Lazily loads @wailsio/runtime when available. */
async function resolveCaller(): Promise<Caller | null> {
  if (caller) return caller;
  if (!inWails()) return null;
  try {
    const mod = await import("@wailsio/runtime");
    const call = mod.Call as unknown as { ByName: (name: string, ...args: unknown[]) => Promise<unknown> };
    caller = (method, args) => call.ByName(method, ...args);
    return caller;
  } catch {
    return null;
  }
}

/** Calls a bound service method, e.g. call("AppService.GetStatus", []). */
export async function call<T>(method: string, args: unknown[] = []): Promise<T> {
  const c = await resolveCaller();
  if (c) {
    return (await c(`services.${method}`, args)) as T;
  }
  if (!mockModule) mockModule = import("./mock");
  const mock = await mockModule;
  return mock.dispatch(method, args) as T;
}
