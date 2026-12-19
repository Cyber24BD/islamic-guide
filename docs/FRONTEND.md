# Islamic Guide — Frontend Architecture & Design System

The shared Svelte UI for **Islamic Guide** (ইসলামিক সহায়িকা). One responsive UI serves Windows, Linux, and Android.

> **Status:** architecture + design decisions confirmed — no code exists yet.
> **Companion docs:** [CROSS_PLATFORM.md](CROSS_PLATFORM.md) · [BACKEND.md](BACKEND.md) · [STRUCTURE.md](STRUCTURE.md).

---

## 1. Stack

| Concern | Choice | Notes |
|---|---|---|
| Framework | Svelte 5 (runes) + TypeScript | `$props`, `$state`, `$derived`, `$effect` |
| Build | Vite 8 | `npm run build`, `npm run check` (`svelte-check`), dev port `9247` |
| Styling | Tailwind CSS v4 (`@tailwindcss/vite`) | Theme tokens as CSS variables in `frontend/src/styles/tokens.css` (imported by `app.css`); dark variant |
| Icons | `lucide-svelte` + a few custom SVGs | One stroke style; icons never replaced by emoji |
| Markdown | `marked` + `dompurify` | Sanitized rendering only |
| Bridge | `@wailsio/runtime` + generated `frontend/bindings/` | Regenerate after Go service changes |

No UI component library. The UI is split feature-first: every feature owns `frontend/src/features/<name>/` (screens, components, state, api, routes), shared presentational primitives live in `frontend/src/lib/ui/<group>/`, and the app shell lives in `frontend/src/shell/`. Full tree and import rules: [STRUCTURE.md](STRUCTURE.md) §4.

---

## 2. Shell & navigation

### 2.1 Desktop (≥ 900 px)

- **Sidebar** (permanent): brand mark + name (ইসলামিক সহায়িকা), grouped navigation, compact footer (storage/sync status, settings).
- **Top bar**: global search trigger, Hijri + Bangla date, AI assistant toggle, notifications.
- **Main content** with a comfortable max width (reading screens center the column).
- **AI side drawer** docked to the right (see §9).
- **Overlays**: toast host, modal host, command palette.

### 2.2 Mobile & tablet (< 900 px)

- **Sidebar → off-canvas drawer** opened by the header menu button.
- **Compact top bar**: menu, screen title, search, notifications.
- **Bottom navigation** with 4 tabs + More, confirmed order:
  **হোম · কুরআন · নামাজ · AI · আরও** (Home · Quran · Prayer · AI · More).
- **More** opens a hub screen listing every other module: Hadith, Duas, Tasbih, Worship tracker, Journal, Calendar, Daily, Settings.
- **AI assistant opens full screen** on mobile (AI tab or the Home Ask-AI box).
- Safe areas respected: `viewport-fit=cover`, `env(safe-area-inset-*)`.
- Single-pane navigation inside readers (list → reader, with back control); the same pattern used for Notes in Persona.

### 2.3 System back (Android)

`MainActivity` routes hardware/gesture back through the shared `islamic-guide:back` event handled by `frontend/src/lib/platform/back.svelte.ts` (a stack of cancelable handlers). Modals, drawers, the mobile sidebar, reader panes, and the mobile AI screen register a handler and close first; at the root the host falls back to WebView history and exits.

### 2.4 Screens

