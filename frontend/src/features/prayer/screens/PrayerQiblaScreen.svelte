<script lang="ts">
  import { onMount } from "svelte";
  import { Compass, MapPin, TriangleAlert } from "lucide-svelte";
  import { getQibla } from "../../../lib/api/prayer";
  import { onEvent } from "../../../lib/api/events";
  import { errorText } from "../../../lib/api/errors";
  import { t } from "../../../lib/i18n";
  import { bnFloat, toBn } from "../../../lib/i18n/format";
  import { app } from "../../../lib/stores/app.svelte";
  import Button from "../../../lib/ui/forms/Button.svelte";
  import PageHeader from "../../../lib/ui/layout/PageHeader.svelte";
  import Skeleton from "../../../lib/ui/layout/Skeleton.svelte";
  import type { Qibla } from "../types";

  let qibla = $state<Qibla | null>(null);
  let loading = $state(true);
  let error = $state("");
  let heading = $state<number | null>(null);
  let compassAvailable = $state(false);
  let compassError = $state("");

  const rotation = $derived(qibla ? qibla.bearing - (heading ?? 0) : 0);

  async function load(): Promise<void> {
    loading = true;
    error = "";
    try {
      qibla = (await getQibla()) as Qibla;
    } catch (e) {
      error = errorText(e);
    } finally {
      loading = false;
    }
  }

  function onOrientation(e: DeviceOrientationEvent): void {
    const anyE = e as DeviceOrientationEvent & { webkitCompassHeading?: number };
    if (typeof anyE.webkitCompassHeading === "number") {
      heading = anyE.webkitCompassHeading;
      compassAvailable = true;
    } else if (typeof e.alpha === "number") {
      heading = 360 - e.alpha;
      compassAvailable = true;
    }
  }

  async function enableCompass(): Promise<void> {
    try {
      const ctor = (window as unknown as { DeviceOrientationEvent?: { requestPermission?: () => Promise<string> } }).DeviceOrientationEvent;
      if (ctor && typeof ctor.requestPermission === "function") {
        const res = await ctor.requestPermission();
        if (res !== "granted") {
          compassError = t("prayer.compassHint");
          return;
        }
      }
      window.addEventListener("deviceorientationabsolute", onOrientation as EventListener);
      window.addEventListener("deviceorientation", onOrientation as EventListener);
      compassError = "";
    } catch {
      compassError = t("prayer.compassHint");
    }
  }

  interface CompassEvent {
    heading?: number;
    accuracy?: number;
  }

  onMount(() => {
    void load();
    // Native Android host streams the compass as "islamic-guide:compass";
    // browsers and desktop fall back to DeviceOrientation / manual bearing.
    const offCompass = onEvent<CompassEvent>("islamic-guide:compass", (p) => {
      if (!p || typeof p.heading !== "number" || !Number.isFinite(p.heading)) return;
      heading = ((p.heading % 360) + 360) % 360;
      compassAvailable = true;
      compassError = "";
    });
    return () => {
      offCompass();
      window.removeEventListener("deviceorientationabsolute", onOrientation as EventListener);
      window.removeEventListener("deviceorientation", onOrientation as EventListener);
    };
  });
</script>

