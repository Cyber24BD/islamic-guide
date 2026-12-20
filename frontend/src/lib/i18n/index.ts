// Bangla-only i18n in v1. All user-visible strings live in ./bn/*.ts.
import bn from "./bn";

type Dict = { [key: string]: string | Dict };

export const locale = "bn";

export function t(key: string, vars?: Record<string, string | number>): string {
  const parts = key.split(".");
  let cur: string | Dict | undefined = bn as Dict;
  for (const part of parts) {
    if (cur == null || typeof cur === "string") {
      cur = undefined;
      break;
    }
    cur = cur[part];
  }
  let out = typeof cur === "string" ? cur : key;
  if (vars) {
    for (const [k, v] of Object.entries(vars)) {
      out = out.replaceAll(`{${k}}`, String(v));
    }
  }
  return out;
}

export function hasKey(key: string): boolean {
  return t(key) !== key;
}

export * from "./format";