| Screen | Module | Contents |
|---|---|---|
| **Home** (হোম) | `HomeService` aggregate | See §2.5 |
| **Quran** (কুরআন) | `quran` | Surah list (number, name, Bangla meaning, revelation place), last-read card, search, bookmarks, reader with translation, adjustable Arabic/translation size, verse actions (bookmark, copy, share), jump to ayah |
| **Hadith** | `hadith` | Collection list (installed packs), book/chapter list, reader (Arabic + Bangla), search, bookmarks |
| **Prayer** (নামাজ) | `prayer` | Next prayer + today's five times, monthly view, location + calculation method settings, **Qibla** tab with compass/bearing |
| **Duas** | `duas` | Categories, morning/evening adhkar with progress checkboxes, dua detail (Arabic, transliteration, Bangla meaning, reference), bookmarks |
| **Tasbih** | `tasbih` | Large tap counter, target, preset picker, haptic/visual feedback, session history |
| **Worship** (ইবাদত) | `worship` | Today's checklist (5 farz, sunnah, witr, tilawat, zikr…), **qaza ledger** (which prayer, how many, mark as made up), **habit tracker** with streaks and heatmap |
| **Journal** | `journal` | Entry list, editor (Markdown), tags, search |
| **Calendar** | `calendar` | Hijri month view with Gregorian + Bangla dates, Islamic observances, user events and reminders |
| **Daily** | `daily` | Today's ayah & daily hadith card, archive by date, share |
| **AI** | `ai` | Chat full screen on mobile; drawer content on desktop (§9) |
| **Settings** (সেটিংস) | core | Profile/timezone, location & prayer method, appearance (theme), content & storage (packs, sizes, compact), AI providers & audit, MCP, backup & restore, language, about |
| **Search** | `search` aggregate | Global search across Quran, hadith, duas, journal, bookmarks; grouped results |

### 2.5 Home screen (confirmed content)

Ordered top → bottom on mobile (two-column grid on desktop):

1. **Header**: Bangla greeting + today's **Hijri and Bangla date**.
2. **Next prayer card**: current/next prayer name, live countdown, today's five prayer times.
3. **Ask AI box**: single-line input that opens the AI chat with the typed question.
4. **Daily ayah / daily hadith card**: Arabic + Bangla translation + reference, taps open the reader.
5. **Continue reading**: last Quran position (surah:ayah, surah name, progress) → resumes the reader.
6. **Ibadah summary**: today's namaz status (৫ ওয়াক্ত), sunnah performed, **qaza remaining**, habit progress rings — taps open Worship tracker.
7. **Quick actions**: Tasbih, Duas, Qibla, Hadith (icon + short Bangla label).

The layout is card-light (borders over shadows), scannable, and calm: no hero banners, no promos, no greeting spam.

---

## 3. State & data flow

- **Shared stores** (`frontend/src/lib/stores/`, Svelte 5 runes) — cross-feature state only:
  - `app.svelte.ts` — active route + params, navigation/back stack, user profile, server status.
  - `theme.svelte.ts` — `system | light | dark`, persisted in settings, applied as `.dark` on `<html>`; pure CSS variables make charts/SVGs adapt.
  - `palette.svelte.ts` — command palette / global search open state.
  - `notifications.svelte.ts` — reminder feed and unread count.
- **Feature state** (`frontend/src/features/<name>/state/*.svelte.ts`, one concern per file) — e.g. `features/quran/state/reader.svelte.ts` (font sizes, translation visibility), `search.svelte.ts`, `bookmarks.svelte.ts`; `features/ai/state/chat.svelte.ts` (sessions, streaming text, pending approvals, drawer open state).
- **Data loading**: each screen loads through its feature's `api.ts` (wrapping `frontend/src/lib/api/<service>.ts`) in `onMount`/`$effect`, subscribes to `islamic-guide:changed`, reloads only its module (debounced ~150 ms), and applies returned records from mutations immediately. No global cache library. A feature never imports another feature's internals — only its `index.ts` public surface when truly needed.
- **Events**: thin typed wrappers over Wails events in `lib/api/events.ts` for every event in [BACKEND.md](BACKEND.md) §10 (`ai:delta`, `ai:tool`, `ai:approval-request`, `reminder:fired`, `backup:progress`, `content:progress`, `server:status`).
- **Errors**: every API call wrapped in `try/catch`; errors surface as Bangla toasts; empty states give one clear next action; loading uses light skeletons (no spinners on full pages).

---

## 4. Shared UI kit (`frontend/src/lib/ui/`) & feature components

**Shared primitives** — presentational only, no backend calls, grouped folders (one component per file, each ≤ 250 lines; see [STRUCTURE.md](STRUCTURE.md) §4.1):

