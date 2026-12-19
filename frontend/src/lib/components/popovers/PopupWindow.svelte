<script lang="ts">
  import { onMount } from 'svelte';
  import { focusStore } from '../../stores/focusStore.svelte';
  import PixelIcon from '../icons/PixelIcon.svelte';
  import logo from '../../assets/oryn-logo.png';
  import LauncherPopup from './LauncherPopup.svelte';
  import QuickPopup from './QuickPopup.svelte';
  import CalendarPopup from './CalendarPopup.svelte';

  const kind = $derived(focusStore.popupKind);

  const META = {
    launcher: { kicker: 'Oryn · Launchpad', title: 'Applications', accent: 'var(--coral)', badge: 'Browse' },
    quick: { kicker: 'Oryn · System', title: 'Control Center', accent: 'var(--butter)', badge: 'Quick' },
    calendar: { kicker: 'Oryn · Planner', title: 'Calendar', accent: 'var(--mint)', badge: 'Today' }
  } as const;

  const meta = $derived(META[kind] ?? META.launcher);

  onMount(() => {
    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape') {
        e.preventDefault();
        focusStore.hidePopup();
      }
    };
    window.addEventListener('keydown', onKey);
    return () => window.removeEventListener('keydown', onKey);
  });
</script>

<div class="pop-shell">
  <div class="top-strip" aria-hidden="true"></div>

  <header class="masthead">
    <div class="mast-copy">
      <div class="eyebrow kicker">
        <span class="kicker-logo"><img src={logo} alt="" draggable="false" /></span>
        {meta.kicker}
        <span class="kicker-dot" style={`background:${meta.accent}`}></span>
      </div>
      <h1 class="font-display title">
        {meta.title}<span class="title-dot" style={`color:${meta.accent}`}>.</span>
      </h1>
    </div>
    <div class="mast-actions">
      <span class="sticker mast-sticker" style={`background:${meta.accent}`}>{meta.badge}</span>
      <button
        type="button"
        class="px-btn icon close-btn"
        aria-label="Close popup"
        title="Close (Esc)"
        onclick={() => focusStore.hidePopup()}
      >
        <PixelIcon name="close" size={14} />
      </button>
    </div>
  </header>

  <div class="pop-body">
    {#if kind === 'quick'}
      <QuickPopup />
    {:else if kind === 'calendar'}
      <CalendarPopup />
    {:else}
      <LauncherPopup />
    {/if}
  </div>
</div>

<style>
  .pop-shell {
    width: 100%;
    height: 100%;
    display: flex;
    flex-direction: column;
    background: var(--paper);
    background-image: radial-gradient(rgba(27, 20, 32, 0.08) 1px, transparent 1.3px);
    background-size: 16px 16px;
    color: var(--ink);
    overflow: hidden;
  }
  .top-strip {
    height: 8px;
    flex-shrink: 0;
    background: repeating-conic-gradient(var(--ink) 0 25%, var(--paper-3) 0 50%) 0 0 / 8px 8px;
    border-bottom: 2px solid var(--ink);
  }
  .masthead {
    flex-shrink: 0;
    display: flex;
    align-items: flex-end;
    justify-content: space-between;
    gap: 12px;
    padding: 14px 20px 12px;
  }
  .mast-copy {
    min-width: 0;
  }
  .kicker {
    display: inline-flex;
    align-items: center;
    gap: 7px;
    color: var(--ink-soft);
    margin-bottom: 5px;
  }
  .kicker-logo {
    width: 30px;
    height: 22px;
    display: grid;
    place-items: center;
    padding: 2px 3px;
    background: var(--paper-2);
    border: 2px solid var(--ink);
    border-radius: 6px;
    box-shadow: 2px 2px 0 rgba(27, 20, 32, 0.25);
    flex-shrink: 0;
  }
  .kicker-logo img {
    display: block;
    width: 100%;
    height: 100%;
    object-fit: contain;
    image-rendering: pixelated;
  }
  .kicker-dot {
    width: 8px;
    height: 8px;
    border: 2px solid var(--ink);
    display: inline-block;
  }
  .title {
    font-size: 48px;
    line-height: 0.86;
    color: var(--ink);
    white-space: nowrap;
  }
  .title-dot {
    margin-left: 1px;
  }
  .mast-actions {
    display: flex;
    align-items: center;
    gap: 10px;
    padding-bottom: 3px;
    flex-shrink: 0;
  }
  .mast-sticker {
    transform: rotate(-3deg);
    padding: 5px 9px;
  }
  .close-btn {
    background: var(--paper-2);
  }
  .pop-body {
    flex: 1;
    min-height: 0;
    display: flex;
    flex-direction: column;
  }
</style>
