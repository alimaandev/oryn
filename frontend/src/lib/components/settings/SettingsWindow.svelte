<script lang="ts">
  import '../../styles/settings.css';
  import { focusStore } from '../../stores/focusStore.svelte';
  import SettingsSidebar, { type SettingsTab } from './SettingsSidebar.svelte';
  import GeneralTab from './tabs/GeneralTab.svelte';
  import AppearanceTab from './tabs/AppearanceTab.svelte';
  import PanelTab from './tabs/PanelTab.svelte';
  import WidgetsTab from './tabs/WidgetsTab.svelte';
  import AppsTab from './tabs/AppsTab.svelte';
  import DisplaysTab from './tabs/DisplaysTab.svelte';
  import ShortcutsTab from './tabs/ShortcutsTab.svelte';
  import AboutTab from './tabs/AboutTab.svelte';
  import PixelIcon from '../icons/PixelIcon.svelte';

  let activeTab = $state<SettingsTab>('general');

  const META: Record<SettingsTab, { num: string; title: string; subtitle: string }> = {
    general: {
      num: '01',
      title: 'General',
      subtitle: 'Startup, session behavior, motion and local data.'
    },
    appearance: {
      num: '02',
      title: 'Appearance',
      subtitle: 'Theme presets, colours, glass and pixel typography.'
    },
    panel: {
      num: '03',
      title: 'Panel',
      subtitle: 'Placement, floating geometry and screen anchoring.'
    },
    widgets: {
      num: '04',
      title: 'Widgets',
      subtitle: 'Show, align and reorder the pieces that make up the bar.'
    },
    applications: {
      num: '05',
      title: 'Applications',
      subtitle: 'Pin apps and search everything indexed for the launcher.'
    },
    displays: {
      num: '06',
      title: 'Displays',
      subtitle: 'Detected monitors and the panel’s home screen.'
    },
    shortcuts: {
      num: '07',
      title: 'Shortcuts',
      subtitle: 'Custom commands that appear in launcher search.'
    },
    about: {
      num: '08',
      title: 'About',
      subtitle: 'Version, stack, data location and an honest roadmap.'
    }
  };

  const meta = $derived(META[activeTab]);
  const cfg = $derived(focusStore.config);
</script>

