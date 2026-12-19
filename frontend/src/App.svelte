<script lang="ts">
  import { onMount } from 'svelte';
  import { focusStore } from './lib/stores/focusStore.svelte';
  import { applyTheme } from './lib/theme';
  import Panel from './lib/components/panel/Panel.svelte';
  import SettingsWindow from './lib/components/settings/SettingsWindow.svelte';
  import PopupWindow from './lib/components/popovers/PopupWindow.svelte';

  type Route = 'panel' | 'settings' | 'popup';

  function getRoute(): Route {
    if (window.location.hash === '#/settings') return 'settings';
    if (window.location.hash === '#/popup') return 'popup';
    return 'panel';
  }

  let route = $state<Route>(getRoute());

  $effect(() => {
    document.body.dataset.route = route;
  });

  $effect(() => {
    const cfg = focusStore.config;
    if (cfg) applyTheme(cfg);
  });

  onMount(() => {
    document.body.dataset.route = route;
    focusStore.init();
    const onHash = () => {
      route = getRoute();
    };
    window.addEventListener('hashchange', onHash);
    return () => {
      window.removeEventListener('hashchange', onHash);
      focusStore.destroy();
    };
  });
</script>

{#if route === 'settings'}
  <SettingsWindow />
{:else if route === 'popup'}
  <PopupWindow />
{:else}
  <Panel />
{/if}
