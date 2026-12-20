<script lang="ts">
  import { HandHeart, ScrollText } from "lucide-svelte";
  import { t } from "../../../lib/i18n";
  import { app } from "../../../lib/stores/app.svelte";
  import GlyphTasbih from "../../../lib/ui/icons/GlyphTasbih.svelte";
  import GlyphQibla from "../../../lib/ui/icons/GlyphQibla.svelte";

  const actions = [
    { key: "tasbih", labelKey: "home.quickTasbih", route: "tasbih.home", kind: "glyph" as const },
    { key: "duas", labelKey: "home.quickDuas", route: "duas.home", kind: "dua" as const },
    { key: "qibla", labelKey: "home.quickQibla", route: "prayer.qibla", kind: "qibla" as const },
    { key: "hadith", labelKey: "home.quickHadith", route: "hadith.home", kind: "hadith" as const },
  ];
</script>

<section>
  <h2 class="section-title">{t("home.quickActions")}</h2>
  <div class="quick-grid">
    {#each actions as a (a.key)}
      <button type="button" class="quick-tile card card-hover" onclick={() => app.navigate(a.route)}>
        <span class="icon-box {a.key === 'qibla' ? 'accent' : ''}">
          {#if a.kind === "glyph"}
            <GlyphTasbih size={20} />
          {:else if a.kind === "qibla"}
            <GlyphQibla size={20} />
          {:else if a.kind === "dua"}
            <HandHeart size={19} strokeWidth={1.75} />
          {:else}
            <ScrollText size={19} strokeWidth={1.75} />
          {/if}
        </span>
        <span class="quick-label">{t(a.labelKey)}</span>
      </button>
    {/each}
  </div>
</section>

<style>
  .quick-grid {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 10px;
  }
  .quick-tile {
    display: flex;
    align-items: center;
    gap: 10px;
    padding: 12px;
    min-height: 64px;
    text-align: start;
    color: var(--text);
  }
  .quick-tile .accent {
    background: var(--accent-soft);
    color: var(--accent-foreground);
  }
  .quick-label {
    font-size: var(--type-sm);
    font-weight: 600;
  }
</style>
