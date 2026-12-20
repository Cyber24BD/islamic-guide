<script lang="ts">
  import { onMount } from "svelte";
  import { Check, Download, LoaderCircle, Pause, Play, Repeat, Repeat1, SkipBack, SkipForward, Volume1, Volume2, VolumeX, X } from "lucide-svelte";
  import { errorText } from "../../../lib/api/errors";
  import { t } from "../../../lib/i18n";
  import { formatPlaybackTime, toBn } from "../../../lib/i18n/format";
  import { notify } from "../../../lib/stores/notifications.svelte";
  import { downloadKey, player } from "../state/player.svelte";
  import { tracker } from "../state/tracker.svelte";

  onMount(() => {
    player.init();
    tracker.init();
  });

  const key = $derived(player.track ? downloadKey(player.track.reciterId, player.track.surahId) : "");
  const downloaded = $derived(Boolean(key && player.downloads[key]));
  const percent = $derived(key && player.downloading[key] !== undefined ? player.downloading[key] : -1);
  const title = $derived(
    player.track ? player.track.surahNameBn || `${t("quran.surah")} ${toBn(player.track.surahId)}` : "",
  );
  const rangeMax = $derived(player.duration > 0 ? player.duration : 1);

  function onSeek(e: Event): void {
    player.seek(Number((e.currentTarget as HTMLInputElement).value));
  }

  function onVolume(e: Event): void {
    player.setVolume(Number((e.currentTarget as HTMLInputElement).value));
  }

  async function downloadCurrent(): Promise<void> {
    if (!player.track) return;
    try {
      await player.downloadSurah(player.track.surahId);
    } catch (e) {
      notify.toast(errorText(e), "danger");
    }
  }
</script>

