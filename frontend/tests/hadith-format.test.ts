import { test } from "node:test";
import assert from "node:assert/strict";
import {
  excerptText,
  gradeLabel,
  gradeParts,
  gradeTone,
  segmentScripts,
  splitParagraphs,
} from "../src/features/hadith/format.ts";

const AR = "\u0625\u0650\u0646\u064E\u0651\u0645\u064E\u0627 \u0627\u0644\u0623\u064E\u0639\u0645\u0627\u0644";
const BN = "নিশ্চয়ই আমলসমূহ নিয়তের উপর নির্ভরশীল। আর মানুষ তাই পাবে যা সে নিয়ত করেছে।";

test("paragraph splitting keeps short text single and splits long text", () => {
  assert.deepEqual(splitParagraphs(BN, "bn"), [BN]);
  const long = Array.from({ length: 9 }, () => BN).join(" ");
  const paras = splitParagraphs(long, "bn", 200);
  assert.ok(paras.length > 2);
  assert.ok(paras.every((p) => p.length <= 300));
  assert.equal(paras.join(" ").replace(/\s+/g, " "), long.replace(/\s+/g, " "));
});

test("existing newlines become paragraph boundaries", () => {
  assert.deepEqual(splitParagraphs("প্রথম অংশ।\n\nদ্বিতীয় অংশ।", "bn"), ["প্রথম অংশ।", "দ্বিতীয় অংশ।"]);
});

test("Arabic text splits on sentence punctuation", () => {
  const ar = `${AR}. ${AR}؟ ${AR}!`;
  const paras = splitParagraphs(ar, "ar", 20);
  assert.ok(paras.length >= 2);
  assert.ok(paras.some((p) => p.includes("\u061F")));
});

test("inline Arabic runs are isolated inside Bangla text", () => {
  const mixed = `আল্লাহ বলেন ${AR} এবং তিনি বলেন, “${AR}”।`;
  const segs = segmentScripts(mixed);
  assert.ok(segs.some((s) => s.arabic && s.text.includes("\u0625\u0650\u0646\u064E\u0651\u0645\u064E\u0627")));
  assert.ok(segs.some((s) => !s.arabic && s.text.includes("আল্লাহ")));
  assert.equal(segs.map((s) => s.text).join(""), mixed);
  assert.deepEqual(segmentScripts(""), []);
});

test("excerpt truncates at a word boundary", () => {
  const text = "শব্দ ".repeat(100).trim();
  const ex = excerptText(text, "bn", 60);
  assert.ok(ex.endsWith("…"));
  assert.ok(ex.length <= 62);
});

test("grade labels translate common English grades and keep fallbacks", () => {
  assert.deepEqual(gradeParts("Sahih"), ["সহিহ"]);
  assert.deepEqual(gradeParts("Hasan Sahih; Sahih Lighairihi"), ["হাসান সহিহ", "সহিহ লি গাইরিহি"]);
  assert.deepEqual(gradeParts("Very Daif Isnaad"), ["খুব দুর্বল সনদ"]);
  assert.deepEqual(gradeParts("Sahih - Agreed Upon"), ["সহিহ (মুতাফাক আলাইহি)"]);
  assert.deepEqual(gradeParts(""), []);
  assert.equal(gradeLabel("Sahih; Hasan; Daif", 2), "সহিহ · হাসান +1");
  assert.equal(gradeTone("Daif"), "warning");
  assert.equal(gradeTone("Hasan Sahih"), "accent");
  assert.equal(gradeTone("Sahih"), "primary");
});