- `forms/` — `Button`, `IconButton`, `Input`, `Select`, `Textarea`, `Checkbox`, `Switch`, `SearchInput`, `Stepper`
- `overlay/` — `Modal`, `Drawer`, `ConfirmDialog`, `Toast`, `ToastHost`, `ModalHost`
- `layout/` — `PageHeader`, `SectionTitle`, `Tabs`, `Card`, `EmptyState`, `Skeleton`, `BottomSheet`
- `data/` — `Badge`, `Chip`, `Table`, `ProgressBar`, `ProgressRing`, `Heatmap`
- `text/` — `ArabicText`, `BanglaNumber`, `CitationChip`, `AppIconMark`, `GeometricDivider`

**Feature-owned components** live in `frontend/src/features/<name>/components/`; the shell owns `Sidebar`, `TopBar`, `MobileDrawer`, `BottomNav` (`frontend/src/shell/`).

| Component | Lives in | Notes |
|---|---|---|
| `ArabicText` *(shared)* | `lib/ui/text/` | `lang="ar" dir="rtl"`, Noto Naskh Arabic, never strips harakat/pause marks, user-size aware |
| `CitationChip` *(shared)* | `lib/ui/text/` | Tappable reference (২:২৫৫, সহিহ বুখারি ১) → opens the reader at that record |
| `AyahRow` | `features/quran/components/` | Arabic + translation block + reference + verse actions; ayah number in 8-point star medallion |
| `SurahListItem` | `features/quran/components/` | Number, Arabic name, Bangla name/meaning, ayah count, revelation place |
| `HadithCard` | `features/hadith/components/` | Arabic, Bangla translation, grade/reference, bookmark |
| `DuaCard` | `features/duas/components/` | Arabic, transliteration, Bangla meaning, reference, bookmark |
| `PrayerTimesCard`, `QiblaCompass` | `features/prayer/components/` | Next prayer + five times row; bearing dial that rotates with the device compass on Android when available (manual fallback) |
| `DailyCard` | `features/daily/components/` | Today's ayah / daily hadith card shown on the Daily screen and re-exported for Home |
| `TasbihCounter` | `features/tasbih/components/` | Big tap target, count in Bangla digits, target ring |
| `WorshipChecklist`, `HabitHeatmap` | `features/worship/components/` | Farz/sunnah/witr check rows, qaza badge; CSS grid heatmap, token colors only |
| `AIToolCallCard`, `ApprovalCard`, `CitationList`, `Composer` | `features/ai/components/` | Tool row (running/done/failed), write/delete approval with Bangla actions, citation chips, input bar |
| `ContentPackCard` | `features/content/components/` | Installed/available pack, size, source, license, install/remove |

Component rules: props typed, no business logic, strings from i18n, tokens only (no raw hex in components), each interactive target ≥ 44 px on touch (≥ 32 px minimum for compact controls). A component belongs in `lib/ui/` only if it is generic or reused by 2+ features; otherwise it stays inside its feature.

---

## 5. Reading experience (the core surface)

- **Quran reader:** one surah at a time (continuous scroll), each ayah as a row: Arabic (RTL, Noto Naskh Arabic, user-sized), then Bangla translation (Baloo Da 2), reference and actions. Navigation: surah list, previous/next surah, jump-to-ayah, "continue from last read". Translation visibility/size/choose-translation are reader settings persisted locally. Bookmarks toggle per ayah with instant feedback.
- **Hadith reader:** collection → book → hadith list → reader, same typography rules; Bangla translation below Arabic; grade/reference shown clearly.
- **Duas/Adhkar:** category list → dua cards; daily adhkar show checkable items with progress (`৩/৭`).
- **RTL & text safety:** Arabic blocks carry `lang="ar" dir="rtl"`; `marked`/DOMPurify never touch Arabic text directly (it is plain text rendered with preserved whitespace); copy/share copies the Arabic + Bangla translation + reference.
- **Mobile:** single pane; list and reader are separate views with back navigation registered on `islamic-guide:back`.
- **Numbers:** ayah numbers, counts, dates, page numbers shown in Bangla digits via `i18n/format.ts`.