<div class="settings-shell">
  <SettingsSidebar
    {activeTab}
    onselect={(t) => (activeTab = t)}
    onquit={() => focusStore.quit()}
  />

  <main class="stage">
    <div class="checker-strip stage-checker" aria-hidden="true"></div>
    <div class="stage-inner">
      <header class="stage-head">
        <div class="head-copy">
          <div class="eyebrow head-kicker">Control Room · {meta.num}</div>
          <h1 class="font-display head-title">{meta.title}</h1>
          <p class="head-sub">{meta.subtitle}</p>
        </div>
        <div class="save-card">
          <div class="save-top">
            <span class="save-dot blink" aria-hidden="true"></span>
            <span class="save-label">Autosave</span>
          </div>
          <div class="save-sub micro">Local SQLite · debounced</div>
        </div>
      </header>

      {#if focusStore.loading && !cfg}
        <div class="px-card state-card">
          <span class="state-icon"><PixelIcon name="sparkle" size={16} /></span>
          <div>
            <div class="state-title">Warming up the Control Room…</div>
            <div class="state-desc">Loading configuration from local storage.</div>
          </div>
        </div>
      {:else if focusStore.error && !cfg}
        <div class="px-card state-card err">
          <span class="state-icon"><PixelIcon name="info" size={16} /></span>
          <div>
            <div class="state-title">Couldn’t load the configuration</div>
            <div class="state-desc">{focusStore.error}</div>
          </div>
        </div>
      {:else if !cfg}
        <div class="px-card state-card">
          <span class="state-icon"><PixelIcon name="info" size={16} /></span>
          <div>
            <div class="state-title">No configuration available</div>
            <div class="state-desc">The backend returned an empty state.</div>
          </div>
        </div>
      {:else}
        {#if focusStore.error}
          <div class="err-banner" role="alert">
            <PixelIcon name="info" size={12} />
            {focusStore.error}
          </div>
        {/if}

        {#key activeTab}
          <div class="tab-body rise">
            {#if activeTab === 'general'}
              <GeneralTab />
            {:else if activeTab === 'appearance'}
              <AppearanceTab />
            {:else if activeTab === 'panel'}
              <PanelTab />
            {:else if activeTab === 'widgets'}
              <WidgetsTab />
            {:else if activeTab === 'applications'}
              <AppsTab />
            {:else if activeTab === 'displays'}
              <DisplaysTab />
            {:else if activeTab === 'shortcuts'}
              <ShortcutsTab />
            {:else if activeTab === 'about'}
              <AboutTab />
            {/if}
          </div>
        {/key}

        <footer class="stage-foot micro">
          <span>Oryn Control Room · {meta.num}/08</span>
          <span>Changes save automatically</span>
        </footer>
      {/if}
    </div>
  </main>
</div>

<style>
  .settings-shell {
    width: 100%;
    height: 100%;
    display: flex;
    background: var(--paper);
    color: var(--ink);
    overflow: hidden;
  }
  .stage {
    position: relative;
    flex: 1;
    min-width: 0;
    height: 100%;
    overflow-y: auto;
    overflow-x: hidden;
    background-color: var(--paper);
    background-image:
      radial-gradient(rgba(27, 20, 32, 0.1) 1px, transparent 1.3px),
      linear-gradient(180deg, #fffaf1 0%, #fbf3e6 42%, #f6ead7 100%);
    background-size: 18px 18px, 100% 100%;
  }
  .stage-checker {
    position: sticky;
    top: 0;
    z-index: 6;
    height: 9px;
    border-bottom: 2px solid var(--ink);
  }
  .stage-inner {
    max-width: 1020px;
    margin: 0 auto;
    padding: 24px 30px 30px;
    display: flex;
    flex-direction: column;
    gap: 20px;
  }
  .stage-head {
    display: flex;
    align-items: flex-end;
    justify-content: space-between;
    gap: 18px;
  }
  .head-copy {
    min-width: 0;
  }
  .head-kicker {
    color: var(--accent);
    margin-bottom: 5px;
  }
  .head-title {
    font-size: 58px;
    line-height: 0.8;
    color: var(--ink);
    letter-spacing: 0.01em;
  }
  .head-sub {
    margin-top: 8px;
    font-size: 14.5px;
    line-height: 1.35;
    color: var(--ink-soft);
    max-width: 560px;
  }
  .save-card {
    flex-shrink: 0;
    display: flex;
    flex-direction: column;
    gap: 3px;
    padding: 9px 12px 8px;
    background: var(--ink);
    color: var(--paper);
    border: 2px solid var(--ink);
    border-radius: 11px;
    box-shadow: 3px 3px 0 var(--coral);
    transform: rotate(1deg);
  }
  .save-top {
    display: flex;
    align-items: center;
    gap: 7px;
  }
  .save-dot {
    width: 7px;
    height: 7px;
    background: var(--mint);
    box-shadow: 0 0 0 2px rgba(123, 216, 168, 0.25);
  }
  .save-label {
    font-family: var(--font-body);
    font-weight: 700;
    font-size: 14px;
    line-height: 1;
  }
  .save-sub {
    font-size: 7px;
    letter-spacing: 0.07em;
    text-transform: uppercase;
    color: rgba(251, 243, 230, 0.55);
  }
  .tab-body {
    min-height: 340px;
  }
  .state-card {
    display: flex;
    align-items: center;
    gap: 13px;
  }
  .state-card.err {
    background: #ffe3dd;
  }
  .state-icon {
    width: 40px;
    height: 40px;
    flex-shrink: 0;
    display: grid;
    place-items: center;
    border: 2px solid var(--ink);
    border-radius: 10px;
    background: var(--butter);
    box-shadow: 2px 2px 0 var(--ink);
  }
  .state-title {
    font-family: var(--font-body);
    font-weight: 700;
    font-size: 17px;
  }
  .state-desc {
    font-size: 13px;
    color: var(--ink-soft);
    margin-top: 2px;
  }
  .err-banner {
    display: flex;
    align-items: center;
    gap: 7px;
    padding: 8px 11px;
    border: 2px solid var(--ink);
    border-radius: 9px;
    background: #ffd9d1;
    font-size: 13px;
    font-weight: 600;
    color: var(--ink);
  }
  .stage-foot {
    display: flex;
    justify-content: space-between;
    gap: 12px;
    padding-top: 6px;
    border-top: 2px dashed var(--ink-faint);
    color: var(--ink-soft);
    font-size: 7px;
    text-transform: uppercase;
    letter-spacing: 0.08em;
  }
  @media (max-width: 960px) {
    .stage-inner {
      padding: 20px 22px 24px;
    }
    .head-title {
      font-size: 50px;
    }
    .save-card {
      display: none;
    }
  }
</style>
