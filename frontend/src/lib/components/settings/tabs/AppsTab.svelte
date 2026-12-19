<script lang="ts">
  import { focusStore } from '../../../stores/focusStore.svelte';
  import Toggle from '../Toggle.svelte';
  import PixelIcon from '../../icons/PixelIcon.svelte';
  import PixelArt from '../../PixelArt.svelte';
  import { FLOWER } from '../../../pixelArt';

  const LIMIT = 48;
  const TONES = ['pastel-coral', 'pastel-butter', 'pastel-mint', 'pastel-sky', 'pastel-lilac', 'pastel-rose'];

  let query = $state('');
  let source = $state<'all' | 'Start Menu' | 'Built-in' | 'Shortcut'>('all');

  const apps = $derived(focusStore.apps);
  const pinned = $derived(focusStore.pinned);

  const counts = $derived({
    all: apps.length,
    start: apps.filter((a) => a.source === 'Start Menu').length,
    builtin: apps.filter((a) => a.source === 'Built-in').length,
    shortcut: apps.filter((a) => a.source === 'Shortcut').length
  });

  const filtered = $derived.by(() => {
    const q = query.trim().toLowerCase();
    return apps.filter((a) => {
      if (source !== 'all' && a.source !== source) return false;
      if (!q) return true;
      return a.name.toLowerCase().includes(q) || a.id.toLowerCase().includes(q);
    });
  });

  const shown = $derived(filtered.slice(0, LIMIT));

  $effect(() => {
    for (const app of shown) focusStore.ensureIcon(app.id);
  });

  function toneFor(i: number) {
    return TONES[i % TONES.length];
  }

  async function togglePin(id: string) {
    const exists = pinned.includes(id);
    const next = exists ? pinned.filter((x) => x !== id) : [...pinned, id];
    await focusStore.setPinned(next);
  }

  function clearFilters() {
    query = '';
    source = 'all';
  }
</script>

