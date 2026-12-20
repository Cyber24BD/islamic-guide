# Islamic Guide — Content Sources & Licensing

All bulk religious content ships as checksummed offline content packs under `packs/` and is built into
`internal/content/bundled/` or `internal/content/optional/` by `tools/packs`. No bulk scripture lives in
Go, TypeScript, or SQL source. Every source below is pinned to an immutable revision and its archive
checksum is verified by the importer.

> Verified: 2026-12-20. Licence texts are kept next to the pack recipes and in the Settings → About notices.

## Pack catalogue

| Pack ID | Kind | Lang | Source | Licence | Bundled? | Est. size | Rows |
|---|---|---|---|---|---|---|---|
| `quran-text` | `quran_text` | ar | Quran Uthmani Hafs v13 via `fawazahmed0/quran-api@93e6f64` (`ara-quranuthmanihaf`), text attributed to King Fahd Complex / Tanzil; surah metadata from `quran-json@3.1.2` (Risan, MIT) | Data repo: Unlicense; Quran text: Tanzil / King Fahd Complex terms (verbatim, no modification) | **Yes** | ~1.3 MB zip | 6,236 ayahs + 114 surahs |
| `quran-translation-bn-default` | `quran_translation` | bn | Muhiuddin Khan Bangla translation via `fawazahmed0/quran-api@93e6f64` (`ben-muhiuddinkhan`, source tanzil.net) | Data repo: Unlicense; translation redistributed unmodified with attribution | **Yes** | ~0.9 MB zip | 6,236 |
| `quran-translation-bn-zohurul` | `quran_translation` | bn | Zohurul Hoque Bangla translation via `fawazahmed0/quran-api@93e6f64` (`ben-zohurulhoque`, source tanzil.net) | Data repo: Unlicense; translation redistributed unmodified with attribution | Optional (embedded) | ~0.9 MB zip | 6,236 |
| `quran-surah-info` | `quran_surah_info` | bn | Project-curated Bangla introductions for all 114 surahs in `packs/quran-surah-info/*.json`; revelation place/order and page ranges referenced from Quran.com chapter metadata; classical tafsir/asbab scholarship used as factual reference | Project-original Bangla content under the project license (PolyForm Noncommercial 1.0.0); factual metadata referenced with attribution | **Yes** | <0.1 MB zip | 114 |
| `hadith-bukhari` | `hadith_collection` | ar+bn | Sahih al-Bukhari Arabic and Bangla via `fawazahmed0/hadith-api@df57907` (`ara-bukhari`, `ben-bukhari`) | Data repo: Unlicense; translations redistributed unmodified with attribution | **Yes** | ~8 MB zip | 7,589 hadiths, 97 books |
| `hadith-muslim` | `hadith_collection` | ar+bn | Sahih Muslim Arabic and Bangla via `fawazahmed0/hadith-api@df57907` (`ara-muslim`, `ben-muslim`) | Data repo: Unlicense; translations redistributed unmodified with attribution | Optional (embedded) | ~7 MB zip | 7,459 hadiths, 56 books |
| `hadith-abudawud` | `hadith_collection` | ar+bn | Sunan Abu Dawud Arabic and Bangla via `fawazahmed0/hadith-api@df57907` (`ara-abudawud`, `ben-abudawud`) | Data repo: Unlicense; translations redistributed unmodified with attribution | Optional (embedded) | ~2.7 MB zip | 5,274 hadiths, 43 books |
| `hadith-tirmidhi` | `hadith_collection` | ar+bn | Jami' at-Tirmidhi Arabic and Bangla via `fawazahmed0/hadith-api@df57907` (`ara-tirmidhi`, `ben-tirmidhi`) | Data repo: Unlicense; translations redistributed unmodified with attribution | Optional (embedded) | ~2.7 MB zip | 3,998 hadiths, 49 books |
| `hadith-nasai` | `hadith_collection` | ar+bn | Sunan an-Nasa'i Arabic and Bangla via `fawazahmed0/hadith-api@df57907` (`ara-nasai`, `ben-nasai`) | Data repo: Unlicense; translations redistributed unmodified with attribution | Optional (embedded) | ~2.3 MB zip | 5,765 hadiths, 51 books |
| `hadith-ibnmajah` | `hadith_collection` | ar+bn | Sunan Ibn Majah Arabic and Bangla via `fawazahmed0/hadith-api@df57907` (`ara-ibnmajah`, `ben-ibnmajah`) | Data repo: Unlicense; translations redistributed unmodified with attribution | Optional (embedded) | ~1.8 MB zip | 4,343 hadiths, 38 books |
| `hadith-malik` | `hadith_collection` | ar+bn | Muwatta Malik Arabic and Bangla via `fawazahmed0/hadith-api@df57907` (`ara-malik`, `ben-malik`) | Data repo: Unlicense; translations redistributed unmodified with attribution | Optional (embedded) | ~1.0 MB zip | 1,858 hadiths, 61 books |
| `hadith-nawawi` | `hadith_collection` | ar+bn | Forty Hadith of an-Nawawi via `fawazahmed0/hadith-api@df57907` (`ara-nawawi`, `ben-nawawi`) | Data repo: Unlicense | Optional (embedded) | <0.1 MB zip | 42 hadiths |
| `duas-core` | `duas` | ar+bn | Arabic & English from *Hisn al-Muslim* dataset `YousefAsalya/Islamic-Pro-azkar-API@d793023` (MIT); Bangla meaning/transliteration curated for this project in `packs/duas-core/duas-bn.json` | MIT (dataset) + project-original Bangla translation; Quranic excerpts are verbatim Quran text | **Yes** | <0.2 MB zip | 40+ duas in 9 categories |

