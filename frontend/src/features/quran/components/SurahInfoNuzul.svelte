<script lang="ts">
  import { ScrollText, Target, Users } from "lucide-svelte";
  import { t } from "../../../lib/i18n";
  import type { SurahInfo } from "../types";

  interface Props {
    info: SurahInfo;
  }

  let { info }: Props = $props();
</script>

<section class="nuzul-grid">
  {#if info.contextBn}
    <article class="card nuzul-card context-card">
      <span class="nuzul-icon"><ScrollText size={19} strokeWidth={1.75} /></span>
      <h2 class="nuzul-title">{t("quran.surahInfoContext")}</h2>
      <p class="nuzul-text">{info.contextBn}</p>
    </article>
  {/if}
  {#if info.reasonBn}
    <article class="card nuzul-card reason-card">
      <span class="nuzul-icon accent"><Target size={19} strokeWidth={1.75} /></span>
      <h2 class="nuzul-title">{t("quran.surahInfoReason")}</h2>
      <p class="nuzul-text">{info.reasonBn}</p>
    </article>
  {/if}
  {#if info.audienceBn}
    <article class="card nuzul-card audience-card">
      <span class="nuzul-icon"><Users size={19} strokeWidth={1.75} /></span>
      <h2 class="nuzul-title">{t("quran.surahInfoAudience")}</h2>
      <p class="nuzul-text">{info.audienceBn}</p>
    </article>
  {/if}
</section>

<style>
  .nuzul-grid {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 14px;
    align-items: stretch;
  }
  .nuzul-card {
    display: flex;
    flex-direction: column;
    gap: 8px;
    min-width: 0;
  }
  .context-card {
    grid-column: 1 / -1;
  }
  .nuzul-icon {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 38px;
    height: 38px;
    border-radius: var(--radius-md);
    background: var(--primary-soft);
    color: var(--primary);
  }
  .nuzul-icon.accent {
    background: var(--accent-soft);
    color: var(--accent-foreground);
  }
  .nuzul-title {
    margin: 2px 0 0;
    font-size: var(--type-h3);
    font-weight: 700;
    line-height: 1.45;
  }
  .nuzul-text {
    margin: 0;
    font-size: var(--type-sm);
    line-height: 2;
    color: var(--text);
    text-align: start;
    white-space: pre-line;
  }
  .reason-card {
    border-color: var(--accent-soft);
    background: linear-gradient(150deg, var(--accent-soft), var(--surface) 55%);
  }
  @media (max-width: 760px) {
    .nuzul-grid {
      grid-template-columns: minmax(0, 1fr);
    }
  }
</style>
