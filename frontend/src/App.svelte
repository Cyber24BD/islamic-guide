<script lang="ts">
  import { onMount } from "svelte";
  import { getStatus, type Status } from "./lib/api/app";

  let status = $state<Status | null>(null);
  let error = $state("");

  onMount(async () => {
    try {
      status = await getStatus();
    } catch (e) {
      error = String(e);
    }
  });
</script>

<main class="min-h-screen bg-[var(--bg)] p-8 text-[var(--text)]">
  <h1 class="text-2xl font-bold">ইসলামিক সহায়িকা</h1>
  {#if status}
    <pre class="mt-4 rounded-lg bg-[var(--surface)] p-4 text-sm">{JSON.stringify(status, null, 2)}</pre>
  {:else if error}
    <p class="mt-4 text-[var(--danger)]">{error}</p>
  {:else}
    <p class="mt-4 text-[var(--text-muted)]">লোড হচ্ছে…</p>
  {/if}
</main>