---

## 6. Typography & fonts

All fonts are **self-hosted woff2** in `frontend/src/assets/fonts/`, declared with `@font-face` in `frontend/src/styles/typography.css` (`font-display: swap`, `unicode-range`, preloaded for the weights used above the fold). No remote font/CDN requests — works fully offline and keeps the CSP strict.

| Role | Font | Source / license | Notes |
|---|---|---|---|
| UI & Bangla text | **Baloo Da 2** | Google Fonts, OFL | Weights 400, 500, 600, 700, 800. Friendly, rounded Bangla with strong readability. Line-height 1.7–1.8 for Bangla body text (never below 1.5). No negative letter-spacing on Bangla. |
| Arabic (Quran, hadith, duas, adhkar) | **Noto Naskh Arabic** | Google Fonts, OFL | Weights 400–700. Classic Naskh with full harakat support; `line-height ≥ 2`; no letter-spacing; no text-transform. Reader size adjustable (default 28 px, range 22–44 px); translation size adjustable separately. |

Type scale (px / line-height): display 28/1.3 · h1 22/1.35 · h2 18/1.4 · h3 16/1.45 · body 15/1.75 · body-sm 13.5/1.7 · caption 12/1.5. Tabular numbers for counters and prayer countdowns.

---

## 7. Language & i18n

- **Bangla-only UI in v1.** Every string lives in `frontend/src/lib/i18n/bn/<namespace>.ts` (one file per feature namespace, merged in `bn/index.ts`); components never hardcode user-visible text. Adding English later = adding an `en/` folder + a locale switch; no component refactor.
- **Formatting** (`lib/i18n/format.ts`): Bangla numerals (`০১২৩৪৫৬৭৮৯`) for all displayed numbers, times, dates, and counters; Bangla month names; Hijri date formatting (`১ রজব ১৪৪৮ হিজরি`); relative time ("আজ", "গতকাল", "৩ দিন আগে"). Inputs accept Bangla or English digits and normalize.
- **Numbers in API/code stay Western**; conversion happens only at display.
- **Date/time:** stored UTC / ISO in backend; formatted in the user's local timezone (default `Asia/Dhaka`).
- **Arabic content** is always RTL and untranslated as scripture; translations/transliterations follow the UI language (Bangla now).
- **Future dual language:** layout tolerates longer English strings; avoid fixed-width buttons.

---

## 8. Design system (confirmed direction)

**Direction:** *Modern minimal with subtle Islamic geometry* — emerald, gold, and cream; light + dark themes following the system by default. Clean structure, generous spacing, restrained ornament. **No AI slop:** no purple/neon gradients, no glassmorphism, no emoji as icons, no decorative filler text, no clutter, no fake statistics. Every element earns its place.

### 8.1 Color palette

Tokens are CSS variables on `:root` (light) and `.dark` (dark) in `frontend/src/styles/tokens.css` (imported by `app.css`). Components use tokens only.