<div class="tab-stack">
  <section class="px-card">
    <div class="card-head">
      <div>
        <div class="eyebrow">05 · Applications</div>
        <h2>Launcher library</h2>
        <p>
          Pin apps to the bar and launcher. Pins stay local in your Oryn database ({pinned.length}
          pinned · {apps.length} indexed).
        </p>
      </div>
      <span class="sticker pastel-butter">{pinned.length} pinned</span>
    </div>

    <div class="toolbar">
      <label class="search-wrap">
        <span class="search-icon"><PixelIcon name="search" size={12} /></span>
        <input
          class="px-input search-input"
          type="text"
          placeholder="Search applications…"
          bind:value={query}
          aria-label="Search applications"
        />
        {#if query}
          <button type="button" class="clear-btn" aria-label="Clear search" onclick={() => (query = '')}>
            <PixelIcon name="close" size={9} />
          </button>
        {/if}
      </label>
      <button
        type="button"
        class="px-btn sm"
        title="Rescan Start Menu shortcuts"
        onclick={() => focusStore.refreshApps()}
      >
        <PixelIcon name="restart" size={11} />
        Rescan
      </button>
    </div>

    <div class="filter-row" role="group" aria-label="Filter by source">
      {#each [
        { id: 'all', label: 'All', count: counts.all },
        { id: 'Start Menu', label: 'Start Menu', count: counts.start },
        { id: 'Built-in', label: 'Built-in', count: counts.builtin },
        { id: 'Shortcut', label: 'Shortcuts', count: counts.shortcut }
      ] as f (f.id)}
        <button
          type="button"
          class="filter-chip"
          class:active={source === f.id}
          aria-pressed={source === f.id}
          onclick={() => (source = f.id as 'all' | 'Start Menu' | 'Built-in' | 'Shortcut')}
        >
          {f.label}
          <span class="chip-count">{f.count}</span>
        </button>
      {/each}
    </div>
  </section>

  {#if shown.length === 0}
    <section class="px-card empty-card">
      <PixelArt art={FLOWER} width="92px" />
      <div class="empty-copy">
        <div class="font-display empty-title">Nothing matches</div>
        <p>
          {#if query}
            No indexed application matches “{query}”.
          {:else}
            No applications in this source group yet.
          {/if}
        </p>
        <button type="button" class="px-btn sm" onclick={clearFilters}>Reset filters</button>
      </div>
    </section>
  {:else}
    <div class="app-grid">
      {#each shown as app, i (app.id)}
        {@const isPinned = pinned.includes(app.id)}
        {@const icon = focusStore.icons[app.id]}
        <div class="app-card" class:pinned={isPinned}>
          <span class="app-icon {toneFor(i)}">
            {#if icon}
              <img src={icon} alt="" draggable="false" />
            {:else}
              <PixelIcon name="launcher" size={15} />
            {/if}
          </span>
          <div class="app-copy">
            <div class="app-name" title={app.name}>{app.name}</div>
            <div class="app-meta">
              <span class="source-badge">{app.source}</span>
              {#if isPinned}
                <span class="pin-flag">Pinned</span>
              {/if}
            </div>
          </div>
          <Toggle
            checked={isPinned}
            label={`Pin ${app.name}`}
            onchange={() => togglePin(app.id)}
          />
        </div>
      {/each}
    </div>

    {#if filtered.length > LIMIT}
      <div class="limit-note micro">
        Showing {LIMIT} of {filtered.length} matches — refine the search to narrow things down.
      </div>
    {/if}
  {/if}
</div>

<style>
  .toolbar {
    display: flex;
    align-items: center;
    gap: 9px;
    margin-top: 4px;
  }
  .search-wrap {
    position: relative;
    flex: 1;
    display: flex;
    align-items: center;
    min-width: 0;
  }
  .search-icon {
    position: absolute;
    left: 11px;
    display: inline-flex;
    color: var(--ink-soft);
    pointer-events: none;
  }
  .search-input {
    padding-left: 34px;
    padding-right: 34px;
  }
  .clear-btn {
    position: absolute;
    right: 8px;
    width: 24px;
    height: 24px;
    display: grid;
    place-items: center;
    border: 2px solid var(--ink);
    border-radius: 6px;
    background: var(--paper-3);
    color: var(--ink);
    cursor: pointer;
  }
  .clear-btn:hover {
    background: var(--coral);
  }
  .filter-row {
    display: flex;
    flex-wrap: wrap;
    gap: 7px;
    margin-top: 11px;
  }
  .filter-chip {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    padding: 5px 9px;
    border: 2px solid var(--ink);
    border-radius: 8px;
    background: var(--paper-2);
    box-shadow: 2px 2px 0 var(--ink);
    font-family: var(--font-body);
    font-weight: 600;
    font-size: 12.5px;
    line-height: 1;
    color: var(--ink);
    cursor: pointer;
    transition: transform 0.08s ease, background 0.1s ease;
  }
  .filter-chip:hover {
    transform: translate(-1px, -1px);
  }
  .filter-chip:active {
    transform: translate(1px, 1px);
    box-shadow: none;
  }
  .filter-chip.active {
    background: var(--accent);
  }
  .chip-count {
    font-family: var(--font-micro);
    font-size: 7px;
    padding: 2px 4px;
    border-radius: 4px;
    background: rgba(27, 20, 32, 0.12);
  }

  .app-grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(262px, 1fr));
    gap: 12px;
  }
  .app-card {
    display: flex;
    align-items: center;
    gap: 10px;
    padding: 9px 10px;
    background: var(--paper-2);
    border: 2px solid var(--ink);
    border-radius: 12px;
    box-shadow: 3px 3px 0 var(--ink);
    min-width: 0;
    transition: transform 0.1s ease, box-shadow 0.1s ease;
  }
  .app-card:hover {
    transform: translate(-1px, -1px);
    box-shadow: 4px 4px 0 var(--ink);
  }
  .app-card.pinned {
    box-shadow: 3px 3px 0 var(--coral);
    background: #fffdf7;
  }
  .app-card.pinned:hover {
    box-shadow: 4px 4px 0 var(--coral);
  }
  .app-icon {
    width: 36px;
    height: 36px;
    flex-shrink: 0;
    display: grid;
    place-items: center;
    border: 2px solid var(--ink);
    border-radius: 9px;
    color: var(--ink);
    overflow: hidden;
  }
  .app-icon img {
    width: 24px;
    height: 24px;
    object-fit: contain;
    image-rendering: auto;
  }
  .app-copy {
    flex: 1;
    min-width: 0;
    display: flex;
    flex-direction: column;
    gap: 3px;
  }
  .app-name {
    font-family: var(--font-body);
    font-weight: 700;
    font-size: 14px;
    line-height: 1.15;
    color: var(--ink);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .app-meta {
    display: flex;
    align-items: center;
    gap: 5px;
    flex-wrap: wrap;
  }
  .source-badge {
    font-family: var(--font-micro);
    font-size: 6.5px;
    letter-spacing: 0.07em;
    text-transform: uppercase;
    padding: 2px 5px;
    border: 1.5px solid var(--ink-soft);
    border-radius: 4px;
    color: var(--ink-soft);
    line-height: 1.2;
  }
  .pin-flag {
    font-family: var(--font-micro);
    font-size: 6.5px;
    letter-spacing: 0.07em;
    text-transform: uppercase;
    padding: 2px 5px;
    border: 1.5px solid var(--ink);
    border-radius: 4px;
    background: var(--coral);
    color: var(--ink);
    line-height: 1.2;
  }
  .limit-note {
    text-align: center;
    color: var(--ink-soft);
    font-size: 8px;
    letter-spacing: 0.03em;
    padding: 2px 0 4px;
  }
  .empty-card {
    display: flex;
    align-items: center;
    gap: 20px;
  }
  .empty-copy {
    display: flex;
    flex-direction: column;
    align-items: flex-start;
    gap: 7px;
  }
  .empty-title {
    font-size: 30px;
    line-height: 0.9;
    color: var(--ink);
  }
  .empty-copy p {
    font-size: 13px;
    color: var(--ink-soft);
  }
</style>
