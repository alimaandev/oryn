<script lang="ts">
  import { focusStore } from '../../stores/focusStore.svelte';
  import PixelIcon from '../icons/PixelIcon.svelte';
  import logo from '../../assets/oryn-logo.png';
</script>

<button
  type="button"
  class="brand-btn"
  onclick={() => focusStore.togglePopup('launcher')}
  title="Open Applications"
>
  <span class="brand-mark">
    <img src={logo} alt="Oryn" draggable="false" />
  </span>
  <span class="brand-name">Oryn</span>
  <span class="brand-caret"><PixelIcon name="chevron-down" size={9} /></span>
</button>

<style>
  .brand-btn {
    display: inline-flex;
    align-items: center;
    gap: 7px;
    height: clamp(28px, calc(var(--panel-height, 38px) - 10px), 42px);
    padding: 0 8px 0 3px;
    border: 2px solid transparent;
    border-radius: 10px;
    background: transparent;
    color: var(--panel-fg);
    cursor: pointer;
    flex-shrink: 0;
    transition: background 0.14s ease, border-color 0.14s ease, transform 0.1s ease;
  }
  .brand-btn:hover {
    background: rgba(var(--panel-fg-rgb), 0.1);
    border-color: var(--panel-fg-faint);
  }
  .brand-btn:active {
    transform: translateY(1px);
  }
  .brand-mark {
    height: clamp(21px, calc(var(--panel-height, 38px) - 17px), 30px);
    aspect-ratio: 1.42 / 1;
    display: grid;
    place-items: center;
    padding: 2px 3px;
    border: 2px solid var(--ink);
    border-radius: 7px;
    background: var(--paper);
    box-shadow: 2px 2px 0 rgba(0, 0, 0, 0.4), inset 0 -2px 0 rgba(27, 20, 32, 0.12);
    flex-shrink: 0;
  }
  .brand-mark img {
    display: block;
    width: 100%;
    height: 100%;
    object-fit: contain;
    image-rendering: pixelated;
  }
  .brand-name {
    font-family: var(--font-display);
    font-size: clamp(20px, calc(var(--panel-height, 38px) * 0.58), 31px);
    line-height: 1;
    letter-spacing: 0.03em;
    padding-top: 2px;
    text-shadow: 0 1px 0 rgba(0, 0, 0, 0.35);
    white-space: nowrap;
  }
  .brand-caret {
    opacity: 0.55;
    display: inline-flex;
    margin-left: -3px;
  }
</style>