### Deliberately not bundled in v0.1

- **Bangla tafsir** — no source with verified redistribution permission was confirmed. The schema
  (`quran_tafsir`) and pack kind (`quran_tafsir`) are ready; none is shipped until written permission is
  recorded here.
- **Adhan audio and other audio packs** — deferred to the later wave (download-on-demand).
- **Video** — deferred until a licensed source is verified; see `docs/AUDIO_VIDEO_PLAN.md`.
- **Other hadith collections** — the five additional Bangla collections above (Abu Dawud, Tirmidhi, Nasai,
  Ibn Majah, Muwatta) are wired as optional embedded packs. Collections with only English/Arabic editions
  (e.g. `qudsi`, `dehlawi`) are deliberately skipped because the schema and UI are Bangla-first and the
  Arabic+English pairing would put English text in a Bangla translation field.
- **Hadith book titles** — `hadith-api` provides English section names for the newer collections; the pack
  builder maps them to Bangla through `packs/hadith-books-bn.json` (all 240 names mapped; fallback is the
  original English name). The original English title is stored in `hadith_books.name_en`.

## Quran listening audio (streamed + per-surah offline cache)

No audio is bundled. Surah recitations stream from free public CDNs on demand and can be cached per surah
under `<dataDir>/content/audio/quran/<reciter>/<NNN>.mp3` for offline listening (implementation and roadmap:
`docs/AUDIO_VIDEO_PLAN.md`).

| Source | URL pattern | Licence / attribution | Reciters |
|---|---|---|---|
| Al Quran Cloud (Islamic Network) | `https://cdn.islamic.network/quran/audio-surah/128/{edition}/{surah}.mp3` | Free public API/CDN (no key); recitations streamed unmodified with attribution in the UI | 12: Mishary Alafasy, Abdul Basit (Murattal & Mujawwad), Muhammad Siddiq Al-Minshawi (Mujawwad), Saud Ash-Shuraim, Yasser Ad-Dossari, Muhammad Ayyub, Fares Abbad, Ahmed Al-Ajmi, Abdullah Awad Al-Juhani, Mohamed At-Tablawi, Mahmoud Ali Al-Banna |
| mp3quran.net | `https://cdn.mp3quran.net/audio/{folder}/r1/{surah:03d}.mp3` | Free public API/CDN (no key); recitations streamed unmodified with attribution in the UI | 3: Abdulrahman As-Sudais, Maher Al Muaiqly, Mahmoud Khalil Al-Husary |

### Source commit pins

- `fawazahmed0/quran-api` — `93e6f64925ae76273520d636fcaaf061129f2316`
- `fawazahmed0/hadith-api` — `df57907be35291c91ad6a6691180e22ca9920784` (editions for Bukhari, Muslim,
  Abu Dawud, Tirmidhi, Nasai, Ibn Majah, Malik, Nawawi; license Unlicense; references in the repo cite
  `alQuranBD/Bangla-Hadith-api`, `hadithbd.com`, `sunnah.com` and others as translation provenance)
