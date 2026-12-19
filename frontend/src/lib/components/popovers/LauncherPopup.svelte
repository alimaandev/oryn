<script lang="ts">
  import { onMount } from 'svelte';
  import { Events } from '@wailsio/runtime';
  import { focusStore } from '../../stores/focusStore.svelte';
  import PixelIcon from '../icons/PixelIcon.svelte';
  import PixelArt from '../PixelArt.svelte';
  import { FLOWER } from '../../pixelArt';

  type Filter = 'all' | 'pinned' | 'start' | 'system' | 'custom';

  let query = $state('');
  let filter = $state<Filter>('all');
  let selectedIdx = $state(0);
  let inputEl = $state<HTMLInputElement | undefined>();
  let gridEl = $state<HTMLDivElement | undefined>();

  const SOURCE_FILTER: Record<Exclude<Filter, 'all' | 'pinned'>, string> = {
    start: 'Start Menu',
    system: 'Built-in',
    custom: 'Shortcut'
  };

  const sourceCounts = $derived.by(() => {
    const apps = focusStore.apps;
    return {
      all: apps.length,
      pinned: apps.filter((a) => focusStore.pinned.includes(a.id)).length,
      start: apps.filter((a) => a.source === 'Start Menu').length,
      system: apps.filter((a) => a.source === 'Built-in').length,
      custom: apps.filter((a) => a.source === 'Shortcut').length
    };
  });

  const chips: Array<{ id: Filter; label: string }> = [
    { id: 'all', label: 'All' },
    { id: 'pinned', label: 'Pinned' },
    { id: 'start', label: 'Start Menu' },
    { id: 'system', label: 'Built-in' },
    { id: 'custom', label: 'Shortcuts' }
  ];

  const filtered = $derived.by(() => {
    const q = query.trim().toLowerCase();
    let list = focusStore.apps;
    if (filter === 'pinned') {
      list = list.filter((a) => focusStore.pinned.includes(a.id));
    } else if (filter !== 'all') {
      const source = SOURCE_FILTER[filter];
      list = list.filter((a) => a.source === source);
    }
    if (q) {
      list = list.filter(
        (a) =>
          a.name.toLowerCase().includes(q) ||
          (a.command || '').toLowerCase().includes(q)
      );
    }
    return list.slice(0, 80);
  });

  $effect(() => {
    for (const app of filtered.slice(0, 18)) {
      focusStore.ensureIcon(app.id);
    }
  });

  // Keep the keyboard-selected card visible.
  $effect(() => {
    const idx = selectedIdx;
    if (idx < 0) return;
    const el = gridEl?.querySelector<HTMLElement>(`[data-idx="${idx}"]`);
    el?.scrollIntoView({ block: 'nearest' });
  });

  function clampSelection() {
    if (filtered.length === 0) selectedIdx = 0;
    else if (selectedIdx >= filtered.length) selectedIdx = filtered.length - 1;
  }

  function resetView() {
    selectedIdx = 0;
    clampSelection();
  }

  function setFilter(next: Filter) {
    filter = next;
    resetView();
  }

  function focusSearch() {
    requestAnimationFrame(() => {
      inputEl?.focus();
      inputEl?.select();
    });
  }

  function launch(id: string) {
    focusStore.launchApp(id);
    query = '';
    focusStore.hidePopup();
  }

  async function togglePin(id: string) {
    const exists = focusStore.pinned.includes(id);
    const next = exists
      ? focusStore.pinned.filter((x) => x !== id)
      : [...focusStore.pinned, id];
    await focusStore.setPinned(next);
  }

  function openControlRoom() {
    focusStore.hidePopup();
    focusStore.openSettings();
  }

  function tileTone(index: number): string {
    const tones = ['pastel-coral', 'pastel-butter', 'pastel-mint', 'pastel-sky', 'pastel-lilac', 'pastel-rose'];
    return tones[index % tones.length];
  }

  onMount(() => {
    focusSearch();
    const off = Events.On('popup:open', (ev: { data: string | string[] }) => {
      const kind = Array.isArray(ev?.data) ? ev.data[0] : ev?.data;
      if (kind === 'launcher') {
        query = '';
        filter = 'all';
        resetView();
        focusSearch();
      }
    });
    const onKey = (e: KeyboardEvent) => {
      const cols = 2;
      if (e.key === 'ArrowRight') {
        e.preventDefault();
        if (filtered.length) selectedIdx = Math.min(selectedIdx + 1, filtered.length - 1);
      } else if (e.key === 'ArrowLeft') {
        e.preventDefault();
        if (filtered.length) selectedIdx = Math.max(selectedIdx - 1, 0);
      } else if (e.key === 'ArrowDown') {
        e.preventDefault();
        if (filtered.length) selectedIdx = Math.min(selectedIdx + cols, filtered.length - 1);
      } else if (e.key === 'ArrowUp') {
        e.preventDefault();
        if (filtered.length) selectedIdx = Math.max(selectedIdx - cols, 0);
      } else if (e.key === 'Home') {
        if (document.activeElement === inputEl) {
          e.preventDefault();
          selectedIdx = 0;
        }
      } else if (e.key === 'End') {
        if (document.activeElement === inputEl) {
          e.preventDefault();
          selectedIdx = Math.max(filtered.length - 1, 0);
        }
      } else if (e.key === 'Enter') {
        if (filtered[selectedIdx]) {
          e.preventDefault();
          launch(filtered[selectedIdx].id);
        }
      }
    };
    window.addEventListener('keydown', onKey);
    return () => {
      off();
      window.removeEventListener('keydown', onKey);
    };
  });
