<script lang="ts">
  interface Option {
    value: string;
    label: string;
  }

  interface Props {
    value: string;
    options: Option[];
    onchange: (value: string) => void;
    disabled?: boolean;
    ariaLabel?: string;
  }

  let { value, options, onchange, disabled = false, ariaLabel = 'Choose option' }: Props =
    $props();
</script>

<div class="px-select-wrap">
  <select
    class="px-select"
    {value}
    {disabled}
    aria-label={ariaLabel}
    onchange={(e) => onchange((e.currentTarget as HTMLSelectElement).value)}
  >
    {#each options as opt (opt.value)}
      <option value={opt.value}>{opt.label}</option>
    {/each}
  </select>
</div>

<style>
  .px-select:disabled {
    opacity: 0.45;
    cursor: not-allowed;
  }
  .px-select-wrap {
    max-width: 100%;
  }
</style>
