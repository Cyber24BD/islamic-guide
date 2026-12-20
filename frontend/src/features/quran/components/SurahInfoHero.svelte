<script lang="ts">
  import { BookOpen, Clock3, ListOrdered, MapPin } from "lucide-svelte";
  import { t } from "../../../lib/i18n";
  import { toBn } from "../../../lib/i18n/format";
  import type { SurahInfo } from "../types";

  interface Props {
    info: SurahInfo;
  }

  let { info }: Props = $props();
  const placeLabel = $derived(info.revelation === "meccan" ? t("quran.surahInfoMeccan") : t("quran.surahInfoMedinan"));
</script>

<section class="card info-hero">
  <div class="hero-top">
    <div class="hero-medallion">
      <span class="hero-num">{toBn(info.surahId)}</span>
      <span class="hero-num-label">{t("quran.surah")}</span>
    </div>
    <div class="hero-names">
      <h1>{info.nameBn}</h1>
      <p class="hero-ar" lang="ar" dir="rtl">{info.nameAr}</p>
      <p class="hero-meaning">{info.meaningBn}</p>
    </div>
  </div>

  <div class="hero-chips">
    <span class="info-chip place {info.revelation}">
      <MapPin size={14} strokeWidth={1.9} />
      {t("quran.surahInfoRevelationPlace")}: <strong>{placeLabel}</strong>
    </span>
    <span class="info-chip">
      <BookOpen size={14} strokeWidth={1.9} />
      {toBn(info.ayahCount)} {t("quran.ayahs")}
    </span>
    {#if info.revelationOrder > 0}
      <span class="info-chip">
        <ListOrdered size={14} strokeWidth={1.9} />
        {t("quran.surahInfoOrder")}: <strong>{t("quran.surahInfoOrderValue", { n: toBn(info.revelationOrder) })}</strong>
      </span>
    {/if}
    {#if info.pagesBn}
      <span class="info-chip">
        <Clock3 size={14} strokeWidth={1.9} />
        {t("quran.surahInfoPages")}: <strong>{info.pagesBn}</strong>
      </span>
    {/if}
    {#if info.sajdahAyah > 0}
      <span class="info-chip accent">
        {t("quran.surahInfoSajdah")}: <strong>{t("quran.surahInfoSajdahValue", { ayah: toBn(info.sajdahAyah) })}</strong>
      </span>
    {/if}
  </div>

  {#if info.otherNamesBn}
    <div class="other-names">
      <span class="other-label">{t("quran.surahInfoOtherNames")}</span>
      <span class="other-value">{info.otherNamesBn}</span>
    </div>
  {/if}
</section>

<style>
  .info-hero {
    display: flex;
    flex-direction: column;
    gap: 14px;
    background: linear-gradient(135deg, var(--accent-soft) 0%, var(--surface) 48%, var(--primary-soft) 100%);
    overflow: hidden;
  }
  .hero-top {
    display: flex;
    align-items: center;
    gap: 16px;
    flex-wrap: wrap;
  }
  .hero-medallion {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    width: 78px;
    height: 78px;
    flex-shrink: 0;
    border-radius: 20px;
    background: var(--primary);
    color: var(--primary-foreground);
    box-shadow: var(--shadow-sm);
  }
  .hero-num {
    font-size: var(--type-h1);
    font-weight: 800;
    line-height: 1.1;
    font-variant-numeric: tabular-nums;
  }
  .hero-num-label {
    font-size: 10px;
    opacity: 0.86;
    font-weight: 600;
  }
  .hero-names {
    flex: 1;
    min-width: 180px;
    display: flex;
    flex-direction: column;
    gap: 2px;
  }
  .hero-names h1 {
    margin: 0;
    font-size: var(--type-h1);
    font-weight: 700;
    line-height: 1.35;
  }
  .hero-ar {
    margin: 0;
    font-family: var(--font-arabic);
    font-size: 1.45em;
    font-weight: 600;
    color: var(--primary);
    line-height: 1.7;
  }
  .hero-meaning {
    margin: 0;
    font-size: var(--type-caption);
    color: var(--text-muted);
  }
  .hero-chips {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
  }
  .info-chip {
    display: inline-flex;
    align-items: center;
    gap: 5px;
    padding: 6px 11px;
    border-radius: var(--radius-pill);
    background: var(--surface);
    border: 1px solid var(--border);
    color: var(--text-muted);
    font-size: var(--type-caption);
    line-height: 1.5;
  }
  .info-chip strong {
    color: var(--text);
    font-weight: 700;
  }
  .info-chip.place.meccan {
    background: var(--accent-soft);
    border-color: var(--accent-soft);
    color: var(--accent-foreground);
  }
  .info-chip.place.meccan strong {
    color: var(--accent-foreground);
  }
  .info-chip.place.medinan {
    background: var(--primary-soft);
    border-color: var(--primary-soft);
    color: var(--primary);
  }
  .info-chip.place.medinan strong {
    color: var(--primary);
  }
  .info-chip.accent {
    background: var(--accent-soft);
    border-color: var(--accent-soft);
    color: var(--accent-foreground);
  }
  .info-chip.accent strong {
    color: var(--accent-foreground);
  }
  .other-names {
    display: flex;
    align-items: baseline;
    gap: 8px;
    flex-wrap: wrap;
    padding-top: 10px;
    border-top: 1px solid var(--border);
  }
  .other-label {
    font-size: var(--type-caption);
    font-weight: 700;
    color: var(--text-muted);
    flex-shrink: 0;
  }
  .other-value {
    font-size: var(--type-sm);
    color: var(--text);
    line-height: 1.7;
  }
  @media (max-width: 480px) {
    .hero-medallion {
      width: 64px;
      height: 64px;
      border-radius: 16px;
    }
    .hero-ar {
      font-size: 1.25em;
    }
  }
</style>