</script>

<div class="launcher">
  <div class="search-wrap">
    <span class="search-icon"><PixelIcon name="search" size={15} /></span>
    <input
      bind:this={inputEl}
      class="px-input search-input"
      type="text"
      placeholder="Search apps, tools, shortcuts…"
      spellcheck="false"
      autocomplete="off"
      bind:value={query}
      oninput={resetView}
    />
    {#if query}
      <button
        type="button"
        class="clear-btn"
        aria-label="Clear search"
        onclick={() => {
          query = '';
          resetView();
          inputEl?.focus();
        }}
      >
        <PixelIcon name="close" size={10} />
      </button>
    {:else}
      <span class="search-key micro">ESC</span>
    {/if}
  </div>

  <div class="chips-row">
    {#each chips as chip (chip.id)}
      <button
        type="button"
        class="filter-chip"
        class:active={filter === chip.id}
        onclick={() => setFilter(chip.id)}
      >
        {chip.label}
        <span class="chip-count">{sourceCounts[chip.id]}</span>
      </button>
    {/each}
  </div>

  <div class="app-grid" bind:this={gridEl}>
    {#each filtered as app, i (app.id)}
      {@const uri = focusStore.icons[app.id]}
      {@const pinned = focusStore.pinned.includes(app.id)}
      <div class="app-card" class:selected={i === selectedIdx} class:pinned>
        <button
          type="button"
          class="app-launch"
          data-idx={i}
          onclick={() => launch(app.id)}
          onmouseenter={() => (selectedIdx = i)}
          title={app.command || app.name}
        >
          <span class="app-tile {tileTone(i)}">
            {#if uri}
              <img src={uri} alt="" draggable="false" />
            {:else}
              <span class="tile-letter">{app.name.slice(0, 1).toUpperCase()}</span>
            {/if}
          </span>
          <span class="app-meta">
            <span class="app-name">{app.name}</span>
            <span class="app-sub micro">
              {app.source}{#if pinned}<i class="pin-dot" title="Pinned"></i>{/if}
            </span>
          </span>
        </button>
        <button
          type="button"
          class="pin-btn"
          class:on={pinned}
          aria-pressed={pinned}
          aria-label={pinned ? `Unpin ${app.name} from the panel` : `Pin ${app.name} to the panel`}
          title={pinned ? `Unpin ${app.name}` : `Pin ${app.name} to the panel`}
          onclick={() => togglePin(app.id)}
        >
          <PixelIcon name="pin" size={12} />
        </button>
      </div>
    {/each}

    {#if filtered.length === 0}
      <div class="empty">
        <PixelArt art={FLOWER} width="56px" />
        <div class="empty-title font-display">Nothing here yet</div>
        <div class="empty-sub">No apps match {query ? `“${query}”` : 'this filter'}. Try another search.</div>
        {#if filter !== 'all' || query}
          <button
            type="button"
            class="px-btn sm"
            onclick={() => {
              query = '';
              filter = 'all';
              resetView();
              inputEl?.focus();
            }}
          >
            Clear filters
          </button>
        {/if}
      </div>
    {/if}
  </div>

  <footer class="launcher-foot">
    <div class="hints">
      <span class="hint"><kbd>←↑↓→</kbd> browse</span>
      <span class="hint"><kbd>↵</kbd> launch</span>
      <span class="hint"><PixelIcon name="pin" size={9} /> pin</span>
      <span class="hint"><kbd>esc</kbd> close</span>
    </div>
    <button type="button" class="px-btn sm accent" onclick={openControlRoom}>
      <PixelIcon name="sliders" size={11} />
      Control Room
    </button>
  </footer>
</div>

<style>
  .launcher {
    flex: 1;
    min-height: 0;
    display: flex;
    flex-direction: column;
    gap: 10px;
    padding: 0 18px 12px;
  }
  .search-wrap {
    position: relative;
    display: flex;
    align-items: center;
    flex-shrink: 0;
  }
  .search-icon {
    position: absolute;
    left: 13px;
    display: inline-flex;
    color: var(--ink);
    pointer-events: none;
  }
  .search-input {
    height: 44px;
    padding: 0 54px 0 38px;
    border-radius: 12px;
    font-size: 16px;
    box-shadow: var(--hard-sm);
  }
  .search-input:focus {
    box-shadow: var(--hard-sm), 0 0 0 3px rgba(var(--accent-rgb), 0.35);
  }
  .search-key {
    position: absolute;
    right: 12px;
    padding: 3px 6px;
    border-radius: 6px;
    background: var(--paper-3);
    color: var(--ink-soft);
    font-size: 8px;
    pointer-events: none;
  }
  .clear-btn {
    position: absolute;
    right: 8px;
    width: 26px;
    height: 26px;
    display: grid;
    place-items: center;
    border: 2px solid var(--ink);
    border-radius: 7px;
    background: var(--paper-3);
    cursor: pointer;
  }
  .clear-btn:hover {
    background: var(--rose);
  }
  .chips-row {
    display: flex;
    align-items: center;
    gap: 6px;
    flex-shrink: 0;
    overflow: hidden;
  }
  .filter-chip {
    display: inline-flex;
    align-items: center;
    gap: 5px;
    height: 28px;
    padding: 0 9px;
    border: 2px solid var(--ink-faint);
    border-radius: 9px;
    background: transparent;
    color: var(--ink-soft);
    font-family: var(--font-body);
    font-weight: 600;
    font-size: 13px;
    line-height: 1;
    cursor: pointer;
    white-space: nowrap;
    transition: background 0.12s ease, color 0.12s ease, border-color 0.12s ease, transform 0.1s ease;
  }
  .filter-chip:hover {
    border-color: var(--ink);
    color: var(--ink);
    background: var(--paper-2);
  }
  .filter-chip.active {
    background: var(--ink);
    border-color: var(--ink);
    color: var(--paper);
    box-shadow: 2px 2px 0 rgba(27, 20, 32, 0.25);
  }
  .chip-count {
    font-family: var(--font-micro);
    font-size: 7.5px;
    line-height: 1;
    padding: 2px 4px;
    border-radius: 4px;
    background: rgba(27, 20, 32, 0.1);
  }
  .filter-chip.active .chip-count {
    background: var(--accent);
    color: var(--ink);
  }
  .app-grid {
    flex: 1;
    min-height: 0;
    overflow-y: auto;
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    align-content: start;
    gap: 8px;
    padding: 4px 6px 8px 3px;
    margin: -4px -4px 0 -3px;
  }
  .app-card {
    position: relative;
    display: flex;
    align-items: stretch;
    min-width: 0;
    border: 2px solid rgba(27, 20, 32, 0.12);
    border-radius: 13px;
    background: var(--paper-2);
    transition: border-color 0.12s ease, background 0.12s ease, transform 0.1s ease,
      box-shadow 0.1s ease;
  }
  .app-card:hover {
    border-color: var(--ink);
    transform: translateY(-1px);
  }
  .app-card.selected {
    border-color: var(--ink);
    background: #fff;
    box-shadow: 3px 3px 0 var(--ink);
    transform: translate(-1px, -1px);
  }
  .app-card.pinned {
    border-color: rgba(27, 20, 32, 0.35);
  }
  .app-card.pinned.selected {
    border-color: var(--ink);
  }
  .app-launch {
    flex: 1;
    min-width: 0;
    display: flex;
    align-items: center;
    gap: 9px;
    padding: 6px 4px 6px 6px;
    border: none;
    border-radius: 11px;
    background: transparent;
    color: inherit;
    text-align: left;
    cursor: pointer;
  }
  .pin-btn {
    align-self: center;
    flex-shrink: 0;
    width: 26px;
    height: 26px;
    margin: 0 6px 0 1px;
    display: grid;
    place-items: center;
    border: 2px solid transparent;
    border-radius: 8px;
    background: rgba(27, 20, 32, 0.06);
    color: var(--ink-soft);
    cursor: pointer;
    transition: background 0.12s ease, border-color 0.12s ease, color 0.12s ease,
      transform 0.1s ease, box-shadow 0.1s ease, filter 0.12s ease;
  }
  .pin-btn:hover {
    border-color: var(--ink);
    background: var(--paper-3);
    color: var(--ink);
    transform: translateY(-1px);
  }
  .pin-btn:active {
    transform: translateY(0);
  }
  .pin-btn.on {
    border-color: var(--ink);
    background: var(--coral);
    color: var(--ink);
    box-shadow: 1.5px 1.5px 0 var(--ink);
  }
  .pin-btn.on:hover {
    background: var(--coral);
    filter: brightness(1.06);
  }
  .app-tile {
    width: 38px;
    height: 38px;
    flex-shrink: 0;
    display: grid;
    place-items: center;
    border: 2px solid var(--ink);
    border-radius: 10px;
    overflow: hidden;
  }
  .app-tile img {
    width: 24px;
    height: 24px;
    object-fit: contain;
    image-rendering: pixelated;
  }
  .tile-letter {
    font-family: var(--font-display);
    font-size: 24px;
    line-height: 1;
    color: var(--ink);
    padding-top: 2px;
  }
  .app-meta {
    flex: 1;
    display: flex;
    flex-direction: column;
    gap: 3px;
    min-width: 0;
  }
  .app-name {
    font-weight: 600;
    font-size: 15px;
    line-height: 1.1;
    color: var(--ink);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .app-sub {
    display: inline-flex;
    align-items: center;
    gap: 5px;
    font-size: 7.5px;
    letter-spacing: 0.06em;
    text-transform: uppercase;
    color: var(--ink-soft);
    white-space: nowrap;
  }
  .pin-dot {
    width: 7px;
    height: 7px;
    background: var(--coral);
    border: 1.5px solid var(--ink);
    display: inline-block;
  }
  .empty {
    grid-column: 1 / -1;
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 8px;
    padding: 34px 16px 20px;
    text-align: center;
    color: var(--ink-soft);
  }
  .empty-title {
    font-size: 30px;
    color: var(--ink);
    line-height: 1;
  }
  .empty-sub {
    font-size: 14px;
    max-width: 280px;
  }
  .launcher-foot {
    flex-shrink: 0;
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 10px;
    padding-top: 8px;
    border-top: 2px dashed var(--ink-faint);
  }
  .hints {
    display: flex;
    align-items: center;
    gap: 12px;
  }
  .hint {
    display: inline-flex;
    align-items: center;
    gap: 5px;
    font-size: 12.5px;
    color: var(--ink-soft);
  }
  kbd {
    font-family: var(--font-micro);
    font-size: 7.5px;
    padding: 3px 5px;
    border: 2px solid var(--ink);
    border-radius: 5px;
    background: var(--paper-2);
    color: var(--ink);
    box-shadow: 1px 1px 0 var(--ink);
    line-height: 1;
  }
</style>
