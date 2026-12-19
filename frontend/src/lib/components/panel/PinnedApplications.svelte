<script lang="ts">
  import { focusStore } from '../../stores/focusStore.svelte';

  const pinnedApps = $derived(
    focusStore.pinned
      .map((id) => focusStore.apps.find((a) => a.id === id))
      .filter((a): a is NonNullable<typeof a> => Boolean(a))
  );

  $effect(() => {
    for (const app of pinnedApps) {
      focusStore.ensureIcon(app.id);
    }
  });

  async function unpin(id: string) {
    await focusStore.setPinned(focusStore.pinned.filter((x) => x !== id));
  }
</script>

<div class="pinned">
  {#each pinnedApps as app (app.id)}
    {@const uri = focusStore.icons[app.id]}
    <button
      type="button"
      class="pin-tile"
      title={`${app.name} — right-click to unpin`}
      onclick={() => focusStore.launchApp(app.id)}
      oncontextmenu={(e) => {
        e.preventDefault();
        unpin(app.id);
      }}
    >
      {#if uri}
        <img src={uri} alt={app.name} draggable="false" />
      {:else}
        <span class="fallback">{app.name.slice(0, 1).toUpperCase()}</span>
      {/if}
    </button>
  {/each}
  <button
    type="button"
    class="pin-tile add"
    title="Pin apps from the launcher"
    aria-label="Pin apps from the launcher"
    onclick={() => focusStore.togglePopup('launcher')}
  >
    <span class="fallback">+</span>
  </button>
</div>

<style>
  .pinned {
    display: flex;
    align-items: center;
    gap: 4px;
    flex-shrink: 0;
  }
  .pin-tile {
    width: min(calc(var(--icon-size) + 12px), max(calc(var(--panel-height, 38px) - 10px), 22px));
    height: min(calc(var(--icon-size) + 12px), max(calc(var(--panel-height, 38px) - 10px), 22px));
    display: inline-flex;
    align-items: center;
    justify-content: center;
    border: 2px solid transparent;
    border-radius: 9px;
    background: rgba(var(--panel-fg-rgb), 0.07);
    color: var(--panel-fg);
    cursor: pointer;
    padding: 0;
    transition: background 0.14s ease, border-color 0.14s ease, transform 0.1s ease;
  }
  .pin-tile:hover {
    background: rgba(var(--panel-fg-rgb), 0.16);
    border-color: var(--panel-accent);
    transform: translateY(-2px);
  }
  .pin-tile:active {
    transform: translateY(0);
  }
  .pin-tile img {
    width: min(var(--icon-size), calc(var(--panel-height, 38px) - 16px));
    height: min(var(--icon-size), calc(var(--panel-height, 38px) - 16px));
    object-fit: contain;
    image-rendering: pixelated;
    pointer-events: none;
  }
  .fallback {
    font-family: var(--font-micro);
    font-size: 11px;
    font-weight: 700;
    color: var(--panel-fg);
  }
  .pin-tile.add .fallback {
    color: var(--panel-accent);
    font-size: 15px;
  }
  .pin-tile.add {
    border: 2px dashed rgba(var(--panel-fg-rgb), 0.25);
    background: transparent;
  }
  .pin-tile.add:hover {
    border-style: solid;
    border-color: var(--panel-accent);
    background: rgba(var(--panel-fg-rgb), 0.1);
  }
  .pin-tile.add:hover .fallback {
    color: var(--panel-accent);
  }
</style>
