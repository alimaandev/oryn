<script lang="ts">
  import { focusStore } from '../../../stores/focusStore.svelte';
  import type { CustomShortcut } from '../../../types';
  import PixelIcon from '../../icons/PixelIcon.svelte';
  import PixelArt from '../../PixelArt.svelte';
  import { SUNSET } from '../../../pixelArt';

  let name = $state('');
  let target = $state('');
  let args = $state('');
  let icon = $state('');
  let formError = $state('');
  let busy = $state(false);

  const shortcuts = $derived(focusStore.shortcuts);

  async function addShortcut() {
    formError = '';
    const n = name.trim();
    const t = target.trim();
    if (!n) {
      formError = 'Give the shortcut a name.';
      return;
    }
    if (!t) {
      formError = 'Enter an executable, URI or command to run.';
      return;
    }
    const item: CustomShortcut = {
      id: `sc-${Date.now()}`,
      name: n,
      target: t,
      args: args.trim(),
      icon: icon.trim()
    };
    busy = true;
    try {
      await focusStore.setShortcuts([...shortcuts, item]);
      name = '';
      target = '';
      args = '';
      icon = '';
    } catch (err) {
      formError = err instanceof Error ? err.message : String(err);
    } finally {
      busy = false;
    }
  }

  async function removeShortcut(id: string) {
    await focusStore.setShortcuts(shortcuts.filter((s) => s.id !== id));
  }
</script>

