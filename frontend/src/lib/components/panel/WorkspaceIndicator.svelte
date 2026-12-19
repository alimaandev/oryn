<script lang="ts">
  import { focusStore } from '../../stores/focusStore.svelte';
  import PixelIcon from '../icons/PixelIcon.svelte';

  interface Props {
    label?: string;
  }

  let { label = 'Spaces' }: Props = $props();
</script>

<div class="ws" role="group" aria-label="Window switcher">
  <button
    type="button"
    class="seg arrow"
    title="Previous window"
    aria-label="Previous window"
    onclick={() => focusStore.switchWindow(-1)}
  >
    <PixelIcon name="chevron-left" size={11} />
  </button>
  <button
    type="button"
    class="seg main"
    title="Open Task View (all open windows)"
    onclick={() => focusStore.switchWindow(0)}
  >
    <span class="dot"></span>
    <span class="label">{label}</span>
    <PixelIcon name="desktop" size={12} />
  </button>
  <button
    type="button"
    class="seg arrow"
    title="Next window"
    aria-label="Next window"
    onclick={() => focusStore.switchWindow(1)}
  >
    <PixelIcon name="chevron-right" size={11} />
  </button>
</div>

<style>
  .ws {
    display: inline-flex;
    align-items: center;
    height: clamp(24px, calc(var(--panel-height, 38px) - 12px), 34px);
    border-radius: 10px;
    border: 2px solid rgba(var(--panel-fg-rgb), 0.1);
    background: rgba(var(--panel-fg-rgb), 0.06);
    overflow: hidden;
    flex-shrink: 0;
  }
  .seg {
    height: 100%;
    border: none;
    background: transparent;
    color: var(--panel-fg);
    display: inline-flex;
    align-items: center;
    justify-content: center;
    cursor: pointer;
    transition: background 0.14s ease, color 0.14s ease;
  }
  .seg:hover {
    background: rgba(var(--panel-fg-rgb), 0.14);
  }
  .arrow {
    width: 24px;
    color: var(--panel-fg-soft);
  }
  .arrow:hover {
    color: var(--panel-fg);
  }
  .main {
    gap: 6px;
    padding: 0 9px;
    border-left: 1px solid rgba(var(--panel-fg-rgb), 0.1);
    border-right: 1px solid rgba(var(--panel-fg-rgb), 0.1);
    font-family: var(--font-body);
    font-weight: 600;
    font-size: var(--panel-font-size);
    letter-spacing: 0.02em;
  }
  .label {
    max-width: 140px;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .dot {
    width: 6px;
    height: 6px;
    background: var(--panel-accent);
    box-shadow: 0 0 0 2px rgba(var(--panel-accent-rgb), 0.25);
  }
  .main :global(svg) {
    opacity: 0.7;
  }
</style>
