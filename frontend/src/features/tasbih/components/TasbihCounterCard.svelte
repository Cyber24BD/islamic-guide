<script lang="ts">
  import { Check, RotateCcw, Square } from "lucide-svelte";
  import { t } from "../../../lib/i18n";
  import { toBn } from "../../../lib/i18n/format";
  import Button from "../../../lib/ui/forms/Button.svelte";
  import type { Session } from "../types";

  interface Props {
    session: Session;
    counting: boolean;
    flash: boolean;
    busy: boolean;
    ontap: () => void;
    onreset: () => void;
    onend: () => void;
  }

  let { session, counting, flash, busy, ontap, onreset, onend }: Props = $props();

  const percent = $derived(session.target > 0 ? Math.min(100, (session.count / session.target) * 100) : 0);
  const remaining = $derived(Math.max(0, session.target - session.count));
  const R = 104;
  const CIRC = 2 * Math.PI * R;
</script>

<section class="card counter-card">
  <div class="row-between counter-head">
    <span class="badge badge-primary">{session.active ? t("tasbih.activeSession") : t("tasbih.completed")}</span>
    <span class="chip">{t("tasbih.target")}: {toBn(session.target)}</span>
  </div>
  <h2 class="dhikr-name">{session.dhikrName}</h2>

  <button
    type="button"
    class="tap-zone {flash ? 'flash' : ''} {session.completed ? 'done' : ''}"
    aria-label={t("tasbih.tapToCount")}
    disabled={session.completed || counting}
    onclick={ontap}
  >
    <svg viewBox="0 0 240 240" class="ring" aria-hidden="true">
      <circle cx="120" cy="120" r={R} class="ring-track" />
      <circle
        cx="120"
        cy="120"
        r={R}
        class="ring-bar"
        stroke-dasharray={CIRC}
        stroke-dashoffset={CIRC * (1 - percent / 100)}
        transform="rotate(-90 120 120)"
      />
    </svg>
    <span class="tap-inner">
      {#if session.completed}
        <Check size={34} strokeWidth={2} />
        <span class="tap-label">{t("tasbih.completed")}</span>
      {:else}
        <span class="tap-count tabular">{toBn(session.count)}</span>
        <span class="tap-label">{t("tasbih.tapToCount")}</span>
        <span class="tap-remain">{toBn(remaining)} {t("tasbih.count")}</span>
      {/if}
    </span>
  </button>

  <div class="row-between counter-foot">
    <span class="hint">
      {t("tasbih.cycle")}: {toBn(session.count % session.target || (session.completed ? session.target : 0))}/{toBn(session.target)}
    </span>
    <div class="row" style="gap:8px">
      <Button variant="secondary" size="sm" disabled={busy} onclick={onreset}>
        <RotateCcw size={15} strokeWidth={1.75} />{t("tasbih.reset")}
      </Button>
      <Button variant="ghost" size="sm" disabled={busy} onclick={onend}>
        <Square size={14} strokeWidth={1.75} />{t("tasbih.endSession")}
      </Button>
    </div>
  </div>
</section>

<style>
  .counter-card {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 12px;
  }
  .counter-head {
    width: 100%;
  }
  .dhikr-name {
    margin: 0;
    font-size: var(--type-display);
    font-weight: 700;
    color: var(--text);
    text-align: center;
    font-family: var(--font-arabic);
    line-height: 1.6;
  }
  .tap-zone {
    position: relative;
    width: min(100%, 248px);
    aspect-ratio: 1;
    border: 0;
    border-radius: 50%;
    background: var(--surface-muted);
    padding: 0;
    cursor: pointer;
    -webkit-tap-highlight-color: transparent;
    touch-action: manipulation;
    user-select: none;
    transition: transform 120ms ease-out, background var(--transition-fast);
  }
  .tap-zone:active:not(:disabled) {
    transform: scale(0.98);
  }
  .tap-zone.flash {
    background: var(--primary-soft);
  }
  .tap-zone:disabled {
    cursor: default;
  }
  .ring {
    position: absolute;
    inset: 0;
    width: 100%;
    height: 100%;
  }
  .ring-track {
    fill: none;
    stroke: var(--border);
    stroke-width: 10;
  }
  .ring-bar {
    fill: none;
    stroke: var(--primary);
    stroke-width: 10;
    stroke-linecap: round;
    transition: stroke-dashoffset 180ms ease-out;
  }
  .tap-zone.done .ring-bar {
    stroke: var(--accent);
  }
  .tap-inner {
    position: absolute;
    inset: 26px;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: 4px;
    border-radius: 50%;
    background: var(--surface);
    border: 1px solid var(--border);
  }
  .tap-zone.done .tap-inner {
    color: var(--accent);
  }
  .tap-count {
    font-size: 52px;
    font-weight: 700;
    line-height: 1.1;
    color: var(--text);
  }
  .tap-label {
    font-size: var(--type-caption);
    color: var(--text-muted);
    font-weight: 600;
  }
  .tap-remain {
    font-size: var(--type-caption);
    color: var(--primary);
    font-weight: 600;
  }
  .counter-foot {
    width: 100%;
    flex-wrap: wrap;
    gap: 8px;
  }
</style>
