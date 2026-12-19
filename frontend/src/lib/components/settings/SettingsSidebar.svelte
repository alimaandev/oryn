<script module lang="ts">
  export type SettingsTab =
    | 'general'
    | 'appearance'
    | 'panel'
    | 'widgets'
    | 'applications'
    | 'displays'
    | 'shortcuts'
    | 'about';
</script>

<script lang="ts">
  import PixelArt from '../PixelArt.svelte';
  import PixelIcon from '../icons/PixelIcon.svelte';
  import { SUNSET } from '../../pixelArt';
  import { focusStore } from '../../stores/focusStore.svelte';
  import logo from '../../assets/oryn-logo.png';

  interface Props {
    activeTab: SettingsTab;
    onselect: (tab: SettingsTab) => void;
    onquit: () => void;
  }

  let { activeTab, onselect, onquit }: Props = $props();

  const items: Array<{ id: SettingsTab; label: string; icon: string; num: string }> = [
    { id: 'general', label: 'General', icon: 'sliders', num: '01' },
    { id: 'appearance', label: 'Appearance', icon: 'palette', num: '02' },
    { id: 'panel', label: 'Panel', icon: 'layout', num: '03' },
    { id: 'widgets', label: 'Widgets', icon: 'widgets', num: '04' },
    { id: 'applications', label: 'Applications', icon: 'launcher', num: '05' },
    { id: 'displays', label: 'Displays', icon: 'desktop', num: '06' },
    { id: 'shortcuts', label: 'Shortcuts', icon: 'shortcut', num: '07' },
    { id: 'about', label: 'About', icon: 'info', num: '08' }
  ];
</script>

