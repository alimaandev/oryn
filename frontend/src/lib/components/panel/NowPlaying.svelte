<script lang="ts">
  import { focusStore } from '../../stores/focusStore.svelte';
  import PixelIcon from '../icons/PixelIcon.svelte';

  const media = $derived(focusStore.media);
  const supported = $derived(media?.supported ?? false);
  const available = $derived(Boolean(supported && media?.available));
  const playing = $derived(Boolean(available && media?.playing));
  const title = $derived(media?.title?.trim() || 'Unknown track');
  const artist = $derived(media?.artist?.trim() || media?.sourceAppName?.trim() || 'Now playing');
  const canToggle = $derived(Boolean(media?.canToggle || media?.canPlay || media?.canPause));

  function openControl() {
    focusStore.togglePopup('quick');
  }

  function act(action: 'toggle' | 'next' | 'prev') {
    void focusStore.mediaAction(action).catch(() => {});
  }
</script>

{#if supported}
  {#if available}
    <div class="np" class:playing role="group" aria-label="Now Playing: {title} by {artist}">
      <button
        type="button"
        class="np-info"
        title={`${title} — ${artist} · Open Control Center`}
        onclick={openControl}
      >
        <span class="np-art"><PixelIcon name="music" size={12} /></span>
        <span class="np-text">
          <span class="np-title">{title}</span>
          <span class="np-artist">{artist}</span>
        </span>
      </button>
      <span class="np-div" aria-hidden="true"></span>
      <button
        type="button"
        class="np-ctl"
        title="Previous track"
        aria-label="Previous track"
        disabled={!media?.canPrev}
        onclick={() => act('prev')}
      >
        <PixelIcon name="prev" size={10} />
      </button>
      <button
        type="button"
        class="np-ctl play"
        title={playing ? 'Pause' : 'Play'}
        aria-label={playing ? 'Pause' : 'Play'}
        disabled={!canToggle}
        onclick={() => act('toggle')}
      >
        <PixelIcon name={playing ? 'pause' : 'play'} size={11} />
      </button>
      <button
        type="button"
        class="np-ctl"
        title="Next track"
        aria-label="Next track"
        disabled={!media?.canNext}
        onclick={() => act('next')}
      >
        <PixelIcon name="next" size={10} />
      </button>
    </div>
  {:else}
    <button
      type="button"
      class="np np-idle"
      title="Nothing playing — open Control Center"
      onclick={openControl}
    >
      <PixelIcon name="music" size={11} />
      <span>No media</span>
    </button>
  {/if}
{/if}

<style>
  .np {
    display: inline-flex;
    align-items: center;
    height: clamp(24px, calc(var(--panel-height, 38px) - 12px), 34px);
    border-radius: 10px;
    border: 2px solid rgba(var(--panel-fg-rgb), 0.1);
    background: rgba(var(--panel-fg-rgb), 0.06);
    color: var(--panel-fg);
    overflow: hidden;
    flex-shrink: 0;
    padding: 0;
    transition: border-color 0.16s ease, background 0.16s ease;
  }
  .np:not(.np-idle).playing {
    border-color: rgba(var(--panel-accent-rgb), 0.45);
    background: rgba(var(--panel-accent-rgb), 0.1);
  }
  .np-info {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    height: 100%;
    min-width: 0;
    padding: 0 7px 0 4px;
    border: none;
    background: transparent;
    color: inherit;
    cursor: pointer;
    transition: background 0.14s ease;
  }
  .np-info:hover {
    background: rgba(var(--panel-fg-rgb), 0.1);
  }
  .np-art {
    width: 19px;
    height: 19px;
    flex-shrink: 0;
    display: grid;
    place-items: center;
    border-radius: 6px;
    background: rgba(var(--panel-fg-rgb), 0.1);
    color: var(--panel-accent);
    transition: background 0.16s ease, color 0.16s ease;
  }
  .np.playing .np-art {
    background: var(--panel-accent);
    color: #16101b;
  }
  .np-text {
    display: flex;
    flex-direction: column;
    justify-content: center;
    gap: 2px;
    min-width: 0;
    max-width: 150px;
    line-height: 1;
    text-align: left;
  }
  .np-title {
    font-family: var(--font-body);
    font-weight: 700;
    font-size: clamp(10px, calc(var(--panel-font-size) - 1px), 12px);
    letter-spacing: 0.01em;
    max-width: 150px;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .np-artist {
    font-family: var(--font-body);
    font-weight: 600;
    font-size: clamp(8px, calc(var(--panel-font-size) - 3.5px), 10px);
    color: var(--panel-fg-soft);
    max-width: 150px;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .np-div {
    width: 1px;
    height: 55%;
    background: rgba(var(--panel-fg-rgb), 0.12);
    flex-shrink: 0;
  }
  .np-ctl {
    width: 22px;
    height: 100%;
    display: grid;
    place-items: center;
    padding: 0;
    border: none;
    background: transparent;
    color: var(--panel-fg-soft);
    cursor: pointer;
    flex-shrink: 0;
    transition: background 0.14s ease, color 0.14s ease, opacity 0.14s ease;
  }
  .np-ctl:hover:not(:disabled) {
    background: rgba(var(--panel-fg-rgb), 0.14);
    color: var(--panel-fg);
  }
  .np-ctl.play {
    color: var(--panel-accent);
  }
  .np-ctl.play:hover:not(:disabled) {
    background: rgba(var(--panel-accent-rgb), 0.18);
    color: var(--panel-accent);
  }
  .np-ctl:disabled {
    opacity: 0.3;
    cursor: default;
  }
  .np-idle {
    gap: 6px;
    padding: 0 10px 0 8px;
    border: 2px solid rgba(var(--panel-fg-rgb), 0.1);
    background: rgba(var(--panel-fg-rgb), 0.05);
    font-family: var(--font-body);
    font-weight: 700;
    font-size: clamp(9px, calc(var(--panel-font-size) - 2px), 12px);
    letter-spacing: 0.01em;
    color: var(--panel-fg-soft);
    cursor: pointer;
    transition: background 0.14s ease, color 0.14s ease;
  }
  .np-idle:hover {
    background: rgba(var(--panel-fg-rgb), 0.12);
    color: var(--panel-fg);
  }
  .np-idle :global(svg) {
    color: var(--panel-accent);
    opacity: 0.85;
  }
</style>
