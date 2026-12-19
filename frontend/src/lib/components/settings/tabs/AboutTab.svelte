<script lang="ts">
  import { focusStore } from '../../../stores/focusStore.svelte';
  import PixelIcon from '../../icons/PixelIcon.svelte';
  import logo from '../../../assets/oryn-logo.png';

  const facts = $derived([
    { label: 'Version', value: `Oryn ${focusStore.version}` },
    { label: 'Stack', value: 'Go · Wails v3 · Svelte 5 · SQLite' },
    { label: 'Platform', value: 'Windows 10 / 11 · Win32 · Core Audio · WMI' },
    { label: 'Fonts', value: 'Jersey 10 · Pixelify Sans · Silkscreen (bundled)' }
  ]);

  const notYet = [
    'Auto-hide and work-area reservation for the panel',
    'Dragging the panel to reposition it',
    'System tray icon and tray quick menu',
    'Global keyboard hotkeys (custom shortcuts are launcher entries only)',
    'Brightness slider when the active display does not expose it to Windows'
  ];
</script>

<div class="tab-stack">
  <section class="hero-card">
    <div class="hero-copy">
      <div class="eyebrow hero-kicker">08 · About</div>
      <div class="hero-title font-display">Oryn<span>.</span></div>
      <p class="hero-sub">
        A pixel-art desktop panel for Windows. Chunky pixels, cream paper, an orange infinity
        mark and a cinematic little control room — local-first and keyboard friendly.
      </p>
      <div class="hero-tags">
        <span class="sticker">Pixel Picnic edition</span>
        <span class="sticker pastel-mint">v{focusStore.version}</span>
      </div>
    </div>
    <div class="hero-art">
      <div class="hero-logo-stage">
        <img src={logo} alt="Oryn logo" draggable="false" />
      </div>
      <div class="hero-art-caption micro">ORYN · INFINITY MARK</div>
    </div>
  </section>

  <section class="px-card">
    <div class="card-head">
      <div>
        <div class="eyebrow">Details</div>
        <h2>Under the hood</h2>
      </div>
    </div>
    {#each facts as f (f.label)}
      <div class="row">
        <div class="row-copy">
          <div class="lbl">{f.label}</div>
          <div class="desc fact-value">{f.value}</div>
        </div>
      </div>
    {/each}
    <div class="row">
      <div class="row-copy">
        <div class="lbl">Settings database</div>
        <div class="desc fact-value mono-path">{focusStore.dataPath || 'Loading path…'}</div>
      </div>
      <button type="button" class="px-btn sm" onclick={() => focusStore.openDataFolder()}>
        <PixelIcon name="folder" size={11} />
        Open folder
      </button>
    </div>
  </section>

  <div class="split-grid">
    <section class="px-card">
      <div class="card-head">
        <div>
          <div class="eyebrow">Roadmap</div>
          <h2>Not yet active</h2>
        </div>
        <span class="badge-soon">Honest list</span>
      </div>
      <ul class="honest-list">
        {#each notYet as item (item)}
          <li>
            <span class="li-dot"><PixelIcon name="sparkle" size={9} /></span>
            <span>{item}</span>
          </li>
        {/each}
      </ul>
    </section>

    <section class="px-card">
      <div class="card-head">
        <div>
          <div class="eyebrow">Keys</div>
          <h2>Handy keys</h2>
        </div>
      </div>
      <div class="key-list">
        <div class="key-row">
          <span class="key-combo"><kbd>Esc</kbd></span>
          <span class="key-desc">Close the open popup</span>
        </div>
        <div class="key-row">
          <span class="key-combo"><kbd>↑</kbd><kbd>↓</kbd><kbd>←</kbd><kbd>→</kbd></span>
          <span class="key-desc">Move through launcher results</span>
        </div>
        <div class="key-row">
          <span class="key-combo"><kbd>Enter</kbd></span>
          <span class="key-desc">Launch the highlighted app</span>
        </div>
        <div class="key-row">
          <span class="key-combo"><kbd>Click</kbd></span>
          <span class="key-desc">Open the launcher, Control Center or calendar from the bar</span>
        </div>
      </div>
      <p class="keys-note">Popups close automatically when they lose focus, like a native flyout.</p>
    </section>
  </div>
</div>

<style>
  .hero-card {
    position: relative;
    display: flex;
    align-items: stretch;
    gap: 18px;
    padding: 20px 20px 20px 22px;
    background: var(--ink);
    color: var(--paper);
    border: 2px solid var(--ink);
    border-radius: 18px;
    box-shadow: 5px 5px 0 var(--coral);
    background-image: radial-gradient(rgba(251, 243, 230, 0.07) 1px, transparent 1.3px);
    background-size: 16px 16px;
    overflow: hidden;
  }
  .hero-copy {
    flex: 1;
    min-width: 0;
    display: flex;
    flex-direction: column;
    align-items: flex-start;
    gap: 7px;
  }
  .hero-kicker {
    color: var(--butter);
  }
  .hero-title {
    font-size: 62px;
    line-height: 0.8;
    color: var(--paper);
  }
  .hero-title span {
    color: var(--coral);
  }
  .hero-sub {
    font-size: 13.5px;
    line-height: 1.42;
    color: rgba(251, 243, 230, 0.72);
    max-width: 420px;
  }
  .hero-tags {
    display: flex;
    flex-wrap: wrap;
    gap: 7px;
    margin-top: 3px;
  }
  .hero-tags .sticker {
    color: var(--ink);
  }
  .hero-art {
    width: 230px;
    flex-shrink: 0;
    align-self: center;
    border: 2px solid rgba(251, 243, 230, 0.34);
    border-radius: 12px;
    overflow: hidden;
    box-shadow: 4px 4px 0 rgba(0, 0, 0, 0.4);
    background: var(--paper);
    transform: rotate(1.6deg);
  }
  .hero-logo-stage {
    display: grid;
    place-items: center;
    padding: 20px 18px;
    background-color: var(--paper);
    background-image: radial-gradient(rgba(27, 20, 32, 0.1) 1px, transparent 1.3px);
    background-size: 10px 10px;
  }
  .hero-logo-stage img {
    display: block;
    width: 100%;
    height: auto;
    image-rendering: pixelated;
    filter: drop-shadow(3px 4px 0 rgba(27, 20, 32, 0.28));
  }
  .hero-art-caption {
    padding: 4px 7px;
    background: rgba(27, 20, 32, 0.85);
    color: var(--butter);
    font-size: 6.5px;
    letter-spacing: 0.1em;
    border-top: 1.5px solid rgba(251, 243, 230, 0.25);
  }
  .fact-value {
    font-size: 13px;
  }
  .mono-path {
    font-family: var(--font-micro);
    font-size: 9.5px;
    letter-spacing: 0.02em;
    word-break: break-all;
    user-select: text;
    -webkit-user-select: text;
  }
  .split-grid {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(280px, 1fr));
    gap: 18px;
    align-items: start;
  }
  .honest-list {
    list-style: none;
    display: flex;
    flex-direction: column;
    gap: 8px;
  }
  .honest-list li {
    display: flex;
    align-items: flex-start;
    gap: 8px;
    font-size: 13px;
    line-height: 1.35;
    color: var(--ink);
    padding-bottom: 8px;
    border-bottom: 2px dashed var(--ink-faint);
  }
  .honest-list li:last-child {
    border-bottom: none;
    padding-bottom: 0;
  }
  .li-dot {
    width: 22px;
    height: 22px;
    flex-shrink: 0;
    display: grid;
    place-items: center;
    background: var(--paper-3);
    border: 2px solid var(--ink);
    border-radius: 6px;
    color: var(--ink);
  }
  .key-list {
    display: flex;
    flex-direction: column;
    gap: 8px;
  }
  .key-row {
    display: flex;
    align-items: center;
    gap: 10px;
    padding-bottom: 8px;
    border-bottom: 2px dashed var(--ink-faint);
  }
  .key-row:last-child {
    border-bottom: none;
  }
  .key-combo {
    flex-shrink: 0;
    display: inline-flex;
    gap: 3px;
    min-width: 92px;
  }
  kbd {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    min-width: 22px;
    height: 23px;
    padding: 0 6px;
    background: var(--paper-2);
    border: 2px solid var(--ink);
    border-radius: 5px;
    box-shadow: 2px 2px 0 var(--ink);
    font-family: var(--font-micro);
    font-size: 8px;
    color: var(--ink);
    line-height: 1;
  }
  .key-desc {
    font-size: 12.5px;
    line-height: 1.3;
    color: var(--ink-soft);
  }
  .keys-note {
    margin-top: 10px;
    font-size: 12px;
    line-height: 1.35;
    color: var(--ink-soft);
    border-top: 2px dashed var(--ink-faint);
    padding-top: 9px;
  }
  @media (max-width: 940px) {
    .hero-art {
      width: 170px;
    }
    .hero-title {
      font-size: 52px;
    }
  }
</style>
