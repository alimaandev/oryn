<script lang="ts">
  import { focusStore } from '../../stores/focusStore.svelte';
  import type { WidgetConfig } from '../../types';
  import AppLauncher from '../launcher/AppLauncher.svelte';
  import PinnedApplications from './PinnedApplications.svelte';
  import WorkspaceIndicator from './WorkspaceIndicator.svelte';
  import NowPlaying from './NowPlaying.svelte';
  import Clock from './Clock.svelte';
  import SystemStatus from './SystemStatus.svelte';
  import PixelIcon from '../icons/PixelIcon.svelte';

  const FALLBACK_WIDGETS: WidgetConfig[] = [
    { id: 'w-launcher', type: 'launcher', align: 'left', order: 0, size: 'regular', visible: true },
    { id: 'w-pinned', type: 'pinned-apps', align: 'left', order: 1, size: 'regular', visible: true },
    { id: 'w-workspaces', type: 'workspaces', align: 'center', order: 0, size: 'regular', visible: true, config: { label: 'Spaces' } },
    { id: 'w-media', type: 'media', align: 'center', order: 1, size: 'regular', visible: true },
    { id: 'w-indicators', type: 'indicators', align: 'right', order: 0, size: 'regular', visible: true },
    { id: 'w-clock', type: 'clock', align: 'right', order: 1, size: 'regular', visible: true, config: { format: '24', date: 'true' } }
  ];

  const cfg = $derived(focusStore.config);
  const widgets = $derived(cfg?.widgets?.length ? cfg.widgets : FALLBACK_WIDGETS);
  const floating = $derived(cfg?.panel.floating ?? true);

  function ordered(align: 'left' | 'center' | 'right'): WidgetConfig[] {
    return widgets
      .filter((w) => w.visible && w.align === align)
      .slice()
      .sort((a, b) => a.order - b.order || a.id.localeCompare(b.id));
  }

  const leftWidgets = $derived(ordered('left'));
  const centerWidgets = $derived(ordered('center'));
  const rightWidgets = $derived(ordered('right'));

  const STAT_TYPES = new Set(['cpu', 'memory', 'battery', 'wifi', 'volume', 'network']);

  function statInfo(type: string): { icon: string; text: string; title: string } {
    const s = focusStore.sysInfo;
    switch (type) {
      case 'cpu':
        return { icon: 'cpu', text: `${Math.round(s?.cpuPercent ?? 0)}%`, title: 'Processor load' };
      case 'memory':
        return { icon: 'ram', text: `${Math.round(s?.ramPercent ?? 0)}%`, title: 'Memory in use' };
      case 'battery':
        return { icon: 'battery', text: `${Math.round(s?.batteryPercent ?? 0)}%`, title: 'Battery' };
      case 'wifi':
        return {
          icon: 'wifi',
          text: s?.wifiConnected ? 'ON' : 'OFF',
          title: s?.wifiConnected ? s.wifiSSID || 'Wi-Fi connected' : 'Wi-Fi offline'
        };
      case 'volume':
        return {
          icon: s?.volumeMuted ? 'mute' : 'volume',
          text: s?.volumeMuted ? 'OFF' : `${Math.round(s?.volumePercent ?? 0)}%`,
          title: 'Master volume'
        };
      case 'network':
        return { icon: 'sparkle', text: `${Math.round(s?.netDownKBps ?? 0)}K`, title: 'Network throughput' };
      default:
        return { icon: 'sparkle', text: '', title: type };
    }
  }
</script>