| Token | Light | Dark | Role |
|---|---|---|---|
| `--bg` | `#F8F4EA` | `#0C1411` | App background (warm cream / near-black green) |
| `--surface` | `#FFFFFF` | `#121D18` | Cards, sheets, reader surface |
| `--surface-muted` | `#F1EBDD` | `#18271F` | Secondary panels, input fills, skeletons |
| `--border` | `#E4DCCB` | `#25382F` | Hairline borders and dividers |
| `--text` | `#1C2A24` | `#E9EFEA` | Primary text |
| `--text-muted` | `#5F6F67` | `#9DB0A6` | Secondary text, captions |
| `--primary` | `#0F5B45` | `#46A883` | Emerald — primary actions, active nav, links |
| `--primary-hover` | `#0B4A38` | `#58B994` | Hover/active state |
| `--primary-soft` | `#E3F0EA` | `#16362B` | Selected chips, soft badges, active nav pill |
| `--primary-foreground` | `#FFFFFF` | `#06130E` | Text/icon on `--primary` |
| `--accent` | `#B8892F` | `#D8B25C` | Gold — accents, rules, icons, highlights, verse medallions |
| `--accent-soft` | `#F4E8CB` | `#2F2817` | Gold-tinted surfaces, badge backgrounds |
| `--accent-foreground` | `#3A2C0E` | `#F3E3BE` | Text on gold surfaces |
| `--success` | `#1D7A52` | `#4CB185` | Completed prayers/habits, success toasts |
| `--warning` | `#A96A12` | `#DBA548` | Qaza/pending warnings, degraded states |
| `--danger` | `#B23F36` | `#E17364` | Delete, errors, missed markers |
| `--info` | `#2C6A85` | `#6FA9C3` | Informational banners |
| `--overlay` | `rgba(12,20,17,.45)` | `rgba(0,0,0,.6)` | Modal/drawer backdrop |

Usage rules:

- **Emerald is the action color**; **gold is an accent, never a large fill** and never small text on cream (contrast) — gold is for 1–2 px rules, icons, verse-number medallions, focus flourishes, and `--accent-soft` badge surfaces with `--accent-foreground` text.
- Body text meets WCAG AA (≥ 4.5:1), large text ≥ 3:1, in both themes.
- Status colors are never the only signal — pair with an icon or Bangla label.
- No module-specific rainbow palette: all modules share the emerald/gold tokens; differentiation comes from icons and layout, not colors.

### 8.2 Theme modes

- `system` (default), `light`, `dark` — set in Settings → Appearance, persisted, applied instantly via `.dark` on `<html>` and `color-scheme`.
- Both themes are first-class: every screen, chart, heatmap, and SVG is checked in light and dark.
- Reading surface stays calm in dark mode (deep green-black, not pure black; text warm off-white, not pure white).

### 8.3 Islamic geometry — where it appears (and where it doesn't)

- **8-point star (Rub el Hizb / Khatim)** as the single recurring motif: ayah-number medallions, app icon, Remember/empty-state illustrations, a faint watermark (≤ 6% opacity) in the Home header band, thin geometric divider on section breaks.
- **Sparing use only:** never behind body text or Arabic scripture, never on dense data screens (prayer settings, qaza ledger tables), never tiled across full pages.
- **App icon** *(direction chosen by us)*: a flat 8-point geometric star medallion on a deep emerald field (`#0F5B45`), cream star line work (`#F8F4EA`), small gold crescent-and-star at the center (`#D9B25C`). No text, no gradients, no shadows, crisp at 16 px. One master `build/appicon.png` generates Windows `.ico`, Linux PNGs, and Android adaptive icon layers (foreground + solid emerald background).

### 8.4 Shape, spacing, elevation, motion

- **Radius:** sm 8 · md 12 · lg 16 · xl 20 · pill (chips/badges only). Cards use `md–lg`; buttons `md`; inputs `md`.
- **Spacing scale (px):** 4 · 8 · 12 · 16 · 20 · 24 · 32 · 40 · 48 · 64. Page padding: 16 mobile, 24–32 desktop. Card padding 16–20. Vertical rhythm between sections 24–32.
- **Elevation:** borders first. Shadows only for floating layers (modal, drawer, toast, bottom nav) — subtle, single-layer (`0 8px 24px rgba(12,20,17,.10)` light).
- **Motion:** 120–180 ms ease-out for hover/fade/press; 220 ms for drawers/modals; no bouncy or looping decorative animation; `prefers-reduced-motion` disables non-essential motion.
- **Touch & focus:** min 44 px touch targets for primary actions; visible `:focus-visible` ring in `--primary` with 2 px offset; keyboard navigation for desktop shells and palette.

### 8.5 Iconography

