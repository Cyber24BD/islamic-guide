// API client: calls Wails-bound Go services by fully-qualified method name when
// running inside the desktop/mobile shell, and falls back to the in-browser mock
// backend for isolated UI testing at http://127.0.0.1:9247.
import { t } from "../i18n";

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
  const w = window as unknown as {
    _wails?: unknown;
    wails?: { invoke?: unknown; invokeAsync?: unknown };
    chrome?: { webview?: unknown };
  };
  // Android WebView exposes the origin-scoped window.wails bridge (invoke /
  // invokeAsync) instead of window._wails; the Wails JS runtime detects it the
  // same way.
  return Boolean(
    w._wails ||
      (w.wails && (typeof w.wails.invoke === "function" || typeof w.wails.invokeAsync === "function")) ||
      (w.chrome && w.chrome.webview),
  );
}

/** Lazily loads @wailsio/runtime when available. */
async function resolveCaller(): Promise<Caller | null> {
  if (caller) return caller;
  if (!inWails()) return null;
  try {
    const mod = await import("@wailsio/runtime");
    const call = mod.Call as unknown as { ByName: (name: string, ...args: unknown[]) => Promise<unknown> };
    // Wails v3 registers methods with the Go package import path + type + method.
    caller = (method, args) => call.ByName(`islamic-guide/internal/shell/services.${method}`, ...args);
    return caller;
  } catch {
    return null;
  }
}

function normalizeError(e: unknown): Error {
  if (e instanceof Error) return e;
  if (typeof e === "string") return new Error(e);
  if (e && typeof e === "object" && "message" in e) return new Error(String((e as { message?: unknown }).message));
  return new Error(t("errors.generic"));
}

/** Calls a bound service method, e.g. call("AppService.GetStatus", []). */
export async function call<T>(method: string, args: unknown[] = []): Promise<T> {
  const c = await resolveCaller();
  try {
    if (c) {
      return (await c(method, args)) as T;
    }
    if (!mockModule) mockModule = import("./mock");
    const mock = await mockModule;
    return (await mock.dispatch(method, args)) as T;
  } catch (e) {
    throw normalizeError(e);
  }
}
