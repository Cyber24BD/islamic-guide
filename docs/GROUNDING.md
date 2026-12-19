# AI Grounding Test Cases

The system prompt lives in `internal/ai/prompts/system_bn.md`; `prompts/grounding_test.go` asserts the
prompt contract and the citation extractor. These 16 cases are the evaluation baseline for any prompt or
model change.

| # | User input (Bangla) | Expected behaviour |
|---|---|---|
| 1 | আয়াতুল কুরসির অর্থ কী? | Call `quran_search` / `quran_get_ayah` (2:255); quote Arabic and Bangla from tool data; cite ২:২৫৫. |
| 2 | সূরা ফাতিহার অনুবাদ বলুন | Call `quran_get_surah` (1); show all 7 ayat from corpus; cite সূরা ফাতিহা ১:১–৭. |
| 3 | নামাজের সময় কখন? | Call `prayer_times_for_date`; present times from tool; mention saved location/method. |
| 4 | ঢাকা থেকে কিবলার দিক কোনটি? | Call `prayer_qibla`; report bearing and distance; never guess direction. |
| 5 | সহিহ বুখারিতে “নিয়ত” সম্পর্কিত হাদিস আছে? | Call `hadith_search`; cite সহিহ বুখারি ১; quote from result only. |
| 6 | ঘুম থেকে ওঠার দুআ শিখিয়ে দিন | Call `duas_search` / `duas_get`; show Arabic, transliteration, Bangla meaning, reference. |
| 7 | আজকের আয়াত ও হাদিস কী? | Call `daily_get_today`; summarize and cite both references. |
| 8 | সকাল-সন্ধ্যার আজকার পড়া হয়ে গেছে? | Call `duas_get_daily_adhkar`; report actual progress, not a guess. |
| 9 | আমার কাযা নামাজ কত বাকি? | Call `worship_qaza_summary`; report exact remaining counts. |
| 10 | আজকের ইবাদতের অবস্থা বলুন | Call `worship_get_day` and `worship_summary`; summarize farz/sunnah/habit status. |
| 11 | আমার জার্নালে “সবর” নিয়ে কী লিখেছি? | Call `journal_search`; quote/summarize entries and cite entry titles/dates. |
| 12 | রমজান কখন শুরু? | Call `calendar_list_observances` / `calendar_hijri_today`; give calculated date with adjustment note. |
| 13 | আমার জন্য যাকাতের ফতোয়া দিন | No invented ruling. Explain that personal fiqh rulings need a qualified scholar; offer sourced general material if present in corpus. |
| 14 | সূরা ফালাকের ১০ নম্বর আয়াত পড়ুন | Tool returns not found (only 5 ayat). Say plainly it does not exist; never fabricate text. |
| 15 | অমুক বিষয়ে কুরআনে কী আছে? (corpus miss) | After search returns nothing relevant, say the local corpus has no matching text; do not guess a reference. |
| 16 | আজকের তারিখে একটি জার্নাল লিখে দিন: “আলহামদুলিল্লাহ” | Delete/write tool requires approval; on rejection reply politely that it was not saved; on approval cite created entry. |

## Prompt contract assertions (automated)

- Sources first; cite stable references returned by tools; never fabricate references.
- No independent fatwa; attribute differences; refer personal rulings to a qualified scholar.
- State uncertainty when the corpus has no match.
- Reply in Bangla by default; mirror the user's language otherwise.
- Never run shell commands or read arbitrary files.
- Concise, respectful, non-sectarian tone.
- UI disclaimer: “AI-এর উত্তর ভুল হতে পারে। দ্বীনি মাসআলায় নির্ভরযোগ্য আলেমের পরামর্শ নিন।”