<aside class="sidebar">
  <div class="brand">
    <div class="brand-lockup">
      <span class="brand-logo"><img src={logo} alt="" draggable="false" /></span>
      <div class="eyebrow brand-kicker">Oryn</div>
    </div>
    <div class="brand-name font-display">Control<span>.</span>Room</div>
    <div class="brand-sub micro">Pixel picnic edition</div>
  </div>

  <div class="postcard">
    <PixelArt art={SUNSET} />
    <div class="postcard-foot">
      <span>Pixel Picnic</span>
      <span class="postcard-year">EST. 2026</span>
    </div>
  </div>

  <nav class="nav" aria-label="Settings sections">
    {#each items as item (item.id)}
      <button
        type="button"
        class="nav-item"
        class:active={activeTab === item.id}
        aria-current={activeTab === item.id ? 'page' : undefined}
        onclick={() => onselect(item.id)}
      >
        <span class="nav-num">{item.num}</span>
        <span class="nav-icon"><PixelIcon name={item.icon} size={13} /></span>
        <span class="nav-label">{item.label}</span>
        <span class="nav-arrow"><PixelIcon name="chevron-right" size={9} /></span>
      </button>
    {/each}
  </nav>

  <div class="foot">
    <div class="version-row">
      <span class="micro">Oryn {focusStore.version}</span>
      <span class="local-dot" title="Local session"></span>
    </div>
    <button type="button" class="quit-btn" onclick={onquit}>
      <PixelIcon name="power" size={12} />
      Quit Oryn
    </button>
  </div>
</aside>

<style>
  .sidebar {
    width: 248px;
    flex-shrink: 0;
    height: 100%;
    display: flex;
    flex-direction: column;
    background: var(--ink);
    color: var(--paper);
    background-image: radial-gradient(rgba(251, 243, 230, 0.055) 1px, transparent 1.3px);
    background-size: 14px 14px;
    overflow: hidden;
  }
  .brand {
    padding: 18px 18px 12px;
    flex-shrink: 0;
  }
  .brand-lockup {
    display: flex;
    align-items: center;
    gap: 7px;
    margin-bottom: 4px;
  }
  .brand-logo {
    width: 34px;
    height: 25px;
    display: grid;
    place-items: center;
    padding: 2px 3px;
    background: var(--paper);
    border: 2px solid var(--ink);
    border-radius: 7px;
    box-shadow: 2px 2px 0 rgba(0, 0, 0, 0.45);
    flex-shrink: 0;
  }
  .brand-logo img {
    display: block;
    width: 100%;
    height: 100%;
    object-fit: contain;
    image-rendering: pixelated;
  }
  .brand-kicker {
    color: var(--butter);
    margin-bottom: 0;
  }
  .brand-name {
    font-size: 39px;
    line-height: 0.86;
    color: var(--paper);
    white-space: nowrap;
  }
  .brand-name span {
    color: var(--coral);
  }
  .brand-sub {
    margin-top: 5px;
    font-size: 7px;
    text-transform: uppercase;
    letter-spacing: 0.16em;
    color: rgba(251, 243, 230, 0.45);
  }
  .postcard {
    margin: 0 16px 12px;
    border: 2px solid rgba(251, 243, 230, 0.28);
    border-radius: 10px;
    overflow: hidden;
    box-shadow: 3px 3px 0 rgba(0, 0, 0, 0.35);
    flex-shrink: 0;
    background: #1b1035;
  }
  .postcard :global(svg) {
    display: block;
  }
  .postcard-foot {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 5px 7px;
    border-top: 1px solid rgba(251, 243, 230, 0.22);
    font-family: var(--font-micro);
    font-size: 6.5px;
    letter-spacing: 0.1em;
    text-transform: uppercase;
    color: var(--paper);
    background: rgba(27, 20, 32, 0.72);
  }
  .postcard-year {
    color: var(--butter);
  }
  .nav {
    flex: 1;
    min-height: 0;
    overflow-y: auto;
    display: flex;
    flex-direction: column;
    gap: 3px;
    padding: 2px 12px 12px;
  }
  .nav::-webkit-scrollbar {
    width: 8px;
  }
  .nav::-webkit-scrollbar-thumb {
    background: rgba(251, 243, 230, 0.25);
    border: 2px solid transparent;
    background-clip: content-box;
  }
  .nav-item {
    display: flex;
    align-items: center;
    gap: 8px;
    min-height: 36px;
    padding: 6px 8px;
    border: 2px solid transparent;
    border-radius: 9px;
    background: transparent;
    color: rgba(251, 243, 230, 0.66);
    font-family: var(--font-body);
    font-weight: 600;
    font-size: 14px;
    line-height: 1;
    text-align: left;
    cursor: pointer;
    transition: background 0.12s ease, color 0.12s ease, transform 0.1s ease;
  }
  .nav-item:hover {
    background: rgba(251, 243, 230, 0.08);
    color: var(--paper);
  }
  .nav-item.active {
    background: var(--paper);
    border-color: var(--ink);
    color: var(--ink);
    box-shadow: 2px 2px 0 rgba(0, 0, 0, 0.45);
    transform: translate(-1px, -1px);
  }
  .nav-num {
    font-family: var(--font-micro);
    font-size: 6.5px;
    letter-spacing: 0.04em;
    width: 14px;
    opacity: 0.55;
    flex-shrink: 0;
  }
  .nav-item.active .nav-num {
    color: var(--coral);
    opacity: 1;
  }
  .nav-icon {
    display: inline-flex;
    flex-shrink: 0;
    opacity: 0.8;
  }
  .nav-item.active .nav-icon {
    color: var(--ink);
    opacity: 1;
  }
  .nav-label {
    flex: 1;
    min-width: 0;
  }
  .nav-arrow {
    display: inline-flex;
    opacity: 0;
    transition: opacity 0.12s ease;
  }
  .nav-item.active .nav-arrow {
    opacity: 0.6;
  }
  .foot {
    flex-shrink: 0;
    padding: 10px 14px 14px;
    border-top: 1px solid rgba(251, 243, 230, 0.14);
    display: flex;
    flex-direction: column;
    gap: 8px;
  }
  .version-row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    color: rgba(251, 243, 230, 0.48);
  }
  .version-row .micro {
    font-size: 7px;
    letter-spacing: 0.08em;
    text-transform: uppercase;
  }
  .local-dot {
    width: 6px;
    height: 6px;
    background: var(--mint);
    box-shadow: 0 0 0 2px rgba(123, 216, 168, 0.2);
  }
  .quit-btn {
    display: flex;
    align-items: center;
    justify-content: center;
    gap: 7px;
    width: 100%;
    padding: 8px 10px;
    border: 2px solid rgba(255, 159, 178, 0.55);
    border-radius: 8px;
    background: transparent;
    color: var(--rose);
    font-family: var(--font-body);
    font-weight: 600;
    font-size: 13px;
    cursor: pointer;
    transition: background 0.12s ease, color 0.12s ease;
  }
  .quit-btn:hover {
    background: var(--rose);
    border-color: var(--ink);
    color: var(--ink);
  }
</style>
