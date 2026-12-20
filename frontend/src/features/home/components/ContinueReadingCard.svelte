<script lang="ts">
  import { ArrowUpRight, BookOpenText } from "lucide-svelte";
  import { t } from "../../../lib/i18n";
  import { toBn } from "../../../lib/i18n/format";
  import { app } from "../../../lib/stores/app.svelte";
  import type { LastRead } from "../types";

  let { lastRead }: { lastRead: LastRead | null } = $props();

  function open() {
    if (!lastRead) {
      app.navigate("quran.home");
      return;
    }
    app.navigate("quran.surah", { surah: lastRead.surah, ayah: lastRead.ayah });
  }
</script>

<section class="card cont-card">
  <header class="row-between">
    <span class="section-label" style="margin:0">{t("home.continueReading")}</span>
    <span class="icon-box"><BookOpenText size={18} strokeWidth={1.75} /></span>
  </header>

  {#if lastRead}
    <div class="cont-ref">
      <span class="cont-surah">{lastRead.surahNameBn}</span>
      <span class="badge badge-primary">{t("quran.ayah")} {toBn(lastRead.ayah)}</span>
    </div>
    <p class="cont-ar" lang="ar" dir="rtl">{lastRead.textAr}</p>
    <p class="cont-bn clamp-2">{lastRead.textBn}</p>
    <button type="button" class="btn btn-primary cont-btn" onclick={open}>
      {t("home.continueFrom", { surah: lastRead.surahNameBn, ayah: toBn(lastRead.ayah) })}
      <ArrowUpRight size={16} strokeWidth={2} />
    </button>
  {:else}
    <p class="cont-empty">{t("home.noLastRead")}</p>
    <button type="button" class="btn btn-secondary cont-btn" onclick={open}>
      {t("home.startReading")}
      <ArrowUpRight size={16} strokeWidth={2} />
    </button>
  {/if}
</section>

<style>
  .cont-card {
    display: flex;
    flex-direction: column;
    gap: 10px;
  }
  .cont-ref {
    display: flex;
    align-items: center;
    gap: 8px;
    flex-wrap: wrap;
  }
  .cont-surah {
    font-size: var(--type-h3);
    font-weight: 700;
  }
  .cont-ar {
    margin: 0;
    font-family: var(--font-arabic);
    font-size: 1.25em;
    line-height: 2;
    text-align: right;
    color: var(--text);
  }
  .cont-bn {
    margin: 0;
    font-size: var(--type-sm);
    color: var(--text-muted);
    line-height: 1.8;
  }
  .cont-empty {
    margin: 4px 0;
    color: var(--text-muted);
    font-size: var(--type-sm);
  }
  .cont-btn {
    width: 100%;
    margin-top: auto;
    gap: 8px;
  }
</style>
