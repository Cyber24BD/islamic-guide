// In-browser mock backend used when the Wails runtime is absent (Vite preview /
// isolated visual QA). Every method mirrors the Go service facades.
import { aiHandlers } from "./mock/ai";
import { mcpHandlers } from "./mock/mcp";
import { prayerCalendarHandlers } from "./mock/prayer";
import { quranAudioHandlers } from "./mock/quran-audio";
import { quranTrackerHandlers } from "./mock/quran-tracker";
import { quranStudyHandlers } from "./mock/quran";
import { systemHandlers } from "./mock/system";
import { worshipJournalHandlers } from "./mock/worship";

type Handler = (args: any[]) => unknown;

const handlers: Record<string, Handler> = {
  ...systemHandlers,
  ...quranStudyHandlers,
  ...quranAudioHandlers,
  ...quranTrackerHandlers,
  ...prayerCalendarHandlers,
  ...worshipJournalHandlers,
  ...aiHandlers,
  ...mcpHandlers,
};

/** Brief artificial latency so loading states are visible in preview. */
function latency(): number {
  return 12 + Math.floor(Math.random() * 28);
}

/** Dispatches a mock service call. Unknown methods throw a descriptive error. */
export async function dispatch(method: string, args: unknown[]): Promise<unknown> {
  const fn = handlers[method];
  if (!fn) throw new Error(`mock: method not implemented: ${method}`);
  await new Promise((r) => setTimeout(r, latency()));
  return fn(args);
}
