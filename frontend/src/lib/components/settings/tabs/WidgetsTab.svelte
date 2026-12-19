<script lang="ts">
  import { focusStore } from '../../../stores/focusStore.svelte';
  import { updateConfig, widgetMeta } from '../../../settings';
  import type { WidgetConfig } from '../../../types';
  import Toggle from '../Toggle.svelte';
  import PixelIcon from '../../icons/PixelIcon.svelte';

  const cfg = $derived(focusStore.config);

  const RANK: Record<string, number> = { left: 0, center: 1, right: 2 };
  const TONES = ['pastel-coral', 'pastel-butter', 'pastel-mint', 'pastel-sky', 'pastel-lilac', 'pastel-rose'];

  const widgets = $derived(
    (cfg?.widgets ?? []).slice().sort(
      (a, b) =>
        (RANK[a.align] ?? 9) - (RANK[b.align] ?? 9) ||
        a.order - b.order ||
        a.id.localeCompare(b.id)
    )
  );
  const activeCount = $derived(widgets.filter((w) => w.visible).length);
  const countOn = (align: string) =>
    widgets.filter((w) => w.visible && w.align === align).length;

  function toneFor(i: number) {
    return TONES[i % TONES.length];
  }

  function canMove(w: WidgetConfig, delta: number): boolean {
    const list = widgets.filter((x) => x.align === w.align);
    const idx = list.findIndex((x) => x.id === w.id);
    const next = idx + delta;
    return next >= 0 && next < list.length;
  }

  function changeAlign(id: string, align: 'left' | 'center' | 'right') {
    updateConfig((c) => {
      const w = c.widgets.find((x) => x.id === id);
      if (!w || w.align === align) return;
      w.align = align;
      const siblings = c.widgets.filter((x) => x.id !== id && x.align === align);
      w.order = siblings.reduce((m, x) => Math.max(m, x.order), -1) + 1;
    }, true);
  }

  function moveWidget(id: string, delta: number) {
    updateConfig((c) => {
      const w = c.widgets.find((x) => x.id === id);
      if (!w) return;
      const list = c.widgets
        .filter((x) => x.align === w.align)
        .sort((a, b) => a.order - b.order || a.id.localeCompare(b.id));
      const idx = list.findIndex((x) => x.id === id);
      const next = idx + delta;
      if (idx < 0 || next < 0 || next >= list.length) return;
      const ids = list.map((x) => x.id);
      [ids[idx], ids[next]] = [ids[next], ids[idx]];
      ids.forEach((wid, order) => {
        const target = c.widgets.find((x) => x.id === wid);
        if (target) target.order = order;
      });
    }, true);
  }
</script>

