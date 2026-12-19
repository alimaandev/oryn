<script lang="ts">
  import { focusStore } from '../../../stores/focusStore.svelte';
  import { updateConfig } from '../../../settings';
  import Toggle from '../Toggle.svelte';
  import Slider from '../Slider.svelte';
  import Dropdown from '../Dropdown.svelte';
  import PixelIcon from '../../icons/PixelIcon.svelte';

  const cfg = $derived(focusStore.config);

  const monitorOptions = $derived([
    { value: 'primary', label: 'Primary display' },
    ...focusStore.monitors.map((m) => ({
      value: m.device,
      label: `${m.name} — ${m.width}×${m.height} (${Math.round(m.scale * 100)}%)`
    }))
  ]);
</script>

{#if cfg}
  <div class="tab-stack">
    <section class="px-card">
      <div class="card-head">
        <div>
          <div class="eyebrow">03 · Panel</div>
          <h2>Placement &amp; size</h2>
          <p>Geometry is applied natively in physical pixels, so it lands correctly on scaled monitors.</p>
        </div>
        <span class="sticker">Live</span>
      </div>

      <div class="row">
        <div class="row-copy">
          <div class="lbl">Dock edge</div>
          <div class="desc">Pin the bar to the top or bottom of the selected monitor.</div>
        </div>
        <div class="row-control">
          <div class="seg" role="group" aria-label="Dock edge">
            <button
              type="button"
              class:active={cfg.panel.edge === 'top'}
              onclick={() => updateConfig((c) => (c.panel.edge = 'top'), true)}
            >
              Top
            </button>
            <button
              type="button"
              class:active={cfg.panel.edge === 'bottom'}
              onclick={() => updateConfig((c) => (c.panel.edge = 'bottom'), true)}
            >
              Bottom
            </button>
          </div>
        </div>
      </div>

      <div class="row">
        <div class="row-copy">
          <div class="lbl">Target monitor</div>
          <div class="desc">Which display hosts the Oryn bar.</div>
        </div>
        <div class="row-control">
          <Dropdown
            value={cfg.panel.monitor}
            options={monitorOptions}
            ariaLabel="Target monitor"
            onchange={(v) => updateConfig((c) => (c.panel.monitor = v), true)}
          />
        </div>
      </div>

      <div class="row">
        <div class="row-copy">
          <div class="lbl">Floating island</div>
          <div class="desc">
            Inset the panel from the screen edges with rounded corners. Off pins it edge-to-edge.
          </div>
        </div>
        <Toggle
          checked={cfg.panel.floating}
          label="Floating island"
          onchange={(v) => updateConfig((c) => (c.panel.floating = v), true)}
        />
      </div>

      {#if cfg.panel.floating}
        <div class="row">
          <div class="row-copy">
            <div class="lbl">Floating width</div>
            <div class="desc">Share of the monitor width the bar occupies.</div>
          </div>
          <div class="row-control">
            <Slider
              value={cfg.panel.widthPercent}
              min={40}
              max={96}
              unit="%"
              onchange={(v) => updateConfig((c) => (c.panel.widthPercent = v))}
            />
          </div>
        </div>

        <div class="row">
          <div class="row-copy">
            <div class="lbl">Screen inset</div>
            <div class="desc">Gap between the floating bar and the monitor edges.</div>
          </div>
          <div class="row-control">
            <Slider
              value={cfg.panel.floatMargin}
              min={0}
              max={24}
              unit="px"
              onchange={(v) => updateConfig((c) => (c.panel.floatMargin = v))}
            />
          </div>
        </div>
      {/if}

      <div class="row">
        <div class="row-copy">
          <div class="lbl">Panel height</div>
          <div class="desc">Vertical size of the bar in device-independent pixels.</div>
        </div>
        <div class="row-control">
          <Slider
            value={cfg.panel.height}
            min={30}
            max={68}
            unit="px"
            onchange={(v) => updateConfig((c) => (c.panel.height = v))}
          />
        </div>
      </div>

      <div class="row">
        <div class="row-copy">
          <div class="lbl">Always on top</div>
          <div class="desc">Keep the panel above normal desktop windows.</div>
        </div>
        <Toggle
          checked={cfg.panel.alwaysOnTop}
          label="Always on top"
          onchange={(v) => updateConfig((c) => (c.panel.alwaysOnTop = v), true)}
        />
      </div>
    </section>

    <section class="px-card">
      <div class="card-head">
        <div>
          <div class="eyebrow">Planned</div>
          <h2>Not yet active</h2>
          <p>These controls are stored in the config schema but the Windows runtime doesn't act on them yet.</p>
        </div>
        <span class="badge-soon">Disabled</span>
      </div>

      <div class="row planned-row">
        <div class="row-copy">
          <div class="lbl">
            Auto-hide <span class="badge-soon">Not yet active</span>
          </div>
          <div class="desc">Hide the bar when the pointer moves away. Coming in a later slice.</div>
        </div>
        <Toggle
          checked={cfg.panel.autoHide}
          disabled
          label="Auto-hide (not yet active)"
          onchange={(v) => updateConfig((c) => (c.panel.autoHide = v))}
        />
      </div>

      <div class="row planned-row">
        <div class="row-copy">
          <div class="lbl">
            Auto-hide delay <span class="badge-soon">Not yet active</span>
          </div>
          <div class="desc">How long the bar waits before hiding.</div>
        </div>
        <div class="row-control">
          <Slider
            value={cfg.panel.autoHideDelayMs}
            min={150}
            max={2000}
            step={50}
            unit="ms"
            disabled
            onchange={(v) => updateConfig((c) => (c.panel.autoHideDelayMs = v))}
          />
        </div>
      </div>

      <div class="row planned-row">
        <div class="row-copy">
          <div class="lbl">
            Reserve work area <span class="badge-soon">Not yet active</span>
          </div>
          <div class="desc">Shrink the desktop work area so maximized windows stop below the bar.</div>
        </div>
        <Toggle
          checked={cfg.panel.reserveSpace}
          disabled
          label="Reserve work area (not yet active)"
          onchange={(v) => updateConfig((c) => (c.panel.reserveSpace = v))}
        />
      </div>

      <div class="row planned-row">
        <div class="row-copy">
          <div class="lbl">
            Drag panel to move <span class="badge-soon">Not yet active</span>
          </div>
          <div class="desc">
            Move the bar with the mouse. For now use Dock edge, Target monitor and Screen inset.
          </div>
        </div>
        <span class="disabled-chip"><PixelIcon name="layout" size={11} /> Planned</span>
      </div>

      <div class="notice planned-note">
        <span class="notice-icon"><PixelIcon name="info" size={13} /></span>
        <div>
          Nothing here silently pretends to work: the switches are disabled and your saved values
          are preserved for when the runtime catches up.
        </div>
      </div>
    </section>
  </div>
{/if}

<style>
  .planned-row {
    opacity: 0.82;
  }
  .disabled-chip {
    display: inline-flex;
    align-items: center;
    gap: 5px;
    padding: 5px 8px;
    border: 2px dashed var(--ink-soft);
    border-radius: 8px;
    font-family: var(--font-micro);
    font-size: 7px;
    letter-spacing: 0.08em;
    text-transform: uppercase;
    color: var(--ink-soft);
    white-space: nowrap;
    flex-shrink: 0;
  }
  .planned-note {
    margin-top: 8px;
  }
  .row-control :global(.px-slider) {
    min-width: 170px;
    width: 190px;
  }
</style>
