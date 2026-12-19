<script lang="ts">
  interface Props {
    value: number;
    min: number;
    max: number;
    step?: number;
    unit?: string;
    onchange: (value: number) => void;
    disabled?: boolean;
  }

  let { value, min, max, step = 1, unit = '', onchange, disabled = false }: Props = $props();

  const pct = $derived(
    max > min ? Math.min(100, Math.max(0, ((value - min) / (max - min)) * 100)) : 0
  );
</script>

<div class="px-slider">
  <input
    class="px-range"
    type="range"
    {min}
    {max}
    {step}
    {value}
    {disabled}
    style={`--pct:${pct}%`}
    oninput={(e) => onchange(Number((e.currentTarget as HTMLInputElement).value))}
  />
  <span class="slider-val">{value}{unit}</span>
</div>

<style>
  .px-slider {
    display: flex;
    align-items: center;
    gap: 10px;
    min-width: 180px;
  }
  .px-slider input {
    flex: 1;
    min-width: 90px;
  }
  .px-slider input:disabled {
    opacity: 0.45;
    cursor: not-allowed;
  }
  .slider-val {
    flex-shrink: 0;
    min-width: 52px;
    text-align: center;
    padding: 4px 6px;
    background: var(--paper-3);
    border: 2px solid var(--ink);
    border-radius: 6px;
    box-shadow: 1px 1px 0 var(--ink);
    font-family: var(--font-micro);
    font-size: 8px;
    letter-spacing: 0.02em;
    color: var(--ink);
    line-height: 1;
  }
</style>