{#snippet widgetItem(w: WidgetConfig)}
  {#if w.type === 'launcher'}
    <AppLauncher />
  {:else if w.type === 'pinned-apps'}
    <PinnedApplications />
  {:else if w.type === 'workspaces'}
    <WorkspaceIndicator label={w.config?.label || 'Spaces'} />
  {:else if w.type === 'media'}
    <NowPlaying />
  {:else if w.type === 'indicators'}
    <SystemStatus config={w.config} />
  {:else if w.type === 'clock'}
    <Clock
      format={w.config?.format === '12' ? '12' : '24'}
      showDate={w.config?.date !== 'false'}
    />
  {:else if w.type === 'label'}
    <span class="text-widget">{w.config?.text || 'Focus'}</span>
  {:else if w.type === 'separator'}
    <span class="sep-widget" aria-hidden="true"></span>
  {:else if w.type === 'spacer'}
    <span class="spacer-widget" style={`width:${Math.max(4, Number(w.config?.width) || 14)}px`}></span>
  {:else if STAT_TYPES.has(w.type)}
    {@const info = statInfo(w.type)}
    <button
      type="button"
      class="stat-widget"
      title={info.title}
      onclick={() => focusStore.togglePopup('quick')}
    >
      <PixelIcon name={info.icon} size={12} />
      <span>{info.text}</span>
    </button>
  {/if}
{/snippet}

<div class="panel-root">
  <header class="panel" class:edge={!floating}>
    <div class="group left">
      {#each leftWidgets as w (w.id)}
        {@render widgetItem(w)}
      {/each}
    </div>

    <div class="group center">
      {#each centerWidgets as w (w.id)}
        {@render widgetItem(w)}
      {/each}
    </div>

    <div class="group right">
      {#each rightWidgets as w (w.id)}
        {@render widgetItem(w)}
      {/each}
    </div>
  </header>
</div>

<style>
  .panel-root {
    width: 100%;
    height: 100%;
    background: transparent;
    padding: 0;
  }
  .panel {
    position: relative;
    width: 100%;
    height: 100%;
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
    padding: 0 9px;
    border-radius: var(--radius);
    border: 2px solid var(--panel-border);
    background-color: rgba(var(--panel-bg-rgb), var(--panel-opacity));
    background-image: radial-gradient(rgba(var(--panel-fg-rgb), 0.045) 1px, transparent 1.4px),
      linear-gradient(
        180deg,
        rgba(var(--panel-fg-rgb), 0.09) 0%,
        rgba(var(--panel-fg-rgb), 0) 45%,
        rgba(0, 0, 0, 0.12) 100%
      );
    background-size: 14px 14px, 100% 100%;
    box-shadow: inset 0 0 0 1px rgba(var(--panel-fg-rgb), 0.06),
      inset 0 1px 0 rgba(var(--panel-fg-rgb), 0.16);
    backdrop-filter: blur(18px) saturate(1.25);
    -webkit-backdrop-filter: blur(18px) saturate(1.25);
    overflow: hidden;
  }
  .panel.edge {
    border-radius: 0;
    border-left: none;
    border-right: none;
    border-top: none;
  }
  .group {
    display: flex;
    align-items: center;
    gap: var(--widget-gap);
    min-width: 0;
    height: 100%;
    flex: 1 1 0;
  }
  .group.center {
    flex: 0 1 auto;
    justify-content: center;
  }
  .group.left {
    justify-content: flex-start;
    overflow: hidden;
  }
  .group.right {
    justify-content: flex-end;
    gap: 6px;
  }
  .sep-widget {
    width: 2px;
    height: clamp(16px, calc(var(--panel-height, 38px) * 0.48), 24px);
    background: var(--panel-fg-faint);
    flex-shrink: 0;
  }
  .spacer-widget {
    flex-shrink: 0;
  }
  .text-widget {
    font-family: var(--font-body);
    font-weight: 600;
    font-size: var(--panel-font-size);
    color: var(--panel-fg);
    padding: 0 6px;
    white-space: nowrap;
  }
  .stat-widget {
    display: inline-flex;
    align-items: center;
    gap: 5px;
    height: clamp(24px, calc(var(--panel-height, 38px) - 12px), 30px);
    padding: 0 8px;
    border-radius: 8px;
    border: 1.5px solid rgba(var(--panel-fg-rgb), 0.1);
    background: rgba(var(--panel-fg-rgb), 0.06);
    color: var(--panel-fg);
    font-family: var(--font-body);
    font-size: clamp(9px, calc(var(--panel-font-size) - 2px), 12px);
    font-weight: 700;
    letter-spacing: 0.01em;
    cursor: pointer;
    white-space: nowrap;
  }
  .stat-widget :global(svg) {
    color: var(--panel-accent);
  }
  .stat-widget:hover {
    background: rgba(var(--panel-fg-rgb), 0.14);
  }
</style>
