# Third-Party Notices — Islamic Guide

Islamic Guide code and original content are released under the **PolyForm Noncommercial License 1.0.0**
(see `LICENSE`), copyright © 2026 **Abid Shahriar Sakib**. It is free for personal, educational, research,
charitable, and other non-commercial use; commercial use requires written permission. It bundles or depends
on the following third-party works, which keep their own licenses. License texts for fonts ship next to the
font files; content source details and commit pins live in `docs/CONTENT.md` and `packs/sources.json`.

## Fonts (bundled)

| Work | Use | License | License text |
|---|---|---|---|
| Baloo Da 2 | Bangla + Latin UI | SIL Open Font License 1.1 | `frontend/src/assets/fonts/OFL-BalooDa2.txt` |
| Noto Naskh Arabic | Quran, hadith, duas | SIL Open Font License 1.1 | `frontend/src/assets/fonts/OFL-NotoNaskhArabic.txt` |

Fonts are self-hosted; the app makes no runtime font requests.

## Content packs (bundled / embedded)

| Pack | Source | License / terms |
|---|---|---|
| `quran-text` | `fawazahmed0/quran-api@93e6f64` (`ara-quranuthmanihaf`); surah metadata from `risan/quran-json@3.1.2` | Data repo: Unlicense. Quran text: Tanzil / King Fahd Complex terms, redistributed verbatim and unmodified. Surah metadata: MIT. |
| `quran-translation-bn-default` | `fawazahmed0/quran-api@93e6f64` (`ben-muhiuddinkhan`, source tanzil.net) | Data repo: Unlicense; translation redistributed unmodified with attribution. |
| `quran-translation-bn-zohurul` | `fawazahmed0/quran-api@93e6f64` (`ben-zohurulhoque`, source tanzil.net) | Data repo: Unlicense; translation redistributed unmodified with attribution. |
| `quran-surah-info` | Project-curated Bangla introductions in `packs/quran-surah-info/`; revelation place/order and page ranges referenced from Quran.com chapter metadata | Project-original content under PolyForm Noncommercial 1.0.0; factual metadata referenced with attribution. |
| `hadith-bukhari` | `fawazahmed0/hadith-api@df57907` (`ara-bukhari`, `ben-bukhari`) | Data repo: Unlicense; translations redistributed unmodified with attribution. |
| `hadith-muslim` | `fawazahmed0/hadith-api@df57907` (`ara-muslim`, `ben-muslim`) | Data repo: Unlicense; translations redistributed unmodified with attribution. |
| `hadith-abudawud` | `fawazahmed0/hadith-api@df57907` (`ara-abudawud`, `ben-abudawud`) | Data repo: Unlicense; translations redistributed unmodified with attribution. |
| `hadith-tirmidhi` | `fawazahmed0/hadith-api@df57907` (`ara-tirmidhi`, `ben-tirmidhi`) | Data repo: Unlicense; translations redistributed unmodified with attribution. |
| `hadith-nasai` | `fawazahmed0/hadith-api@df57907` (`ara-nasai`, `ben-nasai`) | Data repo: Unlicense; translations redistributed unmodified with attribution. |
| `hadith-ibnmajah` | `fawazahmed0/hadith-api@df57907` (`ara-ibnmajah`, `ben-ibnmajah`) | Data repo: Unlicense; translations redistributed unmodified with attribution. |
| `hadith-malik` | `fawazahmed0/hadith-api@df57907` (`ara-malik`, `ben-malik`) | Data repo: Unlicense; translations redistributed unmodified with attribution. |
| `hadith-nawawi` | `fawazahmed0/hadith-api@df57907` (`ara-nawawi`, `ben-nawawi`) | Data repo: Unlicense. |
| `duas-core` | `YousefAsalya/Islamic-Pro-azkar-API@d793023` (Arabic & English, *Hisn al-Muslim*) + project-original Bangla translation in `packs/duas-core/duas-bn.json` | Dataset: MIT. Bangla translation: project-original. |

## Algorithm reference

| Work | Use | License |
|---|---|---|
| `hijridate` (Hijri conversion algorithm reference) | Revised Hijri calendar calculations | MIT — text in `docs/licenses/hijridate-MIT.txt` |

## Go modules (direct)

| Module | License |
|---|---|
| `github.com/mattn/go-sqlite3` | MIT |
| `github.com/wailsapp/wails/v3` | MIT |
| `github.com/zalando/go-keyring` | MIT |
| `golang.org/x/text` | BSD-3-Clause |

Transitive Go modules keep their own licenses; `go.mod` / `go.sum` pin exact versions.

## JavaScript packages (direct, frontend)

| Package | License |
|---|---|
| `@wailsio/runtime` | MIT |
| `dompurify` | MPL-2.0 OR Apache-2.0 |
| `lucide-svelte` | ISC |
| `marked` | MIT |
| `svelte` | MIT |
| `vite` | MIT |
| `tailwindcss` | MIT |
| `typescript` | Apache-2.0 |
| `svelte-check` | MIT |
| `@sveltejs/vite-plugin-svelte` | MIT |
| `@tailwindcss/vite` | MIT |

Transitive npm packages keep their own licenses; `frontend/package-lock.json` pins exact versions.