{#if cfg}
  <div class="tab-stack">
    <section class="px-card overview">
      <div class="card-head">
        <div>
          <div class="eyebrow">04 · Widgets</div>
          <h2>Bar layout</h2>
          <p>Show, hide, align and reorder the pieces that make up the Oryn bar.</p>
        </div>
        <span class="sticker pastel-mint">{activeCount} active</span>
      </div>

      <div class="stat-strip">
        <div class="stat-tile pastel-coral">
          <span class="stat-num font-display">{activeCount}</span>
          <span class="stat-lbl">Visible</span>
        </div>
        <div class="stat-tile pastel-sky">
          <span class="stat-num font-display">{countOn('left')}</span>
          <span class="stat-lbl">Left</span>
        </div>
        <div class="stat-tile pastel-butter">
          <span class="stat-num font-display">{countOn('center')}</span>
          <span class="stat-lbl">Center</span>
        </div>
        <div class="stat-tile pastel-mint">
          <span class="stat-num font-display">{countOn('right')}</span>
          <span class="stat-lbl">Right</span>
        </div>
      </div>
    </section>

    <section class="px-card">
      <div class="card-head">
        <div>
          <div class="eyebrow">Arrangement</div>
          <h2>Widgets on the bar</h2>
          <p>
            Order flows from top to bottom. Use the arrows to shuffle widgets that share a side of
            the bar.
          </p>
        </div>
      </div>

      <div class="widget-list">
        {#each widgets as w, i (w.id)}
          {@const meta = widgetMeta(w.type)}
          <div class="widget-row" class:hidden-widget={!w.visible}>
            <span class="w-icon {toneFor(i)}">
              <PixelIcon name={meta.icon} size={15} />
            </span>
            <div class="w-copy">
              <div class="lbl">
                {meta.label}
                {#if !w.visible}
                  <span class="badge-soon">Hidden</span>
                {/if}
              </div>
              <div class="desc">{meta.description}</div>
            </div>

            <div class="w-controls">
              <div class="order-btns">
                <button
                  type="button"
                  class="order-btn"
                  aria-label={`Move ${meta.label} up`}
                  title="Move earlier"
                  disabled={!canMove(w, -1)}
                  onclick={() => moveWidget(w.id, -1)}
                >
                  ↑
                </button>
                <button
                  type="button"
                  class="order-btn"
                  aria-label={`Move ${meta.label} down`}
                  title="Move later"
                  disabled={!canMove(w, 1)}
                  onclick={() => moveWidget(w.id, 1)}
                >
                  ↓
                </button>
              </div>

              <div class="seg" role="group" aria-label={`${meta.label} alignment`}>
                {#each ['left', 'center', 'right'] as align (align)}
                  <button
                    type="button"
                    class:active={w.align === align}
                    aria-pressed={w.align === align}
                    onclick={() => changeAlign(w.id, align as 'left' | 'center' | 'right')}
                  >
                    {align === 'left' ? 'Left' : align === 'center' ? 'Center' : 'Right'}
                  </button>
                {/each}
              </div>

              <Toggle
                checked={w.visible}
                label={`${meta.label} visible`}
                onchange={(v) =>
                  updateConfig((c) => {
                    const t = c.widgets.find((x) => x.id === w.id);
                    if (t) t.visible = v;
                  }, true)}
              />
            </div>
          </div>
        {/each}
      </div>

      <div class="notice widgets-note">
        <span class="notice-icon"><PixelIcon name="info" size={13} /></span>
        <div>
          The bar renders three groups — left, center and right. Empty groups collapse
          automatically, so hiding a widget never leaves a gap.
        </div>
      </div>
    </section>
  </div>
{/if}

<style>
  .overview {
    background: var(--paper-2);
  }
  .stat-strip {
    display: grid;
    grid-template-columns: repeat(4, 1fr);
    gap: 10px;
  }
  .stat-tile {
    display: flex;
    flex-direction: column;
    gap: 2px;
    padding: 9px 12px 8px;
    border: 2px solid var(--ink);
    border-radius: 11px;
    box-shadow: 2px 2px 0 var(--ink);
  }
  .stat-num {
    font-size: 34px;
    line-height: 0.8;
    color: var(--ink);
  }
  .stat-lbl {
    font-family: var(--font-micro);
    font-size: 7px;
    letter-spacing: 0.1em;
    text-transform: uppercase;
    color: var(--ink);
    opacity: 0.7;
  }
  .widget-list {
    display: flex;
    flex-direction: column;
  }
  .widget-row {
    display: flex;
    align-items: center;
    gap: 11px;
    padding: 10px 2px;
    border-bottom: 2px dashed var(--ink-faint);
  }
  .widget-row:last-child {
    border-bottom: none;
    padding-bottom: 2px;
  }
  .w-icon {
    width: 38px;
    height: 38px;
    flex-shrink: 0;
    display: grid;
    place-items: center;
    border: 2px solid var(--ink);
    border-radius: 10px;
    box-shadow: 2px 2px 0 var(--ink);
    color: var(--ink);
    transition: opacity 0.12s ease;
  }
  .hidden-widget .w-icon {
    opacity: 0.4;
    box-shadow: none;
  }
  .w-copy {
    flex: 1;
    min-width: 0;
  }
  .w-copy .lbl {
    font-family: var(--font-body);
    font-weight: 700;
    font-size: 15px;
    line-height: 1.2;
    display: flex;
    align-items: center;
    gap: 6px;
    flex-wrap: wrap;
  }
  .hidden-widget .w-copy .lbl {
    color: var(--ink-soft);
  }
  .w-copy .desc {
    font-size: 12px;
    line-height: 1.3;
    color: var(--ink-soft);
    margin-top: 2px;
  }
  .w-controls {
    display: flex;
    align-items: center;
    gap: 9px;
    flex-shrink: 0;
  }
  .order-btns {
    display: flex;
    flex-direction: column;
    gap: 3px;
  }
  .order-btn {
    width: 24px;
    height: 19px;
    display: grid;
    place-items: center;
    padding: 0;
    background: var(--paper-2);
    border: 2px solid var(--ink);
    border-radius: 5px;
    box-shadow: 1px 1px 0 var(--ink);
    font-family: var(--font-body);
    font-size: 11px;
    font-weight: 700;
    line-height: 1;
    color: var(--ink);
    cursor: pointer;
  }
  .order-btn:hover:not(:disabled) {
    background: var(--butter);
  }
  .order-btn:active:not(:disabled) {
    transform: translate(1px, 1px);
    box-shadow: none;
  }
  .order-btn:disabled {
    opacity: 0.3;
    cursor: not-allowed;
    box-shadow: none;
  }
  .widgets-note {
    margin-top: 10px;
  }
  @media (max-width: 1020px) {
    .w-controls {
      gap: 6px;
    }
  }
</style>