{#if player.track}
  <section class="mini-player" aria-label={t("quran.nowPlaying")}>
    <div class="mp-inner">
      <div class="mp-progress">
        <input
          class="mp-range"
          type="range"
          dir="ltr"
          min="0"
          max={rangeMax}
          step="0.5"
          value={player.currentTime}
          disabled={player.duration <= 0}
          aria-label={t("quran.seek")}
          oninput={onSeek}
        />
      </div>

      <div class="mp-body">
        <button
          type="button"
          class="mp-main"
          aria-label={player.playing ? t("quran.pause") : t("quran.play")}
          title={player.playing ? t("quran.pause") : t("quran.play")}
          onclick={() => void player.toggle()}
        >
          {#if player.loading}
            <LoaderCircle size={19} strokeWidth={2} class="spin" />
          {:else if player.playing}
            <Pause size={18} strokeWidth={2} fill="currentColor" />
          {:else}
            <Play size={18} strokeWidth={2} fill="currentColor" />
          {/if}
        </button>

        <div class="mp-meta">
          <div class="mp-title truncate">{title}</div>
          <div class="mp-sub truncate">
            {player.reciter?.nameBn ?? t("quran.reciter")} · {formatPlaybackTime(player.currentTime)} / {formatPlaybackTime(player.duration)}
          </div>
        </div>

        <div class="mp-controls">
          <button type="button" class="mp-btn" aria-label={t("quran.prevSurah")} title={t("quran.prevSurah")} onclick={() => void player.prev()}>
            <SkipBack size={17} strokeWidth={1.75} />
          </button>
          <button type="button" class="mp-btn" aria-label={t("quran.nextSurah")} title={t("quran.nextSurah")} onclick={() => void player.next()}>
            <SkipForward size={17} strokeWidth={1.75} />
          </button>
          <button
            type="button"
            class="mp-btn {player.repeatMode !== 'off' ? 'on' : ''}"
            aria-label="{t('quran.repeatOff')}: {player.repeatLabel}"
            title={player.repeatLabel}
            onclick={() => player.cycleRepeat()}
          >
            {#if player.repeatMode === "one"}
              <Repeat1 size={17} strokeWidth={1.75} />
            {:else}
              <Repeat size={17} strokeWidth={1.75} />
            {/if}
          </button>
          <button
            type="button"
            class="mp-btn mp-rate mp-optional"
            aria-label="{t('quran.cycleSpeed')} ({toBn(player.rate)}×)"
            title="{t('quran.playbackSpeed')}: {toBn(player.rate)}×"
            onclick={() => player.cycleRate()}
          >
            {toBn(player.rate)}×
          </button>
          {#if downloaded}
            <span class="mp-status mp-optional" title={t("quran.offlineReady")} aria-label={t("quran.offlineReady")}>
              <Check size={17} strokeWidth={2.25} />
            </span>
          {:else if percent >= 0}
            <span class="mp-status mp-optional" aria-label={t("quran.downloading", { percent: toBn(Math.round(percent)) })}>
              <LoaderCircle size={15} strokeWidth={2} class="spin" />
              <span class="mp-pct">{toBn(Math.round(percent))}%</span>
            </span>
          {:else}
            <button
              type="button"
              class="mp-btn mp-optional"
              aria-label={t("quran.downloadForOffline")}
              title={t("quran.downloadForOffline")}
              onclick={() => void downloadCurrent()}
            >
              <Download size={17} strokeWidth={1.75} />
            </button>
          {/if}
          <div class="mp-volume-group">
            <button
              type="button"
              class="mp-btn"
              aria-label={player.muted ? t("quran.unmute") : t("quran.mute")}
              title={player.muted ? t("quran.unmute") : t("quran.mute")}
              onclick={() => player.toggleMute()}
            >
              {#if player.muted || player.volume === 0}
                <VolumeX size={17} strokeWidth={1.75} />
              {:else if player.volume < 0.5}
                <Volume1 size={17} strokeWidth={1.75} />
              {:else}
                <Volume2 size={17} strokeWidth={1.75} />
              {/if}
            </button>
            <input
              class="mp-volume"
              type="range"
              dir="ltr"
              min="0"
              max="1"
              step="0.05"
              value={player.muted ? 0 : player.volume}
              aria-label={t("quran.volume")}
              title="{t('quran.volume')}: {toBn(Math.round((player.muted ? 0 : player.volume) * 100))}%"
              oninput={onVolume}
            />
          </div>
          <button type="button" class="mp-btn mp-close" aria-label={t("quran.closePlayer")} title={t("quran.closePlayer")} onclick={() => player.close()}>
            <X size={18} strokeWidth={1.75} />
          </button>
        </div>
      </div>

      {#if player.error}
        <div class="mp-error" role="alert">{player.error}</div>
      {/if}
    </div>
  </section>
{/if}

<style>
  .mini-player {
    position: fixed;
    left: var(--sidebar-w);
    right: 0;
    bottom: 0;
    z-index: 25;
    background: var(--surface);
    border-top: 1px solid var(--border);
    box-shadow: var(--shadow-floating);
  }
  .mp-inner {
    max-width: 920px;
    margin: 0 auto;
    padding: 7px 24px 9px;
  }
  .mp-progress {
    display: flex;
    align-items: center;
    height: 16px;
  }
  .mp-range {
    width: 100%;
    height: 16px;
    margin: 0;
    accent-color: var(--primary);
    cursor: pointer;
  }
  .mp-range:disabled {
    cursor: default;
    opacity: 0.5;
  }
  .mp-body {
    display: flex;
    align-items: center;
    gap: 10px;
  }
  .mp-main {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 42px;
    height: 42px;
    flex-shrink: 0;
    border: 0;
    border-radius: 50%;
    background: var(--primary);
    color: var(--primary-foreground);
    transition: background var(--transition-fast);
  }
  .mp-main:hover {
    background: var(--primary-hover);
  }
  .mp-meta {
    flex: 1;
    min-width: 0;
    display: flex;
    flex-direction: column;
    gap: 1px;
  }
  .mp-title {
    font-weight: 600;
    font-size: var(--type-sm);
    line-height: 1.4;
  }
  .mp-sub {
    font-size: var(--type-caption);
    color: var(--text-muted);
    font-variant-numeric: tabular-nums;
  }
  .mp-controls {
    display: flex;
    align-items: center;
    gap: 2px;
    flex-shrink: 0;
  }
  .mp-btn {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 36px;
    height: 36px;
    border: 0;
    border-radius: var(--radius-sm);
    background: transparent;
    color: var(--text-muted);
    transition: background var(--transition-fast), color var(--transition-fast);
  }
  .mp-btn:hover {
    background: var(--surface-muted);
    color: var(--text);
  }
  .mp-btn.on {
    color: var(--primary);
    background: var(--primary-soft);
  }
  .mp-rate {
    width: auto;
    min-width: 40px;
    padding: 0 6px;
    font-size: var(--type-caption);
    font-weight: 700;
    font-variant-numeric: tabular-nums;
  }
  .mp-status {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    gap: 3px;
    min-width: 36px;
    height: 36px;
    color: var(--primary);
    font-size: 11px;
    font-weight: 700;
    font-variant-numeric: tabular-nums;
  }
  .mp-close:hover {
    color: var(--danger);
  }
  .mp-volume-group {
    display: flex;
    align-items: center;
    gap: 1px;
  }
  .mp-volume {
    width: 64px;
    height: 16px;
    margin: 0;
    accent-color: var(--primary);
    cursor: pointer;
  }
  .mp-error {
    margin-top: 4px;
    font-size: var(--type-caption);
    color: var(--danger);
  }
  :global(.spin) {
    animation: spin 0.9s linear infinite;
  }
  @keyframes spin {
    to {
      transform: rotate(360deg);
    }
  }
  @media (max-width: 899px) {
    .mini-player {
      left: 0;
      bottom: calc(var(--bottomnav-h) + env(safe-area-inset-bottom, 0px));
    }
    .mp-inner {
      padding: 5px 12px 7px;
    }
    .mp-volume {
      width: 52px;
    }
  }
  @media (max-width: 599px) {
    .mp-body {
      gap: 6px;
    }
    .mp-main {
      width: 38px;
      height: 38px;
    }
    .mp-btn {
      width: 32px;
      height: 32px;
    }
    .mp-optional,
    .mp-volume {
      display: none;
    }
  }
</style>
