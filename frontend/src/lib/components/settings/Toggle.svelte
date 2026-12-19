<script lang="ts">
  interface Props {
    checked: boolean;
    onchange: (value: boolean) => void;
    disabled?: boolean;
    label?: string;
  }

  let { checked, onchange, disabled = false, label = 'Toggle' }: Props = $props();
</script>

<button
  type="button"
  class="px-toggle"
  class:on={checked}
  onclick={() => onchange(!checked)}
  aria-pressed={checked}
  aria-label={label}
  {disabled}
>
  <span class="track">
    <span class="knob"></span>
  </span>
</button>

<style>
  .px-toggle {
    border: none;
    background: transparent;
    padding: 0;
    cursor: pointer;
    flex-shrink: 0;
    border-radius: 9px;
  }
  .px-toggle:disabled {
    opacity: 0.45;
    cursor: not-allowed;
  }
  .track {
    display: flex;
    align-items: center;
    width: 52px;
    height: 28px;
    padding: 2px;
    border: 2px solid var(--ink);
    border-radius: 8px;
    background: var(--paper-3);
    box-shadow: inset 2px 2px 0 rgba(27, 20, 32, 0.12), 2px 2px 0 var(--ink);
    transition: background 0.16s ease;
  }
  .knob {
    width: 20px;
    height: 20px;
    border: 2px solid var(--ink);
    border-radius: 5px;
    background: var(--paper-2);
    box-shadow: 1px 1px 0 rgba(27, 20, 32, 0.35);
    transform: translateX(0);
    transition: transform 0.16s cubic-bezier(0.2, 0.8, 0.2, 1.2);
  }
  .px-toggle.on .track {
    background: var(--accent);
  }
  .px-toggle.on .knob {
    transform: translateX(24px);
  }
  .px-toggle:hover:not(:disabled) .track {
    filter: brightness(1.03);
  }
  .px-toggle:active:not(:disabled) .knob {
    transform: translateX(0) scale(0.96);
  }
  .px-toggle.on:active:not(:disabled) .knob {
    transform: translateX(24px) scale(0.96);
  }
</style>
