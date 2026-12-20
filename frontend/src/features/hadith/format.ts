// Pure hadith reading helpers: paragraph splitting, inline Arabic styling,
// excerpting and Bangla grade labels. No Svelte or backend dependencies.
export type HadithScript = "ar" | "bn";

export interface ScriptSegment {
  text: string;
  arabic: boolean;
}

const ARABIC_CHAR = /[\u0600-\u06FF\u0750-\u077F\u08A0-\u08FF\uFB50-\uFDFF\uFE70-\uFEFF\uFD3E\uFD3F]/u;
const ARABIC_RUN =
  /[\u0600-\u06FF\u0750-\u077F\u08A0-\u08FF\uFB50-\uFDFF\uFE70-\uFEFF\uFD3E\uFD3F]+(?:[\s\u060C\u061B\u061F\u0640.,:()«»"'’‘`\-/\\]+[\u0600-\u06FF\u0750-\u077F\u08A0-\u08FF\uFB50-\uFDFF\uFE70-\uFEFF\uFD3E\uFD3F]+)*/gu;

export function normalizeHadithText(text: string): string {
  return (text || "").replace(/\r\n?/g, "\n").replace(/[ \t]+/g, " ").replace(/ *\n */g, "\n").trim();
}

function isSentenceEnd(ch: string, next: string | undefined, script: HadithScript): boolean {
  if (script === "bn") {
    if (ch === "।" || ch === "?" || ch === "!" || ch === "॥") return true;
    if (ch === "." && (next === undefined || /\s/.test(next))) return true;
    return false;
  }
  if (ch === "؟" || ch === "!" || ch === "۔") return true;
  if (ch === "." && (next === undefined || /\s/.test(next))) return true;
  return false;
}

function splitSentences(text: string, script: HadithScript): string[] {
  const chars = Array.from(text);
  const out: string[] = [];
  let buf = "";
  for (let i = 0; i < chars.length; i++) {
    const ch = chars[i];
    buf += ch;
    if (isSentenceEnd(ch, chars[i + 1], script)) {
      const t = buf.trim();
      if (t) out.push(t);
      buf = "";
    }
  }
  const rest = buf.trim();
  if (rest) out.push(rest);
  return out;
}

function chunkLong(sentence: string, maxLen: number): string[] {
  if (sentence.length <= maxLen * 1.4) return [sentence];
  const out: string[] = [];
  let rest = sentence.trim();
  while (rest.length > maxLen * 1.4) {
    let cut = -1;
    for (let i = Math.min(rest.length - 1, maxLen); i > maxLen * 0.5; i--) {
      if (/[\s،,;:।]/.test(rest[i])) {
        cut = i;
        break;
      }
    }
    if (cut < 0) cut = Math.min(rest.length, maxLen);
    const piece = rest.slice(0, cut).trim();
    if (piece) out.push(piece);
    rest = rest.slice(cut).trim();
  }
  if (rest) out.push(rest);
  return out;
}

function groupSentences(sentences: string[], script: HadithScript, maxLen: number): string[] {
  const out: string[] = [];
  let cur = "";
  const add = (piece: string) => {
    if (!piece) return;
    if (!cur) {
      cur = piece;
    } else if ((cur + " " + piece).length <= maxLen) {
      cur = cur + " " + piece;
    } else {
      out.push(cur);
      cur = piece;
    }
  };
  for (const sentence of sentences) {
    for (const part of chunkLong(sentence, maxLen)) add(part);
  }
  if (cur) out.push(cur);
  // Keep one paragraph if the whole text fits comfortably.
  if (out.length === 1) return out;
  if (script === "ar" && out.length > 1 && sentences.length === 1) return out;
  return out;
}

/**
 * Splits a hadith text into readable paragraphs. Existing newlines are kept as
 * paragraph boundaries; otherwise sentences are grouped up to ~maxLen chars.
 */
export function splitParagraphs(text: string, script: HadithScript, maxLen = 300): string[] {
  const norm = normalizeHadithText(text);
  if (!norm) return [];
  const lines = norm.split(/\n+/).map((s) => s.trim()).filter(Boolean);
  const out: string[] = [];
  for (const line of lines) {
    const sentences = splitSentences(line, script);
    if (sentences.length === 0) continue;
    out.push(...groupSentences(sentences, script, maxLen));
  }
  return out;
}

/**
 * Splits a Bangla paragraph into plain and Arabic runs so inline Quranic
 * phrases/duas can be rendered in the Arabic font with RTL isolation.
 */
export function segmentScripts(text: string): ScriptSegment[] {
  if (!text) return [];
  const re = new RegExp(ARABIC_RUN.source, ARABIC_RUN.flags);
  const out: ScriptSegment[] = [];
  let last = 0;
  let m: RegExpExecArray | null;
  while ((m = re.exec(text)) !== null) {
    if (m.index > last) out.push({ text: text.slice(last, m.index), arabic: false });
    const hasArabic = Array.from(m[0]).some((ch) => ARABIC_CHAR.test(ch));
    out.push({ text: m[0], arabic: hasArabic });
    last = m.index + m[0].length;
  }
  if (last < text.length) out.push({ text: text.slice(last), arabic: false });
  return out.length > 0 ? out : [{ text, arabic: false }];
}

/** Short preview text for list cards, cut at a word boundary. */
export function excerptText(text: string, script: HadithScript, max = 240): string {
  const norm = normalizeHadithText(text);
  if (!norm) return "";
  const flat = splitParagraphs(norm, script, 100000).join(" ");
  const clean = flat.replace(/\s+/g, " ").trim();
  if (clean.length <= max) return clean;
  const cut = clean.slice(0, max);
  const sp = cut.lastIndexOf(" ");
  return `${(sp > max * 0.6 ? cut.slice(0, sp) : cut).trim()}…`;
}

const GRADE_PHRASES: [RegExp, string][] = [
  [/sahih\s*-\s*bukhari\s+and\s+muslim/gi, "সহিহ (বুখারি ও মুসলিম)"],
  [/sahih\s*-\s*agreed\s+upon/gi, "সহিহ (মুতাফাক আলাইহি)"],
  [/sahih\s+isnaad\s+mauquf/gi, "সহিহ সনদ, মাওকুফ"],
  [/sahih\s+isnaad\s+maqtu/gi, "সহিহ সনদ, মাকতু"],
  [/hasan\s+sahih\s+isnaad/gi, "হাসান সহিহ সনদ"],
  [/daif\s+isnaad\s+maqtu/gi, "দুর্বল সনদ, মাকতু"],
  [/very\s+daif\s+isnaad/gi, "খুব দুর্বল সনদ"],
  [/sahih\s+lighairihi/gi, "সহিহ লি গাইরিহি"],
  [/hasan\s+lighairihi/gi, "হাসান লি গাইরিহি"],
  [/sahih\s+hadith/gi, "সহিহ হাদিস"],
  [/sahih\s+mutawatir/gi, "সহিহ মুতাওয়াতির"],
  [/sahih\s+muslim/gi, "সহিহ মুসলিম"],
  [/sahih\s+bukhari/gi, "সহিহ বুখারি"],
  [/hasan\s+sahih/gi, "হাসান সহিহ"],
  [/isnaad\s+hasan|hasan\s+isnaad|sanad\s+hasan/gi, "হাসান সনদ"],
  [/isnaad\s+sahih|sahih\s+isnaad|sanad\s+sahih/gi, "সহিহ সনদ"],
  [/daif\s+isnaad|isnaad\s+daif|sanad\s+daif/gi, "দুর্বল সনদ"],
  [/mauquf\s+sahih|sahih\s+mauquf|sahih\s+muquf/gi, "সহিহ মাওকুফ"],
  [/maqtu\s+sahih|sahih\s+maqtu/gi, "সহিহ মাকতু"],
  [/mauquf\s+hasan|hasan\s+mauquf/gi, "হাসান মাওকুফ"],
  [/mauquf\s+daif|daif\s+mauquf/gi, "দুর্বল মাওকুফ"],
  [/maqtu\s+daif|daif\s+maqtu/gi, "দুর্বল মাকতু"],
  [/very\s+daif/gi, "খুব দুর্বল"],
  [/daif/gi, "দুর্বল"],
  [/mauquf/gi, "মাওকুফ"],
  [/maqtu/gi, "মাকতু"],
  [/mawdu/gi, "মাওদু (জাল)"],
  [/munkar/gi, "মুনকার"],
  [/shadh/gi, "শায"],
  [/hasan/gi, "হাসান"],
  [/sahih/gi, "সহিহ"],
];

/** Converts common English hadith grade strings into Bangla labels. */
export function gradeParts(grade: string): string[] {
  const raw = (grade || "").trim();
  if (!raw) return [];
  const out: string[] = [];
  for (const part of raw.split(/\s*;\s*/)) {
    const p = part.trim();
    if (!p || p === "-") continue;
    let bn = p;
    for (const [re, label] of GRADE_PHRASES) bn = bn.replace(re, label);
    if (bn && !out.includes(bn)) out.push(bn);
  }
  return out;
}

export function gradeLabel(grade: string, maxParts = 2): string {
  const parts = gradeParts(grade);
  if (parts.length === 0) return "";
  if (parts.length <= maxParts) return parts.join(" · ");
  return `${parts.slice(0, maxParts).join(" · ")} +${parts.length - maxParts}`;
}

export function gradeTone(grade: string): "primary" | "accent" | "warning" {
  const g = (grade || "").toLowerCase();
  if (g.includes("daif") || g.includes("munkar") || g.includes("shadh") || g.includes("mawdu")) return "warning";
  if (g.includes("hasan") && !g.includes("sahih")) return "accent";
  if (g.includes("hasan")) return "accent";
  return "primary";
}
