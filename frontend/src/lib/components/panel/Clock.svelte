<script lang="ts">
  import { focusStore } from '../../stores/focusStore.svelte';

  interface Props {
    format?: string;
    showDate?: boolean;
  }

  let { format = '24', showDate = true }: Props = $props();
  let now = $state(new Date());

  $effect(() => {
    const id = setInterval(() => {
      now = new Date();
    }, 1000);
    return () => clearInterval(id);
  });

  const timeStr = $derived.by(() => {
    const h24 = now.getHours();
    const m = String(now.getMinutes()).padStart(2, '0');
    if (format === '12') {
      const ampm = h24 >= 12 ? 'PM' : 'AM';
      const h12 = h24 % 12 || 12;
      return `${h12}:${m}`;
    }
    return `${String(h24).padStart(2, '0')}:${m}`;
  });

  const ampm = $derived(now.getHours() >= 12 ? 'PM' : 'AM');
  const weekday = $derived(now.toLocaleDateString('en-US', { weekday: 'short' }).toUpperCase());
  const monthDay = $derived(now.toLocaleDateString('en-US', { month: 'short', day: 'numeric' }));
</script>

<button
  type="button"
  class="clock"
  onclick={() => focusStore.togglePopup('calendar')}
  title="Open Calendar"
>
  {#if showDate}
    <span class="date">
      <span class="dow">{weekday}</span>
      <span class="md">{monthDay}</span>
    </span>
  {/if}
  <span class="time">{timeStr}{#if format === '12'}<span class="ampm">{ampm}</span>{/if}</span>
</button>

<style>
  .clock {
    display: inline-flex;
    align-items: center;
    gap: 8px;
    height: clamp(28px, calc(var(--panel-height, 38px) - 8px), 38px);
    padding: 0 9px 0 7px;
    border: 2px solid transparent;
    border-radius: 10px;
    background: transparent;
    color: var(--panel-fg);
    cursor: pointer;
    flex-shrink: 0;
    transition: background 0.14s ease, border-color 0.14s ease;
  }
  .clock:hover {
    background: rgba(var(--panel-fg-rgb), 0.1);
    border-color: var(--panel-fg-faint);
  }
  .date {
    display: flex;
    flex-direction: column;
    align-items: flex-end;
    line-height: 1.05;
    gap: 2px;
  }
  .dow {
    font-family: var(--font-micro);
    font-size: 7.5px;
    font-weight: 700;
    letter-spacing: 0.14em;
    color: var(--panel-accent);
  }
  .md {
    font-family: var(--font-body);
    font-size: calc(var(--panel-font-size) - 1px);
    font-weight: 600;
    color: var(--panel-fg-soft);
    white-space: nowrap;
  }
  .time {
    font-family: var(--font-display);
    font-size: clamp(
      20px,
      min(calc(var(--panel-font-size) + 13px), calc(var(--panel-height, 38px) * 0.58)),
      31px
    );
    line-height: 1;
    letter-spacing: 0.03em;
    padding-top: 2px;
    text-shadow: 0 1px 0 rgba(0, 0, 0, 0.3);
    white-space: nowrap;
  }
  .ampm {
    font-family: var(--font-micro);
    font-size: 8px;
    letter-spacing: 0.06em;
    margin-left: 3px;
    color: var(--panel-fg-soft);
    vertical-align: middle;
  }
</style>
