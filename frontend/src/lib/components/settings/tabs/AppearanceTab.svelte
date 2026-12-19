<script lang="ts">
  import { focusStore } from '../../../stores/focusStore.svelte';
  import { ACCENT_SWATCHES, THEME_PRESETS, applyPreset, updateConfig } from '../../../settings';
  import { isLight, rgba } from '../../../theme';
  import Slider from '../Slider.svelte';
  import Dropdown from '../Dropdown.svelte';
  import PixelIcon from '../../icons/PixelIcon.svelte';

  const cfg = $derived(focusStore.config);
  const a = $derived(cfg?.appearance);
  const presetName = $derived(
    a?.theme === 'custom'
      ? 'Custom'
      : (THEME_PRESETS.find((p) => p.id === a?.theme)?.name ?? 'Pixel Picnic')
  );
  const faceOptions = [
    { value: 'pixel', label: 'Pixel — Pixelify Sans / Jersey 10' },
    { value: 'system', label: 'System — Segoe UI' }
  ];

  function setColor(key: 'background' | 'foreground' | 'accent', value: string) {
    updateConfig((c) => {
      c.appearance[key] = value.toUpperCase();
      if (key !== 'accent') c.appearance.theme = 'custom';
    });
  }
</script>

{#if cfg && a}
  <div class="tab-stack">
    <section class="px-card">
      <div class="card-head">
        <div>
          <div class="eyebrow">02 · Appearance</div>
          <h2>Theme presets</h2>
          <p>Pick a starting mood. Presets set colours, translucency, radius and panel metrics in one click.</p>
        </div>
        <span class="sticker">5 looks</span>
      </div>

      <div class="preset-grid">
        {#each THEME_PRESETS as p (p.id)}
          {@const active = a.theme === p.id}
          <button
            type="button"
            class="preset-card"
            class:active
            aria-pressed={active}
            onclick={() => applyPreset(p.id)}
          >
            <div class="preset-stage" style={`background:${p.background}`}>
              <div
                class="preset-bar"
                style={`background:${rgba(p.background, p.opacity)}; border-color:${rgba(p.foreground, 0.28)}; border-radius:${Math.min(9, Math.max(2, p.radius / 2))}px`}
              >
                <span class="pb-chip" style={`background:${p.accent}`}></span>
                <span class="pb-line" style={`background:${p.foreground}`}></span>
                <span class="pb-line short" style={`background:${p.foreground}`}></span>
                <span class="pb-chip" style={`background:${p.foreground}`}></span>
              </div>
            </div>
            <div class="preset-meta">
              <span class="preset-name">{p.name}</span>
              <span class="preset-tag">{p.tagline}</span>
            </div>
            <div class="preset-foot">
              <div class="swatch-dots" aria-hidden="true">
                <i style={`background:${p.background}`}></i>
                <i style={`background:${p.foreground}`}></i>
                <i style={`background:${p.accent}`}></i>
              </div>
              {#if active}
                <span class="active-flag">Active</span>
              {/if}
            </div>
          </button>
        {/each}
      </div>
    </section>

    <section class="px-card">
      <div class="card-head">
        <div>
          <div class="eyebrow">Live preview</div>
          <h2>Current look</h2>
          <p>The mock bar below uses your saved colours, opacity, radius and font scale.</p>
        </div>
        <span
          class="sticker"
          style={`background:${a.accent}; color:${isLight(a.accent) ? '#1B1420' : '#FFF6E9'}`}
        >
          {presetName}
        </span>
      </div>

      <div class="preview-stage dotted-bg">
        <div class="blob b1"></div>
        <div class="blob b2"></div>
        <div class="blob b3"></div>
        <div
          class="preview-bar"
          style={`background:${rgba(a.background, a.opacity)}; color:${a.foreground}; border-radius:${Math.min(a.radius, 30)}px; height:${cfg.panel.height}px; border-color:${rgba(a.foreground, 0.2)}; font-size:${a.fontSize}px; gap:${a.widgetSpacing}px`}
        >
          <div class="pv-left" style={`gap:${a.widgetSpacing}px`}>
            <span
              class="pv-brand"
              style={`background:${a.accent}; color:${isLight(a.accent) ? '#1B1420' : '#FFF6E9'}; width:${a.iconSize + 22}px; height:${Math.max(26, a.iconSize + 10)}px; border-radius:${Math.max(5, Math.min(12, a.radius * 0.45))}px`}
            >
              <PixelIcon name="flower" size={12} />
              Oryn
            </span>
            {#each [0, 1, 2] as i (i)}
              <span
                class="pv-dot"
                style={`width:${a.iconSize}px; height:${a.iconSize}px; background:${rgba(a.foreground, 0.14)}; border-color:${rgba(a.foreground, 0.3)}; border-radius:${Math.max(3, Math.min(8, a.radius * 0.32))}px`}
              ></span>
            {/each}
          </div>
          <div class="pv-center">
            <span
              class="pv-pill"
              style={`background:${rgba(a.foreground, 0.1)}; border-color:${rgba(a.foreground, 0.26)}; border-radius:${Math.max(4, Math.min(10, a.radius * 0.5))}px`}
            >
              ◂ Spaces ▸
            </span>
          </div>
          <div class="pv-right" style={`gap:${a.widgetSpacing}px`}>
            <span
              class="pv-status"
              style={`background:${rgba(a.foreground, 0.1)}; border-color:${rgba(a.foreground, 0.26)}; border-radius:${Math.max(4, Math.min(10, a.radius * 0.5))}px`}
            >
              <PixelIcon name="wifi" size={11} />
              <PixelIcon name="volume" size={11} />
            </span>
            <span class="pv-clock">
              <span class="pv-time">09:41</span>
              <span class="pv-date">FRI · DEC 18</span>
            </span>
          </div>
        </div>
      </div>
    </section>

    <div class="split-grid">
      <section class="px-card">
        <div class="card-head">
          <div>
            <div class="eyebrow">Palette</div>
            <h2>Ink &amp; accent</h2>
          </div>
        </div>

        <div class="color-grid">
          <label class="color-field">
            <span class="color-lbl">Background</span>
            <span class="color-box">
              <input
                type="color"
                value={a.background}
                aria-label="Panel background colour"
                oninput={(e) => setColor('background', (e.currentTarget as HTMLInputElement).value)}
              />
              <span class="color-hex">{a.background}</span>
            </span>
          </label>
          <label class="color-field">
            <span class="color-lbl">Foreground</span>
            <span class="color-box">
              <input
                type="color"
                value={a.foreground}
                aria-label="Panel foreground colour"
                oninput={(e) => setColor('foreground', (e.currentTarget as HTMLInputElement).value)}
              />
              <span class="color-hex">{a.foreground}</span>
            </span>
          </label>
          <label class="color-field">
            <span class="color-lbl">Accent</span>
            <span class="color-box">
              <input
                type="color"
                value={a.accent}
                aria-label="Accent colour"
                oninput={(e) => setColor('accent', (e.currentTarget as HTMLInputElement).value)}
              />
              <span class="color-hex">{a.accent}</span>
            </span>
          </label>
        </div>

        <div class="swatch-row">
          <div class="eyebrow swatch-kicker">Curated accents</div>
          <div class="accent-swatches">
            {#each ACCENT_SWATCHES as hex (hex)}
              <button
                type="button"
                class="accent-swatch"
                class:active={a.accent.toUpperCase() === hex}
                style={`background:${hex}`}
                aria-label={`Use accent ${hex}`}
                aria-pressed={a.accent.toUpperCase() === hex}
                onclick={() => setColor('accent', hex)}
              ></button>
            {/each}
          </div>
        </div>

        <p class="hint-line">
          Editing background or foreground switches the preset to <strong>Custom</strong> so your
          colours are kept. Accent edits stay inside the active preset.
        </p>
      </section>

      <section class="px-card">
        <div class="card-head">
          <div>
            <div class="eyebrow">Surface</div>
            <h2>Glass &amp; corners</h2>
          </div>
        </div>

        <div class="row">
          <div class="row-copy">
            <div class="lbl">Opacity</div>
            <div class="desc">Panel background translucency</div>
          </div>
          <div class="row-control">
            <Slider
              value={Math.round(a.opacity * 100)}
              min={35}
              max={100}
              unit="%"
              onchange={(v) => updateConfig((c) => (c.appearance.opacity = v / 100))}
            />
          </div>
        </div>

        <div class="row">
          <div class="row-copy">
            <div class="lbl">Corner radius</div>
            <div class="desc">Rounded corners on the floating bar</div>
          </div>
          <div class="row-control">
            <Slider
              value={a.radius}
              min={0}
              max={28}
              unit="px"
              onchange={(v) => updateConfig((c) => (c.appearance.radius = v))}
            />
          </div>
        </div>

        <div class="notice acrylic-note">
          <span class="notice-icon"><PixelIcon name="sparkle" size={13} /></span>
          <div>
            <strong>Native acrylic is always requested.</strong> Windows may fall back to a flat
            translucent fill when transparency effects are off or battery saver is active.
          </div>
        </div>
      </section>
    </div>

    <section class="px-card">
      <div class="card-head">
        <div>
          <div class="eyebrow">Type &amp; scale</div>
          <h2>Typography</h2>
          <p>Pixel fonts are bundled with Oryn, so no downloads or network are needed.</p>
        </div>
      </div>

      <div class="row">
        <div class="row-copy">
          <div class="lbl">Typeface</div>
          <div class="desc">Pixel stack for the full retro feel, or Segoe UI for a native read.</div>
        </div>
        <div class="row-control">
          <Dropdown
            value={a.fontFamily === 'system' || a.fontFamily === 'jakarta' ? 'system' : 'pixel'}
            options={faceOptions}
            ariaLabel="Typeface"
            onchange={(v) => updateConfig((c) => (c.appearance.fontFamily = v), true)}
          />
        </div>
      </div>

      <div class="row">
        <div class="row-copy">
          <div class="lbl">Panel font size</div>
          <div class="desc">Base text size inside the panel bar</div>
        </div>
        <div class="row-control">
          <Slider
            value={a.fontSize}
            min={11}
            max={17}
            unit="px"
            onchange={(v) => updateConfig((c) => (c.appearance.fontSize = v))}
          />
        </div>
      </div>

      <div class="row">
        <div class="row-copy">
          <div class="lbl">Icon size</div>
          <div class="desc">Panel and pinned application icons</div>
        </div>
        <div class="row-control">
          <Slider
            value={a.iconSize}
            min={14}
            max={24}
            unit="px"
            onchange={(v) => updateConfig((c) => (c.appearance.iconSize = v))}
          />
        </div>
      </div>

      <div class="row">
        <div class="row-copy">
          <div class="lbl">Widget gap</div>
          <div class="desc">Spacing between widgets in the bar</div>
        </div>
        <div class="row-control">
          <Slider
            value={a.widgetSpacing}
            min={2}
            max={16}
            unit="px"
            onchange={(v) => updateConfig((c) => (c.appearance.widgetSpacing = v))}
          />
        </div>
      </div>
    </section>
  </div>
{/if}

<style>
  .preset-grid {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(138px, 1fr));
    gap: 12px;
    margin-top: 4px;
  }
  .preset-card {
    position: relative;
    display: flex;
    flex-direction: column;
    gap: 7px;
    padding: 8px;
    background: var(--paper-2);
    border: 2px solid var(--ink);
    border-radius: 13px;
    box-shadow: 2px 2px 0 var(--ink);
    text-align: left;
    cursor: pointer;
    color: var(--ink);
    transition: transform 0.1s ease, box-shadow 0.1s ease;
  }
  .preset-card:hover {
    transform: translate(-1px, -1px);
    box-shadow: 4px 4px 0 var(--ink);
  }
  .preset-card:active {
    transform: translate(1px, 1px);
    box-shadow: 1px 1px 0 var(--ink);
  }
  .preset-card.active {
    box-shadow: 0 0 0 3px var(--coral), 3px 3px 0 var(--ink);
  }
  .preset-stage {
    height: 54px;
    border: 2px solid var(--ink);
    border-radius: 8px;
    display: flex;
    align-items: center;
    justify-content: center;
    padding: 0 9px;
    overflow: hidden;
  }
  .preset-bar {
    display: flex;
    align-items: center;
    gap: 5px;
    width: 100%;
    height: 24px;
    padding: 0 7px;
    border: 1.5px solid;
    box-shadow: 2px 2px 0 rgba(0, 0, 0, 0.35);
  }
  .pb-chip {
    width: 8px;
    height: 8px;
    border-radius: 2px;
    flex-shrink: 0;
  }
  .pb-line {
    height: 4px;
    width: 22px;
    border-radius: 1px;
    opacity: 0.8;
  }
  .pb-line.short {
    width: 12px;
    opacity: 0.45;
    margin-right: auto;
  }
  .preset-meta {
    display: flex;
    flex-direction: column;
    gap: 2px;
    min-width: 0;
  }
  .preset-name {
    font-family: var(--font-body);
    font-weight: 700;
    font-size: 14.5px;
    line-height: 1.1;
  }
  .preset-tag {
    font-size: 11px;
    line-height: 1.25;
    color: var(--ink-soft);
  }
  .preset-foot {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 6px;
    margin-top: auto;
  }
  .swatch-dots {
    display: inline-flex;
    gap: 3px;
  }
  .swatch-dots i {
    width: 10px;
    height: 10px;
    border: 1.5px solid var(--ink);
    border-radius: 50%;
    display: block;
  }
  .active-flag {
    font-family: var(--font-micro);
    font-size: 6.5px;
    letter-spacing: 0.08em;
    text-transform: uppercase;
    background: var(--coral);
    border: 1.5px solid var(--ink);
    border-radius: 5px;
    padding: 2px 4px;
    line-height: 1;
  }

  .preview-stage {
    position: relative;
    height: 150px;
    border: 2px solid var(--ink);
    border-radius: 13px;
    overflow: hidden;
    display: flex;
    align-items: center;
    justify-content: center;
    padding: 0 18px;
    background-color: var(--paper-3);
  }
  .blob {
    position: absolute;
    border-radius: 42% 58% 55% 45% / 48% 42% 58% 52%;
    filter: blur(2px);
    opacity: 0.85;
  }
  .blob.b1 {
    width: 130px;
    height: 110px;
    left: 4%;
    top: 8px;
    background: var(--coral);
  }
  .blob.b2 {
    width: 110px;
    height: 120px;
    left: 34%;
    bottom: -34px;
    background: var(--butter);
  }
  .blob.b3 {
    width: 140px;
    height: 110px;
    right: 3%;
    top: 2px;
    background: var(--sky);
  }
  .preview-bar {
    position: relative;
    z-index: 1;
    width: 100%;
    display: grid;
    grid-template-columns: 1fr auto 1fr;
    align-items: center;
    gap: 8px;
    padding: 0 10px;
    border: 2px solid;
    box-shadow: 4px 4px 0 rgba(27, 20, 32, 0.55);
    backdrop-filter: blur(14px) saturate(1.25);
    overflow: hidden;
  }
  .pv-left {
    display: flex;
    align-items: center;
    min-width: 0;
  }
  .pv-brand {
    display: inline-flex;
    align-items: center;
    gap: 5px;
    padding: 0 7px;
    font-family: var(--font-body);
    font-weight: 700;
    font-size: 11px;
    white-space: nowrap;
    flex-shrink: 0;
  }
  .pv-dot {
    display: inline-block;
    border: 1.5px solid;
    flex-shrink: 0;
  }
  .pv-center {
    display: flex;
    justify-content: center;
  }
  .pv-pill {
    display: inline-flex;
    align-items: center;
    padding: 4px 8px;
    border: 1.5px solid;
    font-family: var(--font-micro);
    font-size: 7px;
    letter-spacing: 0.06em;
    text-transform: uppercase;
    white-space: nowrap;
  }
  .pv-right {
    display: flex;
    align-items: center;
    justify-content: flex-end;
    min-width: 0;
  }
  .pv-status {
    display: inline-flex;
    align-items: center;
    gap: 5px;
    padding: 4px 7px;
    border: 1.5px solid;
    flex-shrink: 0;
  }
  .pv-clock {
    display: flex;
    flex-direction: column;
    line-height: 1;
    flex-shrink: 0;
  }
  .pv-time {
    font-family: var(--font-display);
    font-size: calc(var(--panel-font-size, 14px) + 10px);
    line-height: 0.8;
  }
  .pv-date {
    font-family: var(--font-micro);
    font-size: 6px;
    letter-spacing: 0.06em;
    opacity: 0.65;
    margin-top: 2px;
  }

  .split-grid {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(300px, 1fr));
    gap: 18px;
    align-items: start;
  }
  .color-grid {
    display: grid;
    grid-template-columns: repeat(3, 1fr);
    gap: 10px;
  }
  .color-field {
    display: flex;
    flex-direction: column;
    gap: 5px;
    min-width: 0;
  }
  .color-lbl {
    font-family: var(--font-micro);
    font-size: 7.5px;
    letter-spacing: 0.09em;
    text-transform: uppercase;
    color: var(--ink-soft);
  }
  .color-box {
    display: flex;
    align-items: center;
    gap: 7px;
    padding: 5px 7px;
    border: 2px solid var(--ink);
    border-radius: 9px;
    background: var(--paper-2);
    box-shadow: 2px 2px 0 var(--ink);
  }
  .color-box input[type='color'] {
    -webkit-appearance: none;
    appearance: none;
    width: 26px;
    height: 26px;
    flex-shrink: 0;
    border: 2px solid var(--ink);
    border-radius: 6px;
    padding: 0;
    background: transparent;
    cursor: pointer;
  }
  .color-box input[type='color']::-webkit-color-swatch-wrapper {
    padding: 0;
  }
  .color-box input[type='color']::-webkit-color-swatch {
    border: none;
    border-radius: 2px;
  }
  .color-hex {
    font-family: var(--font-micro);
    font-size: 8px;
    letter-spacing: 0.02em;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }
  .swatch-row {
    margin-top: 13px;
  }
  .swatch-kicker {
    color: var(--ink-soft);
    font-size: 7.5px;
    margin-bottom: 6px;
  }
  .accent-swatches {
    display: flex;
    flex-wrap: wrap;
    gap: 7px;
  }
  .accent-swatch {
    width: 26px;
    height: 26px;
    border: 2px solid var(--ink);
    border-radius: 7px;
    box-shadow: 2px 2px 0 var(--ink);
    cursor: pointer;
    transition: transform 0.08s ease;
  }
  .accent-swatch:hover {
    transform: translate(-1px, -1px);
  }
  .accent-swatch.active {
    box-shadow: 0 0 0 2.5px var(--ink), inset 0 0 0 2.5px var(--paper-2);
    transform: translate(-1px, -1px);
  }
  .hint-line {
    margin-top: 12px;
    font-size: 12px;
    line-height: 1.35;
    color: var(--ink-soft);
    border-top: 2px dashed var(--ink-faint);
    padding-top: 9px;
  }
  .hint-line strong {
    color: var(--ink);
  }
  .acrylic-note {
    margin-top: 6px;
  }
  .row-control :global(.px-slider) {
    min-width: 170px;
    width: 190px;
  }
</style>