<div class="tab-stack">
  <section class="px-card">
    <div class="card-head">
      <div>
        <div class="eyebrow">07 · Shortcuts</div>
        <h2>Custom launcher entries</h2>
        <p>
          Launch commands, executables or URIs from launcher search. Entries appear under the
          “Shortcuts” source and can be pinned to the bar.
        </p>
      </div>
      <span class="sticker pastel-lilac">{shortcuts.length} saved</span>
    </div>

    <form
      class="shortcut-form"
      onsubmit={(e) => {
        e.preventDefault();
        addShortcut();
      }}
    >
      <label class="field grow">
        <span class="field-lbl">Name</span>
        <input class="px-input" type="text" placeholder="Terminal here" bind:value={name} />
      </label>
      <label class="field grow-2">
        <span class="field-lbl">Target</span>
        <input class="px-input" type="text" placeholder="wt.exe" bind:value={target} />
      </label>
      <label class="field grow">
        <span class="field-lbl">Arguments <em>optional</em></span>
        <input class="px-input" type="text" placeholder="-d ." bind:value={args} />
      </label>
      <label class="field icon-field">
        <span class="field-lbl">Icon <em>optional</em></span>
        <input class="px-input" type="text" placeholder="›_" bind:value={icon} />
      </label>
      <button type="submit" class="px-btn accent add-btn" disabled={busy}>
        <PixelIcon name="plus" size={11} />
        Add
      </button>
    </form>

    {#if formError}
      <div class="form-error" role="alert">
        <PixelIcon name="info" size={11} />
        {formError}
      </div>
    {/if}

    <div class="notice shortcuts-note">
      <span class="notice-icon"><PixelIcon name="shortcut" size={13} /></span>
      <div>
        These are launcher entries, not global keyboard hotkeys. Target is passed straight to
        Windows, so a URI like <strong>ms-settings:bluetooth</strong> works too.
      </div>
    </div>
  </section>

  {#if shortcuts.length === 0}
    <section class="px-card empty-card">
      <div class="empty-art"><PixelArt art={SUNSET} /></div>
      <div class="empty-copy">
        <div class="eyebrow">Empty shelf</div>
        <div class="font-display empty-title">No shortcuts yet</div>
        <p>
          Try <strong>wt.exe</strong> with argument <strong>-d .</strong> for a terminal in the
          current folder, or <strong>explorer.exe</strong> with <strong>shell:Downloads</strong>.
        </p>
      </div>
    </section>
  {:else}
    <section class="px-card">
      <div class="card-head">
        <div>
          <div class="eyebrow">Saved</div>
          <h2>Your shortcuts</h2>
        </div>
      </div>
      <div class="shortcut-list">
        {#each shortcuts as sc (sc.id)}
          <div class="sc-row">
            <span class="sc-icon pastel-lilac">
              {#if sc.icon}
                <span class="sc-glyph">{sc.icon}</span>
              {:else}
                <PixelIcon name="shortcut" size={14} />
              {/if}
            </span>
            <div class="sc-copy">
              <div class="sc-name">
                {sc.name}
                {#if sc.icon}
                  <span class="icon-flag">icon {sc.icon}</span>
                {/if}
              </div>
              <div class="sc-cmd">
                <code>{sc.target}</code>
                {#if sc.args}
                  <span class="sc-args">{sc.args}</span>
                {/if}
              </div>
            </div>
            <button
              type="button"
              class="px-btn sm danger"
              aria-label={`Remove ${sc.name}`}
              onclick={() => removeShortcut(sc.id)}
            >
              <PixelIcon name="trash" size={11} />
              Remove
            </button>
          </div>
        {/each}
      </div>
    </section>
  {/if}
</div>

<style>
  .shortcut-form {
    display: flex;
    flex-wrap: wrap;
    align-items: flex-end;
    gap: 10px;
    margin-top: 4px;
  }
  .field {
    display: flex;
    flex-direction: column;
    gap: 4px;
    min-width: 0;
    flex: 1 1 130px;
  }
  .field.grow-2 {
    flex: 2 1 170px;
  }
  .field.icon-field {
    flex: 0 1 104px;
  }
  .field-lbl {
    font-family: var(--font-micro);
    font-size: 7.5px;
    letter-spacing: 0.08em;
    text-transform: uppercase;
    color: var(--ink-soft);
  }
  .field-lbl em {
    font-style: normal;
    opacity: 0.65;
    text-transform: none;
    letter-spacing: 0.02em;
  }
  .shortcut-form :global(.px-input) {
    padding: 8px 10px;
    font-size: 14px;
  }
  .add-btn {
    height: 38px;
    flex-shrink: 0;
  }
  .form-error {
    display: flex;
    align-items: center;
    gap: 6px;
    margin-top: 9px;
    padding: 7px 10px;
    border: 2px solid var(--ink);
    border-radius: 8px;
    background: #ffd9d1;
    color: var(--ink);
    font-size: 12.5px;
    font-weight: 600;
  }
  .shortcuts-note {
    margin-top: 12px;
  }
  .shortcut-list {
    display: flex;
    flex-direction: column;
  }
  .sc-row {
    display: flex;
    align-items: center;
    gap: 11px;
    padding: 10px 2px;
    border-bottom: 2px dashed var(--ink-faint);
  }
  .sc-row:last-child {
    border-bottom: none;
    padding-bottom: 2px;
  }
  .sc-icon {
    width: 38px;
    height: 38px;
    flex-shrink: 0;
    display: grid;
    place-items: center;
    border: 2px solid var(--ink);
    border-radius: 10px;
    box-shadow: 2px 2px 0 var(--ink);
    color: var(--ink);
    overflow: hidden;
  }
  .sc-glyph {
    font-family: var(--font-body);
    font-weight: 700;
    font-size: 15px;
    line-height: 1;
    max-width: 28px;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .sc-copy {
    flex: 1;
    min-width: 0;
  }
  .sc-name {
    display: flex;
    align-items: center;
    gap: 6px;
    flex-wrap: wrap;
    font-family: var(--font-body);
    font-weight: 700;
    font-size: 15px;
    line-height: 1.15;
    color: var(--ink);
  }
  .icon-flag {
    font-family: var(--font-micro);
    font-size: 6.5px;
    letter-spacing: 0.05em;
    text-transform: uppercase;
    padding: 2px 5px;
    border: 1.5px solid var(--ink-soft);
    border-radius: 4px;
    color: var(--ink-soft);
  }
  .sc-cmd {
    margin-top: 3px;
    display: flex;
    align-items: baseline;
    gap: 6px;
    flex-wrap: wrap;
    min-width: 0;
  }
  .sc-cmd code {
    font-family: var(--font-micro);
    font-size: 8.5px;
    letter-spacing: 0.02em;
    color: var(--ink);
    background: var(--paper-3);
    border: 1.5px solid var(--ink-faint);
    border-radius: 4px;
    padding: 2px 5px;
    word-break: break-all;
    user-select: text;
    -webkit-user-select: text;
  }
  .sc-args {
    font-family: var(--font-micro);
    font-size: 8.5px;
    color: var(--ink-soft);
    word-break: break-all;
    user-select: text;
    -webkit-user-select: text;
  }
  .empty-card {
    display: flex;
    align-items: center;
    gap: 20px;
  }
  .empty-art {
    width: 150px;
    flex-shrink: 0;
    border: 2px solid var(--ink);
    border-radius: 10px;
    overflow: hidden;
    box-shadow: 3px 3px 0 var(--ink);
  }
  .empty-copy {
    display: flex;
    flex-direction: column;
    gap: 5px;
  }
  .empty-copy .eyebrow {
    color: var(--accent);
  }
  .empty-title {
    font-size: 32px;
    line-height: 0.9;
    color: var(--ink);
  }
  .empty-copy p {
    font-size: 13px;
    line-height: 1.4;
    color: var(--ink-soft);
    max-width: 420px;
  }
  .empty-copy strong {
    color: var(--ink);
    font-family: var(--font-micro);
    font-size: 0.82em;
  }
</style>