- Lucide icons (1.75 px stroke, 20/24 px) for standard actions.
- Small custom SVG set drawn on the same 24 px grid, same stroke weight: qibla compass, prayer beads (tasbih), mosque/dome, crescent, open mushaf, kaaba (for Qibla heading). No emoji anywhere in UI chrome.

### 8.6 Content & microcopy rules ("never AI slop")

- Bangla labels are short and literal: "নামাজ", "কুরআন", "কাযা", "সূরাহ", "আয়াত", "হাদিস", "দুআ", "সেটিংস".
- No exclamation marks, no cheerleading, no emoji, no filler sentences, no fake motivational quotes.
- Empty states: one clear Bangla sentence + one primary action.
- Numbers in Bangla digits; dates in Bangla/Hijri format.
- AI output styled with the same typography; citations are quiet chips, not banners.

---

## 9. AI assistant UX (confirmed layout)

- **Desktop:** right-side **drawer** (380–420 px, resizable to half screen), opened from the top bar or the Home Ask-AI box. It can stay open while the user browses; the current screen context is attached to new messages. Sessions list, new chat, streaming text with a working Stop button, copy.
- **Mobile:** **full-screen chat** screen opened from the AI bottom-nav tab or the Home Ask-AI box. Back gesture returns to the previous screen.
- **Inside the chat:**
  - Assistant text in Bangla, Markdown-sanitized, with `ArabicText` blocks rendered from structured tool data when quoting scripture.
  - `AIToolCallCard` rows (running / done / failed) with the tool's Bangla label.
  - `ApprovalCard` for write/delete tool calls: summary + Approve/Reject; delete always requires approval.
  - `CitationChip` under answers → opens Quran/Hadith/Dua at the exact reference.
  - **Disclaimer** (persistent, short, calm): "AI-এর উত্তর ভুল হতে পারে। দ্বীনি মাসআলায় নির্ভরযোগ্য আলেমের পরামর্শ নিন।" Shown under the composer and on the empty state.
  - **No provider configured:** calm setup card with a button to Settings → AI, not an error.
  - Empty state: brief explanation of what the assistant can do (Quran/hadith/dua খোঁজা, নামাজের সময়) + 3 example Bangla prompts.
  - Errors/offline: inline retry, typed in Bangla.

---

## 10. Responsive & accessibility rules

- Breakpoint: `< 900 px` mobile shell (drawer + bottom nav), `≥ 900 px` desktop shell (sidebar). Verified at 320, 360, 390, 412 px widths and tablet/desktop widths.
- All screens tested at phone (390×844) and desktop (1360×860) in light and dark before a milestone is "done".
- Arabic and Bangla text scale with OS/browser zoom and in-app reader font controls; no truncation of scripture.
- Color never the only indicator (icons + labels for prayer status, qaza, success/error).
- Dialogs scroll within the viewport on small screens; long Bangla strings wrap cleanly.

---

## 11. Widgets — every device *(kinds chosen by the project owner later)*

Widgets must feel native on each device while sharing one data source and one design language. The final widget kinds will be chosen by the owner; the architecture supports any kind that is a small read-mostly card plus optional settings. **Candidate kinds (proposals only, not final):** prayer times + next-prayer countdown · daily ayah / daily hadith · continue reading (Quran) · tasbih quick counter · ibadah summary (namaz / sunnah / qaza) · qaza summary · Hijri & Bangla date.

### 11.1 Desktop widget windows (Windows + Linux) — shared implementation

