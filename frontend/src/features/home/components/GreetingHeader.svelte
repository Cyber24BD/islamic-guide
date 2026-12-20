<script lang="ts">
  import { toBn, formatLongDateBn, formatDateBn } from "../../../lib/i18n/format";
  import type { Dashboard } from "../types";

  let { data }: { data: Dashboard } = $props();

  const hijri = $derived(data.hijri);
  const gregorian = $derived(data.date ? formatLongDateBn(data.date) : "");
  const name = $derived(data.greeting?.name ? data.greeting.name : "");
  const weekday = $derived(hijri?.weekdayBn ?? (data.date ? formatDateBn(data.date) : ""));
</script>

<header class="greet">
  <div class="greet-main">
    <p class="greet-salam">{data.greeting?.textBn ?? ""}{name ? `, ${name}` : ""}</p>
    <h1 class="greet-date">{hijri?.formatted ?? weekday}</h1>
    <p class="greet-sub">{gregorian}{hijri?.banglaDate ? ` · ${hijri.banglaDate}` : ""}</p>
  </div>
  {#if hijri}
    <div class="greet-badge" aria-hidden="true">
      <span class="greet-hijri-day">{toBn(hijri.day)}</span>
      <span class="greet-hijri-month">{hijri.monthBn}</span>
    </div>
  {/if}
</header>

<style>
  .greet {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 16px;
    margin-bottom: 20px;
  }
  .greet-main {
    min-width: 0;
  }
  .greet-salam {
    margin: 0;
    font-size: var(--type-h2);
    font-weight: 600;
    color: var(--primary);
  }
  .greet-date {
    margin: 2px 0 0;
    font-size: var(--type-display);
    font-weight: 700;
    line-height: 1.35;
  }
  .greet-sub {
    margin: 4px 0 0;
    color: var(--text-muted);
    font-size: var(--type-sm);
  }
  .greet-badge {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    width: 68px;
    height: 68px;
    flex-shrink: 0;
    border-radius: var(--radius-lg);
    background: var(--accent-soft);
    color: var(--accent-foreground);
    border: 1px solid var(--border);
    line-height: 1.2;
  }
  .greet-hijri-day {
    font-size: 24px;
    font-weight: 700;
  }
  .greet-hijri-month {
    font-size: 11px;
    font-weight: 600;
  }
  @media (max-width: 599px) {
    .greet-date {
      font-size: var(--type-h1);
    }
    .greet-badge {
      width: 58px;
      height: 58px;
    }
    .greet-hijri-day {
      font-size: 20px;
    }
  }
</style>
