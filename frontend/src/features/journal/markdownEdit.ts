import { Bold, Code, Heading2, Italic, List, ListChecks, ListOrdered, Minus, Quote } from "lucide-svelte";

export interface EditResult { text: string; start: number; end: number }

export type MarkdownToolKind =
  | "bold" | "italic" | "heading" | "list" | "ordered" | "check" | "quote" | "code" | "divider";

export interface MarkdownTool { kind: MarkdownToolKind; labelKey: string; icon: typeof Bold }

export const MARKDOWN_TOOLS: MarkdownTool[] = [
  { kind: "bold", labelKey: "journal.toolBold", icon: Bold },
  { kind: "italic", labelKey: "journal.toolItalic", icon: Italic },
  { kind: "heading", labelKey: "journal.toolHeading", icon: Heading2 },
  { kind: "list", labelKey: "journal.toolList", icon: List },
  { kind: "ordered", labelKey: "journal.toolOrdered", icon: ListOrdered },
  { kind: "check", labelKey: "journal.toolCheck", icon: ListChecks },
  { kind: "quote", labelKey: "journal.toolQuote", icon: Quote },
  { kind: "code", labelKey: "journal.toolCode", icon: Code },
  { kind: "divider", labelKey: "journal.toolDivider", icon: Minus },
];

function wrap(value: string, start: number, end: number, before: string, after: string, placeholder: string): EditResult {
  const sel = value.slice(start, end) || placeholder;
  return {
    text: value.slice(0, start) + before + sel + after + value.slice(end),
    start: start + before.length,
    end: start + before.length + sel.length,
  };
}

function prefixLines(value: string, start: number, end: number, prefix: string, placeholder: string): EditResult {
  const lineStart = value.lastIndexOf("\n", start - 1) + 1;
  let lineEnd = value.indexOf("\n", end);
  if (lineEnd < 0) lineEnd = value.length;
  const block = value.slice(lineStart, lineEnd) || placeholder;
  const out = block.split("\n").map((ln) => prefix + ln).join("\n");
  return { text: value.slice(0, lineStart) + out + value.slice(lineEnd), start: lineStart + out.length, end: lineStart + out.length };
}

function insertBlock(value: string, start: number, end: number, snippet: string): EditResult {
  const before = value.slice(0, start);
  const after = value.slice(end);
  const pad = before && !before.endsWith("\n") ? "\n" : "";
  const tail = after && !after.startsWith("\n") ? "\n" : "";
  const caret = before.length + pad.length + snippet.length;
  return { text: before + pad + snippet + tail + after, start: caret, end: caret };
}

export function applyMarkdownTool(
  kind: MarkdownToolKind,
  value: string,
  start: number,
  end: number,
  tr: (key: string) => string,
): EditResult {
  switch (kind) {
    case "bold":
      return wrap(value, start, end, "**", "**", tr("journal.toolBoldText"));
    case "italic":
      return wrap(value, start, end, "*", "*", tr("journal.toolItalicText"));
    case "heading":
      return prefixLines(value, start, end, "## ", tr("journal.toolHeadingText"));
    case "list":
      return prefixLines(value, start, end, "- ", tr("journal.toolListText"));
    case "ordered":
      return prefixLines(value, start, end, "1. ", tr("journal.toolListText"));
    case "check":
      return prefixLines(value, start, end, "- [ ] ", tr("journal.toolListText"));
    case "quote":
      return prefixLines(value, start, end, "> ", tr("journal.toolQuoteText"));
    case "code":
      return insertBlock(value, start, end, "```\n" + tr("journal.toolCodeText") + "\n```");
    case "divider":
      return insertBlock(value, start, end, "\n---\n");
  }
}
