// Maps backend and transport errors into calm Bangla messages.
import { t } from "../i18n";

const PATTERNS: [RegExp, string][] = [
  [/checksum/i, "errors.checksum"],
  [/schema.*(newer|version)/i, "errors.schemaNewer"],
  [/unsafe|unsafearchive|zip|archive.*(invalid|corrupt)|symlink|traversal/i, "errors.unsafeArchive"],
  [/busy|already running/i, "errors.busy"],
  [/not found/i, "errors.notFound"],
  [/address already in use|port.*in use|bind/i, "errors.portBusy"],
  [/unavailable|not supported/i, "errors.unavailable"],
  [/provider|api key|unauthorized|401/i, "errors.provider"],
  [/validation|required|invalid/i, "errors.validation"],
  [/network|fetch|connection|timeout/i, "errors.network"],
];

export function errorText(e: unknown): string {
  const raw = e instanceof Error ? e.message : typeof e === "string" ? e : "";
  for (const [re, key] of PATTERNS) {
    if (re.test(raw)) return t(key);
  }
  if (/[\u0980-\u09FF]/.test(raw)) return raw;
  return t("errors.generic");
}