- `risan/quran-json@3.1.2` — surah metadata (MIT)
- `YousefAsalya/Islamic-Pro-azkar-API` — `d793023e3b69c91674023f692425950c8ebbb64d`

Content research note (2026-12-20): the pinned `fawazahmed0/hadith-api` snapshot is the only verified
free/open dataset found with Arabic + Bangla editions for multiple major collections under a clear
public-domain (Unlicense) license. `alQuranBD/Bangla-Hadith-api` has no top-level license file and exposes an
HTTP API rather than a redistributable dataset; `qudsi`/`dehlawi` in the same snapshot have no Bangla
edition. Only the verified Arabic+Bangla editions above were added.

`tools/packs` validates the SHA-256 of every downloaded source before building; hashes live in each
`packs/<id>/recipe.json`. Built archives are reproducible (`-trim`, fixed zip timestamps).

## Fonts

| Font | Use | Source | Licence | Files |
|---|---|---|---|---|
| Baloo Da 2 (400–800) | Bangla + Latin UI | Google Fonts | SIL Open Font License 1.1 | `frontend/src/assets/fonts/baloo-da-2-*.woff2`, `OFL-BalooDa2.txt` |
| Noto Naskh Arabic (400–700) | Quran, hadith, duas | Google Fonts | SIL Open Font License 1.1 | `frontend/src/assets/fonts/noto-naskh-arabic-*.woff2`, `OFL-NotoNaskhArabic.txt` |

No font CDN is contacted at runtime.

## Prayer times & Qibla

- Calculation is pure Go (`internal/features/prayer/engine`): solar declination + equation of time
  (NOAA-style low-precision ephemeris), hour-angle solution, Dhuhr solar noon, Asr shadow factor.
- Default method: **Islamic Foundation Bangladesh (IFB)** — Fajr 18.5°, Isha 18.5°, Hanafi Asr.
  Other methods: Muslim World League (18°/17°), Umm al-Qura (18.5°, Isha 90 min after Maghrib),
  Karachi (18°/18°), ISNA (15°/15°), Egyptian (19.5°/17.5°), Custom.
- High-latitude rules: none, middle of night, one-seventh of night, angle-based.
- Verification: tests compare Dhaka, Makkah, London, New York and Jakarta against recorded
  AlAdhan reference tables (Karachi/MWL/Umm al-Qura/ISNA/Egyptian methods) within ±2 minutes.
- Qibla: great-circle initial bearing to Kaaba (21.4225°N, 39.8262°E) with haversine distance.

## Hijri calendar

- Default conversion: **tabular civil (Kuwaiti) Hijri algorithm**, adjustable by ±1 day in Settings →
  Profile (`hijri_adjustment`). Month names and observances are Bangla constants in
  `internal/features/calendar/hijri/`. The UI clearly labels the adjustment control.

## Cities

- Seeded in Go: 64 Bangladesh district headquarters (Bangla + English names, latitude, longitude,
  `Asia/Dhaka`) plus 28 major world cities with IANA time zones. Users can also enter manual coordinates.
- Coordinates are approximate city-centre points; prayer-time accuracy is therefore city-level, not
  building-level.

## Daily ayah / hadith

- Curated pool of 24 Quran ayat and 16 Sahih al-Bukhari hadith references (all inside bundled packs).
- Selection is deterministic: `index = floor(days since 2024-01-01) mod poolSize`; one ayah and one hadith
  per day, cycling through the whole pool before repeating.

## Tasbih & worship defaults

- Tasbih presets: সুবহানাল্লাহ (৩৩), আলহামদুলিল্লাহ (৩৩), আল্লাহু আকবার (৩৪), লা ইলাহা ইল্লাল্লাহ (১০০),
  আস্তাগফিরুল্লাহ (১০০), দরুদ শরিফ (১০০), সুবহানাল্লাহি ওয়া বিহামদিহি (১০০).
- Worship checklist: 5 farz, 4 sunnah muakkadah blocks, witr (3), Quran tilawat, morning-evening zikr,
  and fasting.
