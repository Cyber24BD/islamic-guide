<script lang="ts">
  import { t } from "../../../lib/i18n";
  import { app } from "../../../lib/stores/app.svelte";
  import Tabs from "../../../lib/ui/layout/Tabs.svelte";

  let { active }: { active: "today" | "qaza" | "habits" } = $props();

  const tabs = $derived([
    { id: "today", label: t("worship.today") },
    { id: "qaza", label: t("worship.qaza") },
    { id: "habits", label: t("worship.habits") },
  ]);

  function select(id: string): void {
    if (id === active) return;
    if (id === "today") app.replace("worship.today");
    else if (id === "qaza") app.replace("worship.qaza");
    else app.replace("worship.habits");
  }
</script>

<div class="worship-tabs">
  <Tabs {tabs} {active} onselect={select} />
</div>

<style>
  .worship-tabs {
    margin-bottom: 14px;
  }
</style>
