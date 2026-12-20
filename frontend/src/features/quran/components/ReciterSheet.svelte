<script lang="ts">
  import { Check, Headphones } from "lucide-svelte";
  import { t } from "../../../lib/i18n";
  import Modal from "../../../lib/ui/overlay/Modal.svelte";
  import { player } from "../state/player.svelte";

  interface Props {
    open: boolean;
    onclose: () => void;
  }

  let { open, onclose }: Props = $props();
  let switching = $state("");

  async function choose(id: string): Promise<void> {
    if (switching) return;
    if (id === player.reciterId) {
      onclose();
      return;
    }
    switching = id;
    try {
      await player.setReciter(id);
      onclose();
    } finally {
      switching = "";
    }
  }
</script>

<Modal {open} title={t("quran.reciters")} {onclose}>
  {#if player.reciters.length === 0}
    <p class="hint">{t("quran.loadingReciters")}</p>
  {:else}
    <div class="reciter-list" role="listbox" aria-label={t("quran.reciters")}>
      {#each player.reciters as r (r.id)}
        <button
          type="button"
          class="reciter-option {r.id === player.reciterId ? 'selected' : ''}"
          role="option"
          aria-selected={r.id === player.reciterId}
          disabled={Boolean(switching)}
          onclick={() => void choose(r.id)}
        >
          <span class="reciter-icon"><Headphones size={18} strokeWidth={1.75} /></span>
          <span class="reciter-body">
            <span class="reciter-line">
              <span class="reciter-name">{r.nameBn}</span>
              <span class="reciter-style">{r.style === "mujawwad" ? t("quran.styleMujawwad") : t("quran.styleMurattal")}</span>
            </span>
            <span class="reciter-latin">{r.nameEn}</span>
            {#if r.noteBn}<span class="reciter-note">{r.noteBn}</span>{/if}
          </span>
          <span class="reciter-ar" lang="ar" dir="rtl">{r.nameAr}</span>
          {#if r.id === player.reciterId}
            <span class="reciter-check"><Check size={17} strokeWidth={2.25} /></span>
          {/if}
        </button>
      {/each}
    </div>
    <p class="source-note">{t("quran.audioSource")}</p>
  {/if}
</Modal>

<style>
  .reciter-list {
    display: flex;
    flex-direction: column;
    gap: 8px;
  }
  .reciter-option {
    display: flex;
    align-items: center;
    gap: 10px;
    width: 100%;
    padding: 11px 12px;
    text-align: start;
    background: var(--surface);
    border: 1px solid var(--border);
    border-radius: var(--radius-md);
    color: var(--text);
    transition: border-color var(--transition-fast), background var(--transition-fast);
  }
  .reciter-option:hover:not(:disabled) {
    border-color: var(--primary);
  }
  .reciter-option.selected {
    border-color: var(--primary);
    background: var(--primary-soft);
  }
  .reciter-option:disabled {
    opacity: 0.6;
    cursor: wait;
  }
  .reciter-icon {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 36px;
    height: 36px;
    flex-shrink: 0;
    border-radius: 50%;
    background: var(--accent-soft);
    color: var(--accent-foreground);
  }
  .reciter-body {
    display: flex;
    flex-direction: column;
    gap: 1px;
    flex: 1;
    min-width: 0;
  }
  .reciter-line {
    display: flex;
    align-items: center;
    gap: 8px;
    flex-wrap: wrap;
  }
  .reciter-name {
    font-weight: 600;
    font-size: var(--type-sm);
  }
  .reciter-style {
    padding: 1px 8px;
    border-radius: var(--radius-pill);
    background: var(--surface-muted);
    color: var(--text-muted);
    font-size: 11px;
    font-weight: 600;
  }
  .reciter-latin {
    font-size: var(--type-caption);
    color: var(--text-muted);
  }
  .reciter-note {
    font-size: var(--type-caption);
    color: var(--text-muted);
    line-height: 1.6;
  }
  .reciter-ar {
    font-family: var(--font-arabic);
    font-size: 18px;
    color: var(--primary);
    white-space: nowrap;
    flex-shrink: 0;
  }
  .reciter-check {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 26px;
    height: 26px;
    flex-shrink: 0;
    border-radius: 50%;
    background: var(--primary);
    color: var(--primary-foreground);
  }
  .source-note {
    margin: 14px 0 0;
    font-size: var(--type-caption);
    line-height: 1.7;
    color: var(--text-muted);
  }
  @media (max-width: 520px) {
    .reciter-ar {
      display: none;
    }
  }
</style>
