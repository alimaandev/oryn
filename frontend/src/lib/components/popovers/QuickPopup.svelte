<script lang="ts">
  import { onDestroy } from 'svelte';
  import { focusStore } from '../../stores/focusStore.svelte';
  import PixelIcon from '../icons/PixelIcon.svelte';

  const sys = $derived(focusStore.sysInfo);
  const media = $derived(focusStore.media);
  const hasMedia = $derived(Boolean(media?.supported && media?.available));
  const isPlaying = $derived(Boolean(hasMedia && media?.playing));
  const mediaTitle = $derived(media?.title?.trim() || 'Unknown track');
  const mediaArtist = $derived(media?.artist?.trim() || media?.sourceAppName?.trim() || 'Unknown artist');
  const mediaCanToggle = $derived(Boolean(media?.canToggle || media?.canPlay || media?.canPause));
  const mediaDuration = $derived(hasMedia ? Math.max(0, media?.durationSeconds ?? 0) : 0);

  let clock = $state(Date.now());
  $effect(() => {
    const id = setInterval(() => (clock = Date.now()), 500);
    return () => clearInterval(id);
  });

  const mediaPosition = $derived.by(() => {
    if (!hasMedia || !media) return 0;
    let pos = Math.max(0, media.positionSeconds ?? 0);
    if (media.playing && mediaDuration > 0) {
      pos += Math.max(0, clock - focusStore.mediaAt) / 1000;
      return Math.min(pos, mediaDuration);
    }
    return mediaDuration > 0 ? Math.min(pos, mediaDuration) : pos;
  });
  const progressPct = $derived(
    mediaDuration > 0 ? Math.min(100, Math.max(0, (mediaPosition / mediaDuration) * 100)) : 0
  );

  function fmtTime(seconds: number): string {
    const s = Math.max(0, Math.floor(seconds));
    const m = Math.floor(s / 60);
    return `${m}:${String(s % 60).padStart(2, '0')}`;
  }

  function mediaAction(action: 'toggle' | 'next' | 'prev') {
    void focusStore.mediaAction(action).catch(() => {});
  }

  let volumeDraft = $state<number | null>(null);
  let brightnessDraft = $state<number | null>(null);
  let confirmAction = $state<string | null>(null);
  let confirmTimer: ReturnType<typeof setTimeout> | undefined;

  const volume = $derived(volumeDraft ?? Math.round(sys?.volumePercent ?? 0));
  const brightness = $derived(brightnessDraft ?? Math.round(sys?.brightness ?? 0));
  const confirmPower = $derived(focusStore.config?.general.confirmPower ?? true);

  const quickTiles = [
    { icon: 'wifi', label: 'Wi-Fi', target: 'wifi', tone: 'pastel-sky' },
    { icon: 'bluetooth', label: 'Bluetooth', target: 'bluetooth', tone: 'pastel-lilac' },
    { icon: 'desktop', label: 'Display', target: 'display', tone: 'pastel-butter' },
    { icon: 'volume', label: 'Sound', target: 'sound', tone: 'pastel-mint' }
  ];

  const powerButtons = [
    { action: 'lock', label: 'Lock', icon: 'lock', tone: 'pastel-sky' },
    { action: 'sleep', label: 'Sleep', icon: 'moon', tone: 'pastel-lilac' },
    { action: 'restart', label: 'Restart', icon: 'restart', tone: 'pastel-butter' },
    { action: 'shutdown', label: 'Shut down', icon: 'power', tone: 'pastel-coral' }
  ];

  const armedLabel = $derived(
    confirmAction === 'shutdown' ? 'Shut down' : confirmAction === 'restart' ? 'Restart' : ''
  );

  function armTimer() {
    if (confirmTimer !== undefined) clearTimeout(confirmTimer);
    confirmTimer = setTimeout(() => {
      confirmAction = null;
      confirmTimer = undefined;
    }, 4000);
  }

  function runPower(action: string) {
    if ((action === 'restart' || action === 'shutdown') && confirmPower) {
      if (confirmAction !== action) {
        confirmAction = action;
        armTimer();
        return;
      }
    }
    if (confirmTimer !== undefined) clearTimeout(confirmTimer);
    confirmAction = null;
    focusStore.hidePopup();
    focusStore.powerAction(action);
  }

  function openControlRoom() {
    focusStore.hidePopup();
    focusStore.openSettings();
  }

  function openWindowsSettings() {
    focusStore.hidePopup();
    focusStore.openSystemSettings('home');
  }

  onDestroy(() => {
    if (confirmTimer !== undefined) clearTimeout(confirmTimer);
  });
