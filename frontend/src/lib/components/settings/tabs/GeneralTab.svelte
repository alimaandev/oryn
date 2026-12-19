<script lang="ts">
  import { focusStore } from '../../../stores/focusStore.svelte';
  import { updateConfig } from '../../../settings';
  import Toggle from '../Toggle.svelte';
  import PixelIcon from '../../icons/PixelIcon.svelte';

  const cfg = $derived(focusStore.config);
  let confirmReset = $state(false);

  async function doReset() {
    await focusStore.resetConfig();
    confirmReset = false;
  }
</script>

{#if cfg}
  <div class="tab-stack">
    <section class="px-card">
      <div class="card-head">
        <div>
          <div class="eyebrow">01 · General</div>
          <h2>Startup &amp; session</h2>
          <p>How Oryn behaves when Windows starts and when you reach for the power buttons.</p>
        </div>
        <span class="sticker">Session</span>
      </div>

      <div class="row">
        <div class="row-copy">
          <div class="lbl">Start with Windows</div>
          <div class="desc">Launch Oryn automatically when you sign in to Windows.</div>
        </div>
        <Toggle
          checked={focusStore.startup}
          label="Start with Windows"
          onchange={(v) => focusStore.setStartup(v)}
        />
      </div>

      <div class="row">
        <div class="row-copy">
          <div class="lbl">Confirm power actions</div>
          <div class="desc">
            Restart and shut down ask for a second click inside the Control Center. Lock and sleep
            always run immediately.
          </div>
        </div>
        <Toggle
          checked={cfg.general.confirmPower}
          label="Confirm power actions"
          onchange={(v) => updateConfig((c) => (c.general.confirmPower = v), true)}
        />
      </div>

      <div class="row">
        <div class="row-copy">
          <div class="lbl">Index Windows utilities</div>
          <div class="desc">
            Include built-in Windows apps and tools in launcher search alongside Start Menu apps
            and shortcuts.
          </div>
        </div>
        <Toggle
          checked={cfg.general.includeSystemApps}
          label="Index Windows utilities"
          onchange={(v) => updateConfig((c) => (c.general.includeSystemApps = v), true)}
        />
      </div>
    </section>

    <section class="px-card">
      <div class="card-head">
        <div>
          <div class="eyebrow">Feel</div>
          <h2>Motion</h2>
          <p>Pixel pops, page rises and blinking details across popups and the Control Room.</p>
        </div>
        <span class="sticker pastel-butter">Animated</span>
      </div>

      <div class="row">
        <div class="row-copy">
          <div class="lbl">Interface animations</div>
          <div class="desc">
            Turn off for instant, still transitions everywhere. The launcher and popups stay fully
            usable.
          </div>
        </div>
        <Toggle
          checked={cfg.general.animations}
          label="Interface animations"
          onchange={(v) => updateConfig((c) => (c.general.animations = v), true)}
        />
      </div>
    </section>

    <section class="px-card">
      <div class="card-head">
        <div>
          <div class="eyebrow">Storage</div>
          <h2>Data &amp; reset</h2>
          <p>Configuration lives in a local SQLite database in your Windows profile.</p>
        </div>
        <span class="sticker pastel-mint">Local only</span>
      </div>

      <div class="row">
        <div class="row-copy">
          <div class="lbl">Settings database</div>
          <div class="desc mono-path">{focusStore.dataPath || 'Loading path…'}</div>
        </div>
        <button type="button" class="px-btn sm" onclick={() => focusStore.openDataFolder()}>
          <PixelIcon name="folder" size={11} />
          Open folder
        </button>
      </div>

      <div class="row">
        <div class="row-copy">
          <div class="lbl">Reset configuration</div>
          <div class="desc">
            Restore Pixel Picnic defaults for panel, appearance, widgets and general options. Pinned
            apps and shortcuts are kept.
          </div>
        </div>
        <div class="row-control">
          {#if !confirmReset}
            <button type="button" class="px-btn sm danger" onclick={() => (confirmReset = true)}>
              <PixelIcon name="restart" size={11} />
              Reset…
            </button>
          {:else}
            <button type="button" class="px-btn sm ghost" onclick={() => (confirmReset = false)}>
              Cancel
            </button>
            <button type="button" class="px-btn sm ink" onclick={doReset}>
              <PixelIcon name="check" size={11} />
              Confirm reset
            </button>
          {/if}
        </div>
      </div>
    </section>
  </div>
{/if}

<style>
  .mono-path {
    font-family: var(--font-micro);
    font-size: 10px;
    letter-spacing: 0.02em;
    word-break: break-all;
    user-select: text;
    -webkit-user-select: text;
  }
</style>