- Desktop widgets are real **frameless, transparent, always-on-top, fixed-grid Wails windows** created by the main app process (`internal/shell/widget_windows.go`). No separate executable, no per-OS UI code — one shared Svelte implementation for Windows and Linux.
- **Second frontend entry:** `frontend/widget.html` → `src/widget-main.ts` → `features/widgets/widget/WidgetRoot.svelte`. It reads the instance id from the URL (`widget.html?widget=<id>`), calls `WidgetsService.GetSnapshot(id)`, and renders the component for that kind. The main `index.html` bundle is untouched.
- **Live data:** widget windows update instantly on `widgets:snapshot` events and re-fetch on `islamic-guide:changed`; no polling.
- **Interaction:** a drag region moves the window (bounds are persisted); a click opens the main window at the related route (`app:open-route`, e.g. prayer widget → Prayer screen). Inline actions (e.g. tasbih +1) call the same backend service as the app, so the main UI updates live.
- **Footprints:** S = 180×180, M = 360×180, L = 360×360 (window sizes snap to these); each widget component is responsive inside its footprint and never scrolls.
- **Look:** the same tokens, fonts and numbers (Bangla digits) as the app; per-instance theme `system | light | dark` plus a calm `emerald` / `cream` surface option. Ornament is limited to a faint corner geometric watermark (≤ 6% opacity); data first. No title bars, no clutter, no "widget chrome" from other apps.

### 11.2 Android home-screen widgets — native host, shared data

- Android widgets are native **AppWidgets** (Java `AppWidgetProvider` + `RemoteViews` XML under `build/android/app/src/main/java/com/wails/app/widgets/` and `res/layout/widget_*`). WebView/Svelte cannot run inside a launcher widget, so the shared Go `widgets` feature writes precomputed snapshots to `<dataDir>/widgets/<instanceId>.json` and the provider only inflates the right layout and fills the current slot ([BACKEND.md](BACKEND.md) §3.6).
- **Offline by design:** snapshots carry upcoming days (prayer times for the next 7–14 days, daily ayah/hadith per date, Hijri dates) and a `nextRefreshAt` time; the provider reschedules itself with `AlarmManager`/`WorkManager` and keeps working while the app is closed. A stale snapshot shows the last-known values with a quiet refresh hint.
- **Sizes:** small (2×2), medium (4×2), large (4×4) layouts per kind, with light + dark resources mirroring `tokens.css`. Bangla text and digits are pre-formatted in the snapshot (no Bangla shaping inside `RemoteViews`).
- **Taps:** open the app and navigate straight to the related route (`app:open-route`).
- **Pinning:** the in-app manager uses `AppWidgetManager.requestPinAppWidget` (Android 8+); if the launcher does not support pinning, show two lines of Bangla instructions to add from the launcher's widget picker.
- No extra permissions are needed for widgets.

### 11.3 Widgets manager (in-app, route `widgets.manage`)

- Reached from **More** and Settings. Lists available kinds (live preview card from a real snapshot, short Bangla description, per-kind options) and added instances (size, theme, options, "রিফ্রেশ", remove).
- **Desktop:** "ডেস্কটপে যোগ করুন" opens a widget window; closing the window asks once whether to remove the widget.
- **Android:** "হোম স্ক্রিনে যোগ করুন" triggers the launcher pin request.
- Empty state: one short Bangla line explaining widgets + the available kinds. No marketing copy.

### 11.4 Rules

- Widgets are read-mostly; any write goes through the normal backend service with the same validation and audit rules.
- No business logic or calculations in widget components or Java providers — they render snapshot slots only.
- One component file per kind, ≤ 250 lines (500 hard cap). Strings via `lib/i18n/bn/widgets.ts` (Svelte side) or baked into snapshots by Go (Android side).
- Verified in light + dark at every footprint on desktop, and on the Android emulator launcher (pin, refresh at `nextRefreshAt`, tap-through) before the widget milestone is done.

---

## 12. Frontend verification

- `cd frontend && npm run check && npm run build` must pass every milestone.
- Regenerate bindings after any Go service/model change: `wails3 generate bindings -clean=true -ts -i`.
- Phone-width sweep (360/390/412 px light + dark) of every screen and open overlay before Android packaging; desktop sweep at 1360 px.
- Check: no hardcoded Bangla strings outside `lib/i18n/bn/`, no raw hex colors outside `frontend/src/styles/tokens.css`, no remote font/CDN requests; `task check:filelen` passes (no code file over 500 lines, [STRUCTURE.md](STRUCTURE.md) §1 R1).
- Confirm Android hardware back closes overlays, drawers, reader panes, and the mobile AI screen before exiting.
