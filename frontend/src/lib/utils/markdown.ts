// Safe Markdown rendering for journal entries and AI answers.
import { marked } from "marked";
import DOMPurify from "dompurify";

marked.setOptions({ gfm: true, breaks: true });

/** Renders Markdown to sanitized HTML. */
export function renderMarkdown(src: string): string {
  const raw = marked.parse(src || "", { async: false }) as string;
  return DOMPurify.sanitize(raw, {
    USE_PROFILES: { html: true },
    FORBID_TAGS: ["style", "iframe", "form", "input", "img", "script"],
    FORBID_ATTR: ["style", "onerror", "onclick", "onload"],
  });
}

/** Strips Markdown to plain text for excerpts and previews. */
export function markdownToText(src: string): string {
  return (src || "")
    .replace(/```[\s\S]*?```/g, " ")
    .replace(/[#>*_`~\-]+/g, " ")
    .replace(/\[([^\]]+)\]\([^)]+\)/g, "$1")
    .replace(/\s+/g, " ")
    .trim();
}
