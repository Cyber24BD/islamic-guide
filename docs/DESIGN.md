# Islamic Guide — Design System (final v0.1)

Source of truth for tokens is `frontend/src/styles/tokens.css`. Components use CSS variables exclusively;
raw hex values never appear outside that file.

## 1. Identity

- **Name:** Islamic Guide · **Bangla:** ইসলামিক সহায়িকা · **App ID:** `com.islamicguide.app`
- **Motif:** 8-point star (Rub el Hizb / Khatim). Used for ayah medallions, the brand mark, the app icon
  and a ≤6% watermark in the Home greeting band. Never behind scripture or on dense tables.
- **Tone:** calm, literal Bangla microcopy. No exclamation marks, emoji, filler lines or fake statistics.

## 2. Colour tokens

| Token | Light | Dark | Role |
|---|---|---|---|
| `--bg` | `#F8F4EA` | `#0C1411` | App background (warm cream / green-black) |
| `--surface` | `#FFFFFF` | `#121D18` | Cards, reader, sheets |
| `--surface-muted` | `#F1EBDD` | `#18271F` | Inputs, skeletons, secondary panels |
| `--border` | `#E4DCCB` | `#25382F` | Hairline dividers |
| `--text` | `#1C2A24` | `#E9EFEA` | Primary text |
| `--text-muted` | `#5F6F67` | `#9DB0A6` | Secondary text |
| `--primary` | `#0F5B45` | `#46A883` | Emerald action colour |
| `--primary-hover` | `#0B4A38` | `#58B994` | Hover |
| `--primary-soft` | `#E3F0EA` | `#16362B` | Active nav, selected chips |
| `--primary-foreground` | `#FFFFFF` | `#06130E` | Text on primary |
| `--accent` | `#B8892F` | `#D8B25C` | Gold rules, icons, medallions (never large fills / small text on cream) |
| `--accent-soft` | `#F4E8CB` | `#2F2817` | Gold badges |
| `--accent-foreground` | `#3A2C0E` | `#F3E3BE` | Text on gold badges |
| `--success` | `#1D7A52` | `#4CB185` | Completion |
| `--warning` | `#A96A12` | `#DBA548` | Qaza/pending |
| `--danger` | `#B23F36` | `#E17364` | Delete/error |
| `--info` | `#2C6A85` | `#6FA9C3` | Information |
| `--overlay` | `rgba(12,20,17,.45)` | `rgba(0,0,0,.6)` | Backdrop |

Extra derived tokens: `--primary-soft-strong`, `--surface-raised`, `--shadow-floating`, `--focus-ring`.
Status is always paired with an icon and/or Bangla label.

## 3. Typography

- **UI/Bangla:** Baloo Da 2 (self-hosted woff2, weights 400/500/600/700/800), line-height 1.7 for body.
- **Arabic:** Noto Naskh Arabic (400/700), `line-height ≥ 2`, `dir="rtl"`, `lang="ar"`, no letter-spacing.
- Scale: display 28/1.3 · h1 22/1.35 · h2 18/1.4 · h3 16/1.45 · body 15/1.75 · sm 13.5/1.7 ·
  caption 12/1.5. Counters use `font-variant-numeric: tabular-nums`.
- All displayed numbers use Bangla digits (০–৯); API values remain Western.

## 4. Shape, spacing, elevation, motion

- Radius: sm 8 · md 12 · lg 16 · xl 20 · pill 999.
- Spacing scale: 4, 8, 12, 16, 20, 24, 32, 40, 48, 64. Page padding 16 mobile / 24–32 desktop.
- Borders first; floating layers get one soft shadow (`--shadow-floating`).
- Motion 140–220 ms ease-out; `prefers-reduced-motion` disables transitions.
- Focus: 2 px `--primary` outline with 2 px offset. Touch targets ≥ 44 px for primary controls.

## 5. Icons

- `lucide-svelte` (1.75 px stroke, 20/24 px) for standard actions.
- Custom 24 px line SVGs in `frontend/src/assets/icons/`: qibla compass, tasbih beads, mosque dome,
  crescent, open mushaf, 8-point star medallion. No emoji in chrome.

## 6. App icon

Master `build/appicon.png` (1024×1024): flat deep-emerald (`#0F5B45`) field, cream (`#F8F4EA`) 8-point
star line work, gold (`#D8B25C`) crescent-and-star at centre; no text, gradients or shadows. Exports:
Windows `.ico` (16–256), Linux PNGs (16–512), Android adaptive foreground + solid emerald background.

## 7. Layout rules

- Desktop ≥900 px: permanent 248 px sidebar, 60 px top bar, centred content max-width 1180 px, AI drawer
  400 px docked right when open.
- Mobile <900 px: compact 56 px top bar, off-canvas sidebar, fixed bottom nav (হোম · কুরআন · নামাজ · AI ·
  আরও) with safe-area inset, single-pane readers with back handling.
- Cards use hairline border + radius lg + 16–20 px padding; section rhythm 24–32 px.
- Breakpoints verified: 320, 360, 390, 412, 768, 900, 1360 px; light and dark.