<div class="page narrow">
  <PageHeader title={t("prayer.qibla")} subtitle={t("prayer.qiblaDirection")} back={true} onback={() => app.goBack()} />

  {#if loading && !qibla}
    <div class="card"><Skeleton lines={6} height={18} /></div>
  {:else if error && !qibla}
    <div class="card empty">
      <TriangleAlert size={26} strokeWidth={1.75} />
      <p class="empty-title">{error}</p>
      <Button variant="secondary" onclick={() => void load()}>{t("common.retry")}</Button>
    </div>
  {:else if qibla}
    <div class="stack-lg">
      <section class="card compass-card">
        <div class="compass-wrap" role="img" aria-label={t("prayer.compass")}>
          <svg viewBox="0 0 240 240" class="compass-svg" aria-hidden="true">
            <circle cx="120" cy="120" r="112" class="dial-outer" />
            <circle cx="120" cy="120" r="96" class="dial-inner" />
            {#each Array(72) as _, i (i)}
              <line
                x1="120"
                y1="14"
                x2="120"
                y2={i % 18 === 0 ? 26 : i % 9 === 0 ? 22 : 18}
                class={i % 18 === 0 ? "tick major" : i % 9 === 0 ? "tick mid" : "tick"}
                transform="rotate({i * 5} 120 120)"
              />
            {/each}
            <text x="120" y="46" text-anchor="middle" class="cardinal">N</text>
            <text x="198" y="125" text-anchor="middle" class="cardinal">E</text>
            <text x="120" y="204" text-anchor="middle" class="cardinal">S</text>
            <text x="42" y="125" text-anchor="middle" class="cardinal">W</text>
            <g transform="rotate({rotation} 120 120)">
              <path d="M120 34 L133 120 L120 108 L107 120 Z" class="needle-front" />
              <path d="M120 206 L131 120 L120 132 L109 120 Z" class="needle-back" />
              <circle cx="120" cy="120" r="14" class="hub" />
              <path d="M120 102 l5 9 h-10 z" class="hub-mark" />
            </g>
          </svg>
          <div class="bearing-badge tabular">{bnFloat(qibla.bearing, 1)}°</div>
        </div>

        <div class="qibla-stats">
          <div class="stat">
            <span class="hint">{t("prayer.bearing")}</span>
            <strong>{bnFloat(qibla.bearing, 1)}°</strong>
          </div>
          <div class="stat">
            <span class="hint">{t("prayer.distance")}</span>
            <strong>{toBn(qibla.distanceKm)} {t("prayer.km")}</strong>
          </div>
          <div class="stat">
            <span class="hint">{t("prayer.location")}</span>
            <strong class="row" style="gap:4px"><MapPin size={14} strokeWidth={1.75} />{qibla.locationName}</strong>
          </div>
        </div>
      </section>

      <section class="card hint-card">
        <span class="icon-box"><Compass size={19} strokeWidth={1.75} /></span>
        <p class="hint" style="margin:0">{t("prayer.compassHint")}</p>
      </section>

      {#if !compassAvailable}
        <Button variant="secondary" onclick={() => void enableCompass()}>
          <Compass size={17} strokeWidth={1.75} />{t("prayer.compass")}
        </Button>
      {:else}
        <p class="chip" style="align-self:center">{t("prayer.compass")} · {toBn(Math.round(heading ?? 0))}°</p>
      {/if}
      {#if compassError}<p class="hint" style="text-align:center">{compassError}</p>{/if}
    </div>
  {/if}
</div>

<style>
  .narrow {
    max-width: 620px;
  }
  .compass-card {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 16px;
  }
  .compass-wrap {
    position: relative;
    width: min(100%, 280px);
    aspect-ratio: 1;
    margin-top: 4px;
  }
  .compass-svg {
    width: 100%;
    height: 100%;
    display: block;
  }
  .dial-outer {
    fill: var(--surface-muted);
    stroke: var(--border);
    stroke-width: 2;
  }
  .dial-inner {
    fill: var(--surface);
    stroke: var(--border);
    stroke-width: 1;
  }
  .tick {
    stroke: var(--border);
    stroke-width: 1.5;
  }
  .tick.mid {
    stroke: var(--text-muted);
    stroke-width: 1.5;
  }
  .tick.major {
    stroke: var(--text);
    stroke-width: 2.5;
  }
  .cardinal {
    font-family: var(--font-ui);
    font-size: 13px;
    font-weight: 700;
    fill: var(--text-muted);
  }
  .needle-front {
    fill: var(--primary);
  }
  .needle-back {
    fill: var(--border);
  }
  .hub {
    fill: var(--surface);
    stroke: var(--primary);
    stroke-width: 2;
  }
  .hub-mark {
    fill: var(--accent);
  }
  .bearing-badge {
    position: absolute;
    inset-inline-start: 50%;
    bottom: 14%;
    transform: translateX(-50%);
    padding: 4px 12px;
    border-radius: var(--radius-pill);
    background: var(--surface);
    border: 1px solid var(--border);
    font-size: var(--type-sm);
    font-weight: 700;
    color: var(--primary);
  }
  .qibla-stats {
    display: grid;
    grid-template-columns: repeat(3, minmax(0, 1fr));
    gap: 8px;
    width: 100%;
  }
  .stat {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 2px;
    padding: 9px 6px;
    border-radius: var(--radius-md);
    background: var(--surface-muted);
    text-align: center;
    min-width: 0;
  }
  .stat strong {
    font-size: var(--type-sm);
    color: var(--text);
    display: inline-flex;
    align-items: center;
  }
  .hint-card {
    display: flex;
    align-items: flex-start;
    gap: 10px;
  }
  .hint-card .icon-box {
    flex-shrink: 0;
  }
</style>
