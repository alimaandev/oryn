<script lang="ts">
  import { focusStore } from '../../stores/focusStore.svelte';
  import PixelIcon from '../icons/PixelIcon.svelte';

  interface Props {
    config?: Record<string, string>;
  }

  let { config = {} }: Props = $props();

  const sys = $derived(focusStore.sysInfo);
  const showWifi = $derived(config.wifi !== 'false');
  const showVolume = $derived(config.volume !== 'false');
  const showBattery = $derived(config.battery !== 'false');
  const showPercent = $derived(config.percent !== 'false');
</script>

<div class="status-wrap">
  <button
    type="button"
    class="status-cluster"
    onclick={() => focusStore.togglePopup('quick')}
    title="Open Control Center"
  >
    <span class="chip" title="Processor load">
      <PixelIcon name="cpu" size={12} />
      <span>{Math.round(sys?.cpuPercent ?? 0)}%</span>
    </span>
    {#if showWifi}
      <span
        class="chip icon-only"
        class:off={!sys?.wifiConnected}
        title={sys?.wifiConnected ? sys.wifiSSID || 'Wi-Fi connected' : 'Wi-Fi offline'}
      >
        <PixelIcon name="wifi" size={12} />
      </span>
    {/if}
    {#if showVolume}
      <span class="chip" title="Master volume">
        <PixelIcon name={sys?.volumeMuted ? 'mute' : 'volume'} size={12} />
        {#if showPercent}
          <span>{sys?.volumeMuted ? 'OFF' : `${Math.round(sys?.volumePercent ?? 0)}%`}</span>
        {/if}
      </span>
    {/if}
    {#if showBattery && sys?.batteryPresent}
      <span class="chip" title="Battery">
        <PixelIcon name="battery" size={12} />
        {#if showPercent}
          <span>{Math.round(sys.batteryPercent)}%</span>
        {/if}
      </span>
    {/if}
  </button>

  <button
    type="button"
    class="tool-btn"
    title="Control Room (Settings)"
    aria-label="Open settings"
    onclick={() => focusStore.openSettings()}
  >
    <PixelIcon name="sliders" size={14} />
  </button>
</div>

<style>
  .status-wrap {
    display: inline-flex;
    align-items: center;
    gap: 4px;
    flex-shrink: 0;
  }
  .status-cluster {
    display: inline-flex;
    align-items: center;
    gap: 2px;
    height: clamp(24px, calc(var(--panel-height, 38px) - 12px), 34px);
    padding: 0 3px;
    border-radius: 9px;
    border: 2px solid rgba(var(--panel-fg-rgb), 0.1);
    background: rgba(var(--panel-fg-rgb), 0.06);
    color: var(--panel-fg);
    cursor: pointer;
    transition: background 0.14s ease, border-color 0.14s ease;
  }
  .status-cluster:hover {
    background: rgba(var(--panel-fg-rgb), 0.12);
    border-color: rgba(var(--panel-fg-rgb), 0.2);
  }
  .chip {
    display: inline-flex;
    align-items: center;
    gap: 4px;
    height: clamp(18px, calc(var(--panel-height, 38px) - 20px), 24px);
    padding: 0 5px;
    border-radius: 6px;
    font-family: var(--font-body);
    font-size: clamp(9px, calc(var(--panel-font-size) - 2px), 12px);
    font-weight: 700;
    letter-spacing: 0.01em;
    line-height: 1;
    color: var(--panel-fg);
    white-space: nowrap;
  }
  .chip.icon-only {
    padding: 0 4px;
  }
  .chip.off {
    color: var(--panel-fg-soft);
    opacity: 0.65;
  }
  .chip :global(svg) {
    color: var(--panel-accent);
    flex-shrink: 0;
  }
  .chip.off :global(svg) {
    color: var(--panel-fg-soft);
  }
  .tool-btn {
    width: clamp(26px, calc(var(--panel-height, 38px) - 10px), 34px);
    height: clamp(26px, calc(var(--panel-height, 38px) - 10px), 34px);
    display: inline-flex;
    align-items: center;
    justify-content: center;
    border-radius: 9px;
    border: 2px solid rgba(var(--panel-fg-rgb), 0.1);
    background: rgba(var(--panel-fg-rgb), 0.06);
    color: var(--panel-fg-soft);
    cursor: pointer;
    transition: background 0.14s ease, color 0.14s ease, transform 0.14s ease;
    flex-shrink: 0;
  }
  .tool-btn:hover {
    background: var(--panel-accent);
    border-color: transparent;
    color: #1b1420;
    transform: rotate(-6deg);
  }
</style>
