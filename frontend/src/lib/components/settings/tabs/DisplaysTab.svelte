<script lang="ts">
  import { focusStore } from '../../../stores/focusStore.svelte';
  import { updateConfig } from '../../../settings';
  import Dropdown from '../Dropdown.svelte';
  import PixelIcon from '../../icons/PixelIcon.svelte';

  const cfg = $derived(focusStore.config);
  const monitors = $derived(focusStore.monitors);

  const targetOptions = $derived([
    { value: 'primary', label: 'Primary display' },
    ...monitors.map((m) => ({
      value: m.device,
      label: `${m.name} — ${m.width}×${m.height}`
    }))
  ]);

  function isTarget(device: string, primary: boolean): boolean {
    if (!cfg) return false;
    return cfg.panel.monitor === device || (primary && cfg.panel.monitor === 'primary');
  }

  function useMonitor(device: string, primary: boolean) {
    const value = primary ? 'primary' : device;
    updateConfig((c) => (c.panel.monitor = value), true);
  }
</script>

{#if cfg}
  <div class="tab-stack">
    <section class="px-card">
      <div class="card-head">
        <div>
          <div class="eyebrow">06 · Displays</div>
          <h2>Monitors</h2>
          <p>
            Detected through the Windows display API. Placement is computed in physical pixels so
            per-monitor scaling stays crisp.
          </p>
        </div>
        <span class="sticker pastel-sky">{monitors.length} found</span>
      </div>

      <div class="row">
        <div class="row-copy">
          <div class="lbl">Panel host monitor</div>
          <div class="desc">Choose which display hosts the Oryn bar.</div>
        </div>
        <div class="row-control">
          <Dropdown
            value={cfg.panel.monitor}
            options={targetOptions}
            ariaLabel="Panel host monitor"
            onchange={(v) => updateConfig((c) => (c.panel.monitor = v), true)}
          />
        </div>
      </div>

      <div class="monitor-grid">
        {#each monitors as mon (mon.device)}
          {@const target = isTarget(mon.device, mon.primary)}
          <div class="monitor-card" class:target>
            <div class="monitor-screen">
              <span class="monitor-ratio font-display">{mon.width}×{mon.height}</span>
              <span class="monitor-stand" aria-hidden="true"></span>
            </div>
            <div class="monitor-copy">
              <div class="monitor-name">
                {mon.name}
                {#if mon.primary}
                  <span class="mini-flag">Primary</span>
                {/if}
                {#if target}
                  <span class="mini-flag flag-target">Panel target</span>
                {/if}
              </div>
              <div class="monitor-meta micro">
                {Math.round(mon.scale * 100)}% scale · origin {mon.x}, {mon.y}
              </div>
              <div class="monitor-device micro">{mon.device}</div>
            </div>
            <div class="monitor-actions">
              {#if target}
                <span class="target-chip"><PixelIcon name="check" size={10} /> In use</span>
              {:else}
                <button
                  type="button"
                  class="px-btn sm"
                  onclick={() => useMonitor(mon.device, mon.primary)}
                >
                  Use here
                </button>
              {/if}
            </div>
          </div>
        {/each}
      </div>
    </section>

    <section class="px-card">
      <div class="card-head">
        <div>
          <div class="eyebrow">Windows</div>
          <h2>Display helpers</h2>
        </div>
      </div>
      <div class="row">
        <div class="row-copy">
          <div class="lbl">Open Windows display settings</div>
          <div class="desc">Change resolution, scale or monitor arrangement in Windows.</div>
        </div>
        <button
          type="button"
          class="px-btn sm"
          onclick={() => focusStore.openSystemSettings('display')}
        >
          <PixelIcon name="desktop" size={11} />
          Open
        </button>
      </div>
      <div class="notice displays-note">
        <span class="notice-icon"><PixelIcon name="info" size={13} /></span>
        <div>
          Monitor details are refreshed each time Oryn starts. Brightness control only appears
          in the Control Center when the active display exposes it to Windows — many desktop
          monitors don't.
        </div>
      </div>
    </section>
  </div>
{/if}

<style>
  .monitor-grid {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(270px, 1fr));
    gap: 12px;
    margin-top: 12px;
  }
  .monitor-card {
    display: flex;
    align-items: center;
    gap: 11px;
    padding: 10px 11px;
    border: 2px solid var(--ink);
    border-radius: 12px;
    background: var(--paper-2);
    box-shadow: 2px 2px 0 var(--ink);
    min-width: 0;
  }
  .monitor-card.target {
    box-shadow: 3px 3px 0 var(--coral);
    background: #fffdf7;
  }
  .monitor-screen {
    position: relative;
    width: 64px;
    height: 44px;
    flex-shrink: 0;
    display: flex;
    align-items: center;
    justify-content: center;
    background: var(--ink);
    border: 2px solid var(--ink);
    border-radius: 6px;
    color: var(--paper);
    margin-bottom: 4px;
  }
  .monitor-screen::after {
    content: '';
    position: absolute;
    bottom: -7px;
    left: 50%;
    width: 20px;
    height: 5px;
    transform: translateX(-50%);
    background: var(--ink);
    border-radius: 0 0 3px 3px;
  }
  .monitor-ratio {
    font-size: 13px;
    line-height: 1;
    color: var(--mint);
  }
  .monitor-copy {
    flex: 1;
    min-width: 0;
  }
  .monitor-name {
    display: flex;
    align-items: center;
    gap: 5px;
    flex-wrap: wrap;
    font-family: var(--font-body);
    font-weight: 700;
    font-size: 14px;
    line-height: 1.15;
    color: var(--ink);
  }
  .mini-flag {
    font-family: var(--font-micro);
    font-size: 6px;
    letter-spacing: 0.07em;
    text-transform: uppercase;
    padding: 2px 4px;
    border: 1.5px solid var(--ink-soft);
    border-radius: 4px;
    color: var(--ink-soft);
    line-height: 1.1;
  }
  .flag-target {
    background: var(--coral);
    border-color: var(--ink);
    color: var(--ink);
  }
  .monitor-meta {
    font-size: 8px;
    color: var(--ink-soft);
    margin-top: 3px;
  }
  .monitor-device {
    font-size: 7px;
    color: var(--ink-soft);
    opacity: 0.7;
    margin-top: 2px;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .monitor-actions {
    flex-shrink: 0;
  }
  .target-chip {
    display: inline-flex;
    align-items: center;
    gap: 4px;
    padding: 4px 6px;
    border: 2px solid var(--ink);
    border-radius: 7px;
    background: var(--mint);
    font-family: var(--font-micro);
    font-size: 6.5px;
    letter-spacing: 0.06em;
    text-transform: uppercase;
    white-space: nowrap;
  }
  .displays-note {
    margin-top: 8px;
  }
</style>
