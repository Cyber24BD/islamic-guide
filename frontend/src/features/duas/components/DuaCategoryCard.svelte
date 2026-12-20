<script lang="ts">
  import { Sun, Moon, Utensils, Compass, Heart, Sparkles, HandHeart, NotebookPen } from "lucide-svelte";
  import { t } from "../../../lib/i18n";
  import { toBn } from "../../../lib/i18n/format";
  import type { DuaCategory } from "../types";

  let { category, onopen }: { category: DuaCategory; onopen: () => void } = $props();

  const ICONS: Record<string, typeof Sun> = {
    sun: Sun,
    moon: Moon,
    utensils: Utensils,
    compass: Compass,
    heart: Heart,
    sparkles: Sparkles,
    custom: NotebookPen,
  };
  const Icon = $derived(ICONS[category.icon] ?? HandHeart);
</script>

<button type="button" class="card card-hover cat-card" onclick={onopen}>
  <span class="icon-box"><Icon size={19} strokeWidth={1.75} /></span>
  <span class="cat-body">
    <span class="cat-title">{category.titleBn}</span>
    <span class="cat-desc clamp-2">{category.descriptionBn}</span>
  </span>
  <span class="badge badge-accent cat-count">{toBn(category.duaCount)} {t("duas.daily")}</span>
</button>

<style>
  .cat-card {
    display: flex;
    align-items: flex-start;
    gap: 11px;
    padding: 14px;
    text-align: start;
    color: var(--text);
    min-width: 0;
  }
  .cat-body {
    display: flex;
    flex-direction: column;
    gap: 2px;
    flex: 1;
    min-width: 0;
  }
  .cat-title {
    font-size: var(--type-body);
    font-weight: 600;
    line-height: 1.5;
  }
  .cat-desc {
    font-size: var(--type-caption);
    color: var(--text-muted);
    line-height: 1.7;
  }
  .cat-count {
    flex-shrink: 0;
  }
  @media (max-width: 420px) {
    .cat-count {
      display: none;
    }
  }
</style>