</script>

<div class="quick">
  <div class="bento-top">
    <section class="stat-card">
      <div class="stat-head">
        <span class="eyebrow">Live system</span>
        <span class="live-dot blink" aria-hidden="true"></span>
      </div>
      <div class="stat-pair">
        <div class="stat">
          <span class="stat-num font-display">{Math.round(sys?.cpuPercent ?? 0)}<i>%</i></span>
          <span class="stat-lbl">CPU</span>
        </div>
        <div class="stat">
          <span class="stat-num font-display ram">{Math.round(sys?.ramPercent ?? 0)}<i>%</i></span>
          <span class="stat-lbl">RAM</span>
        </div>
      </div>
      <div class="net-row">
        <span>↓ {Math.round(sys?.netDownKBps ?? 0)} KB/s</span>
        <span>↑ {Math.round(sys?.netUpKBps ?? 0)} KB/s</span>
      </div>
    </section>

    <div class="tile-grid">
      {#each quickTiles as tile (tile.target)}
        <button
          type="button"
          class="quick-tile {tile.tone}"
          title={`Open Windows ${tile.label} settings`}
          onclick={() => focusStore.openSystemSettings(tile.target)}
        >
          <span class="tile-icon"><PixelIcon name={tile.icon} size={14} /></span>
          <span class="tile-label">{tile.label}</span>
        </button>
      {/each}
    </div>
  </div>

  <section class="np-card" class:playing={isPlaying} aria-label="Now Playing">
    <div class="np-art" class:playing={isPlaying}>
      <PixelIcon name="music" size={20} />
    </div>
    <div class="np-copy">
      <div class="np-kicker eyebrow">
        {#if isPlaying}
          <span class="np-eq" aria-hidden="true"><i></i><i></i><i></i></span>
        {/if}
        <span class="np-kicker-text">
          {#if hasMedia}
            {isPlaying ? 'Now playing' : 'Paused'}{media?.sourceAppName ? ` · ${media.sourceAppName}` : ''}
          {:else}
            Now playing
          {/if}
        </span>
      </div>
      <div class="np-title" title={hasMedia ? `${mediaTitle} — ${mediaArtist}` : undefined}>
        {hasMedia ? mediaTitle : 'Nothing playing'}
      </div>
      <div class="np-sub">
        {hasMedia ? mediaArtist : 'Play music or video in any app to control it here.'}
      </div>
      {#if hasMedia && mediaDuration > 0}
        <div class="np-progress">
          <div class="np-track" aria-hidden="true">
            <span style={`width:${progressPct}%`}></span>
          </div>
          <div class="np-times">
            <span>{fmtTime(mediaPosition)}</span>
            <span>{fmtTime(mediaDuration)}</span>
          </div>
        </div>
      {/if}
    </div>
    <div class="np-controls" role="group" aria-label="Media controls">
      <button
        type="button"
        class="np-ctl"
        title="Previous track"
        aria-label="Previous track"
        disabled={!hasMedia || !media?.canPrev}
        onclick={() => mediaAction('prev')}
      >
        <PixelIcon name="prev" size={11} />
      </button>
      <button
        type="button"
        class="np-ctl play"
        title={isPlaying ? 'Pause' : 'Play'}
        aria-label={isPlaying ? 'Pause' : 'Play'}
        disabled={!hasMedia || !mediaCanToggle}
        onclick={() => mediaAction('toggle')}
      >
        <PixelIcon name={isPlaying ? 'pause' : 'play'} size={15} />
      </button>
      <button
        type="button"
        class="np-ctl"
        title="Next track"
        aria-label="Next track"
        disabled={!hasMedia || !media?.canNext}
        onclick={() => mediaAction('next')}
      >
        <PixelIcon name="next" size={11} />
      </button>
    </div>
  </section>

  <section class="px-card control-card">
    <div class="ctl-head">
      <div class="ctl-id">
        <span class="ctl-badge pastel-coral"><PixelIcon name="volume" size={14} /></span>
        <div>
          <div class="eyebrow ctl-kicker">Output</div>
          <div class="ctl-title">Volume</div>
        </div>
      </div>
      <button
        type="button"
        class="px-btn sm"
        onclick={() => focusStore.toggleMute()}
        aria-pressed={sys?.volumeMuted}
      >
        <PixelIcon name={sys?.volumeMuted ? 'mute' : 'volume'} size={11} />
        {sys?.volumeMuted ? 'Unmute' : 'Mute'}
      </button>
    </div>
    <div class="ctl-slider">
      <span class="big-val font-display">{volume}<i>%</i></span>
      <input
        class="px-range"
        type="range"
        min="0"
        max="100"
        step="1"
        value={volume}
        style={`--pct:${volume}%`}
        aria-label="Master volume"
        oninput={(e) => {
          const v = Number((e.currentTarget as HTMLInputElement).value);
          volumeDraft = v;
          focusStore.setVolume(v / 100);
        }}
        onchange={() => (volumeDraft = null)}
      />
    </div>
  </section>

  {#if sys?.brightnessSupported}
    <section class="px-card control-card">
      <div class="ctl-head">
        <div class="ctl-id">
          <span class="ctl-badge pastel-butter"><PixelIcon name="sun" size={14} /></span>
          <div>
            <div class="eyebrow ctl-kicker">Display</div>
            <div class="ctl-title">Brightness</div>
          </div>
        </div>
        <span class="micro muted-label">Native control</span>
      </div>
      <div class="ctl-slider">
        <span class="big-val font-display">{brightness}<i>%</i></span>
        <input
          class="px-range"
          type="range"
          min="0"
          max="100"
          step="1"
          value={brightness}
          style={`--pct:${brightness}%`}
          aria-label="Display brightness"
          oninput={(e) => {
            const v = Number((e.currentTarget as HTMLInputElement).value);
            brightnessDraft = v;
            focusStore.setBrightness(v);
          }}
          onchange={() => (brightnessDraft = null)}
        />
      </div>
    </section>
  {:else}
    <section class="px-card brightness-note">
      <span class="ctl-badge pastel-butter"><PixelIcon name="sun" size={14} /></span>
      <div class="note-copy">
        <div class="note-top">
          <span class="ctl-title">Brightness</span>
          <span class="note-badge">Unsupported</span>
        </div>
        <p>
          This display doesn't expose brightness to Windows. Use the monitor buttons or the
          Windows Display page instead.
        </p>
      </div>
      <button
        type="button"
        class="px-btn sm"
        onclick={() => focusStore.openSystemSettings('display')}
      >
        Display
      </button>
    </section>
  {/if}

  <div class="links-row">
    <button type="button" class="px-btn sm accent link-btn" onclick={openControlRoom}>
      <PixelIcon name="sliders" size={11} />
      Control Room
    </button>
    <button type="button" class="px-btn sm link-btn" onclick={openWindowsSettings}>
      <PixelIcon name="settings" size={11} />
      Windows Settings
    </button>
  </div>

  <section class="px-card power-card">
    <div class="power-head">
      <span class="eyebrow">Power</span>
      <span class="power-hint micro" class:armed={Boolean(confirmAction)} aria-live="polite">
        {#if confirmAction}
          Click {armedLabel} again to confirm
        {:else if confirmPower}
          Restart &amp; shutdown ask twice
        {:else}
          Actions run immediately
        {/if}
      </span>
    </div>
    <div class="power-grid">
      {#each powerButtons as btn (btn.action)}
        <button
          type="button"
          class="power-btn {btn.tone}"
          class:armed={confirmAction === btn.action}
          onclick={() => runPower(btn.action)}
          title={btn.label}
        >
          <PixelIcon name={btn.icon} size={15} />
          <span>{confirmAction === btn.action ? 'Again?' : btn.label}</span>
        </button>
      {/each}
    </div>
  </section>

  <footer class="quick-foot">
    <span class="micro">Oryn {focusStore.version}</span>
    <span class="micro ready"><i class="ready-dot"></i>System ready</span>
  </footer>
</div>

<style>
  .quick {
    flex: 1;
    min-height: 0;
    display: flex;
    flex-direction: column;
    gap: 11px;
    padding: 0 18px 12px;
    overflow-y: auto;
  }
  .np-card {
    position: relative;
    display: flex;
    align-items: center;
    gap: 12px;
    flex-shrink: 0;
    padding: 10px 12px;
    background-color: var(--ink);
    background-image: radial-gradient(rgba(251, 243, 230, 0.08) 1px, transparent 1.3px);
    background-size: 10px 10px;
    color: var(--paper);
    border: 2px solid var(--ink);
    border-radius: 14px;
    box-shadow: var(--hard-sm);
    overflow: hidden;
  }
  .np-art {
    width: 46px;
    height: 46px;
    flex-shrink: 0;
    display: grid;
    place-items: center;
    border-radius: 11px;
    border: 2px solid rgba(251, 243, 230, 0.55);
    background: rgba(251, 243, 230, 0.1);
    color: rgba(251, 243, 230, 0.82);
    transition: background 0.18s ease, color 0.18s ease, border-color 0.18s ease, box-shadow 0.18s ease;
  }
  .np-art.playing {
    background: var(--coral);
    border-color: var(--paper);
    color: var(--ink);
    box-shadow: 0 0 0 3px rgba(255, 107, 87, 0.28);
  }
  .np-copy {
    flex: 1;
    min-width: 0;
    display: flex;
    flex-direction: column;
    gap: 2px;
  }
  .np-kicker {
    display: flex;
    align-items: center;
    gap: 5px;
    color: rgba(251, 243, 230, 0.62);
    margin-bottom: 1px;
  }
  .np-kicker-text {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .np-eq {
    display: inline-flex;
    align-items: flex-end;
    gap: 2px;
    height: 9px;
    flex-shrink: 0;
  }
  .np-eq i {
    width: 2px;
    background: var(--coral);
    border-radius: 1px;
    animation: np-bounce 0.9s steps(3, end) infinite;
  }
  .np-eq i:nth-child(1) {
    height: 5px;
    animation-delay: -0.2s;
  }
  .np-eq i:nth-child(2) {
    height: 9px;
    animation-delay: -0.55s;
  }
  .np-eq i:nth-child(3) {
    height: 7px;
    animation-delay: -0.35s;
  }
  @keyframes np-bounce {
    0%,
    100% {
      transform: scaleY(0.4);
      transform-origin: bottom;
    }
    50% {
      transform: scaleY(1);
      transform-origin: bottom;
    }
  }
  @media (prefers-reduced-motion: reduce) {
    .np-eq i {
      animation: none;
    }
  }
  .np-title {
    font-family: var(--font-body);
    font-weight: 700;
    font-size: 16px;
    line-height: 1.15;
    color: var(--paper);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .np-sub {
    font-family: var(--font-body);
    font-weight: 500;
    font-size: 11.5px;
    line-height: 1.25;
    color: rgba(251, 243, 230, 0.62);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .np-progress {
    margin-top: 5px;
  }
  .np-track {
    height: 6px;
    border-radius: 3px;
    border: 1.5px solid rgba(251, 243, 230, 0.28);
    background: rgba(251, 243, 230, 0.1);
    overflow: hidden;
  }
  .np-track span {
    display: block;
    height: 100%;
    background: var(--coral);
    border-radius: 2px;
    transition: width 0.35s linear;
  }
  .np-times {
    display: flex;
    justify-content: space-between;
    margin-top: 3px;
    font-family: var(--font-micro);
    font-size: 7.5px;
    letter-spacing: 0.06em;
    color: rgba(251, 243, 230, 0.58);
    line-height: 1;
  }
  .np-controls {
    display: flex;
    align-items: center;
    gap: 6px;
    flex-shrink: 0;
  }
  .np-ctl {
    width: 30px;
    height: 30px;
    display: grid;
    place-items: center;
    padding: 0;
    border: 2px solid rgba(251, 243, 230, 0.3);
    border-radius: 9px;
    background: rgba(251, 243, 230, 0.08);
    color: var(--paper);
    box-shadow: 2px 2px 0 rgba(0, 0, 0, 0.35);
    cursor: pointer;
    transition: transform 0.1s ease, box-shadow 0.1s ease, background 0.12s ease, filter 0.12s ease;
  }
  .np-ctl:hover:not(:disabled) {
    transform: translate(-1px, -1px);
    box-shadow: 3px 3px 0 rgba(0, 0, 0, 0.35);
    background: rgba(251, 243, 230, 0.18);
  }
  .np-ctl:active:not(:disabled) {
    transform: translate(1px, 1px);
    box-shadow: none;
  }
  .np-ctl:disabled {
    opacity: 0.35;
    cursor: not-allowed;
    box-shadow: none;
  }
  .np-ctl.play {
    width: 36px;
    height: 36px;
    border-radius: 10px;
    border-color: var(--paper);
    background: var(--coral);
    color: var(--ink);
  }
  .np-ctl.play:hover:not(:disabled) {
    background: var(--coral);
    filter: brightness(1.06);
  }
  .bento-top {
    display: grid;
    grid-template-columns: minmax(0, 1.06fr) minmax(0, 1fr);
    gap: 10px;
    flex-shrink: 0;
  }
  .stat-card {
    background: var(--ink);
    color: var(--paper);
    border: 2px solid var(--ink);
    border-radius: 14px;
    box-shadow: var(--hard-sm);
    padding: 11px 12px 9px;
    display: flex;
    flex-direction: column;
    justify-content: space-between;
    min-height: 126px;
  }
  .stat-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
  }
  .stat-head .eyebrow {
    color: rgba(251, 243, 230, 0.62);
  }
  .live-dot {
    width: 7px;
    height: 7px;
    background: var(--mint);
    box-shadow: 0 0 0 2px rgba(123, 216, 168, 0.25);
  }
  .stat-pair {
    display: flex;
    align-items: flex-end;
    gap: 14px;
    margin: 3px 0 2px;
  }
  .stat {
    display: flex;
    flex-direction: column;
    line-height: 1;
  }
  .stat-num {
    font-size: 39px;
    line-height: 0.8;
    color: var(--coral);
    letter-spacing: 0.02em;
  }
  .stat-num.ram {
    color: var(--butter);
  }
  .stat-num i {
    font-style: normal;
    font-size: 20px;
    margin-left: 1px;
    opacity: 0.7;
  }
  .stat-lbl {
    font-family: var(--font-micro);
    font-size: 8px;
    letter-spacing: 0.16em;
    margin-top: 5px;
    color: rgba(251, 243, 230, 0.6);
  }
  .net-row {
    display: flex;
    justify-content: space-between;
    border-top: 1px dashed rgba(251, 243, 230, 0.22);
    padding-top: 6px;
    font-family: var(--font-micro);
    font-size: 7.5px;
    letter-spacing: 0.03em;
    color: rgba(251, 243, 230, 0.68);
  }
  .tile-grid {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    grid-auto-rows: minmax(0, 1fr);
    gap: 8px;
    min-height: 126px;
  }
  .quick-tile {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: 6px;
    min-width: 0;
    padding: 8px 5px;
    border: 2px solid var(--ink);
    border-radius: 11px;
    box-shadow: 2px 2px 0 var(--ink);
    color: var(--ink);
    text-align: center;
    cursor: pointer;
    transition: transform 0.1s ease, box-shadow 0.1s ease, filter 0.12s ease;
  }
  .quick-tile:hover {
    transform: translate(-1px, -1px);
    box-shadow: 3px 3px 0 var(--ink);
    filter: brightness(1.03);
  }
  .quick-tile:active {
    transform: translate(1px, 1px);
    box-shadow: 1px 1px 0 var(--ink);
  }
  .tile-icon {
    width: 26px;
    height: 26px;
    flex-shrink: 0;
    display: grid;
    place-items: center;
    background: rgba(255, 255, 255, 0.45);
    border: 1.5px solid var(--ink);
    border-radius: 7px;
  }
  .tile-label {
    font-family: var(--font-body);
    font-weight: 700;
    font-size: 11.5px;
    line-height: 1;
    max-width: 100%;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .control-card {
    padding: 11px 13px 10px;
    flex-shrink: 0;
    border-radius: 14px;
    box-shadow: var(--hard-sm);
  }
  .ctl-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 10px;
  }
  .ctl-id {
    display: flex;
    align-items: center;
    gap: 9px;
    min-width: 0;
  }
  .ctl-badge {
    width: 32px;
    height: 32px;
    flex-shrink: 0;
    display: grid;
    place-items: center;
    border: 2px solid var(--ink);
    border-radius: 9px;
  }
  .ctl-kicker {
    color: var(--ink-soft);
  }
  .ctl-title {
    font-weight: 700;
    font-size: 16px;
    line-height: 1.1;
    color: var(--ink);
  }
  .ctl-slider {
    display: flex;
    align-items: center;
    gap: 12px;
    margin-top: 7px;
  }
  .big-val {
    font-size: 32px;
    line-height: 0.8;
    min-width: 68px;
    color: var(--ink);
    padding-top: 4px;
  }
  .big-val i {
    font-style: normal;
    font-size: 17px;
    opacity: 0.55;
    margin-left: 1px;
  }
  .muted-label {
    color: var(--ink-soft);
  }
  .brightness-note {
    display: flex;
    align-items: center;
    gap: 10px;
    padding: 11px 13px;
    border-radius: 14px;
    box-shadow: var(--hard-sm);
    flex-shrink: 0;
    background: #fff7e3;
  }
  .note-copy {
    flex: 1;
    min-width: 0;
  }
  .note-top {
    display: flex;
    align-items: center;
    gap: 7px;
  }
  .note-badge {
    font-family: var(--font-micro);
    font-size: 6.5px;
    letter-spacing: 0.08em;
    text-transform: uppercase;
    background: var(--ink);
    color: var(--paper);
    padding: 3px 5px;
    border-radius: 4px;
    line-height: 1;
  }
  .brightness-note p {
    font-size: 12.5px;
    line-height: 1.28;
    color: var(--ink-soft);
    margin-top: 3px;
    max-width: 225px;
  }
  .links-row {
    display: flex;
    gap: 8px;
    flex-shrink: 0;
  }
  .link-btn {
    flex: 1;
    justify-content: center;
  }
  .power-card {
    padding: 11px 13px 12px;
    border-radius: 14px;
    box-shadow: var(--hard-sm);
    flex-shrink: 0;
  }
  .power-head {
    display: flex;
    align-items: baseline;
    justify-content: space-between;
    gap: 8px;
    margin-bottom: 8px;
  }
  .power-hint {
    font-size: 7px;
    letter-spacing: 0.03em;
    text-transform: uppercase;
    color: var(--ink-soft);
    text-align: right;
  }
  .power-hint.armed {
    color: var(--danger);
  }
  .power-grid {
    display: grid;
    grid-template-columns: repeat(4, 1fr);
    gap: 7px;
  }
  .power-btn {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: 5px;
    height: 56px;
    padding: 4px;
    border: 2px solid var(--ink);
    border-radius: 10px;
    box-shadow: 2px 2px 0 var(--ink);
    color: var(--ink);
    font-family: var(--font-body);
    font-weight: 700;
    font-size: 12.5px;
    line-height: 1;
    cursor: pointer;
    transition: transform 0.1s ease, box-shadow 0.1s ease;
  }
  .power-btn:hover {
    transform: translate(-1px, -1px);
    box-shadow: 3px 3px 0 var(--ink);
  }
  .power-btn:active {
    transform: translate(1px, 1px);
    box-shadow: 1px 1px 0 var(--ink);
  }
  .power-btn.armed {
    background: var(--ink);
    color: var(--paper);
    box-shadow: 0 0 0 3px var(--rose), 3px 3px 0 var(--ink);
  }
  .quick-foot {
    display: flex;
    align-items: center;
    justify-content: space-between;
    color: var(--ink-soft);
    padding: 1px 2px 0;
    flex-shrink: 0;
  }
  .quick-foot .micro {
    font-size: 7.5px;
    text-transform: uppercase;
    letter-spacing: 0.08em;
  }
  .ready {
    display: inline-flex;
    align-items: center;
    gap: 5px;
  }
  .ready-dot {
    width: 6px;
    height: 6px;
    background: var(--mint);
    border: 1.5px solid var(--ink);
  }
</style>
