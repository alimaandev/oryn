<script lang="ts">
  import PixelIcon from '../icons/PixelIcon.svelte';

  function startOfMonth(d: Date): Date {
    return new Date(d.getFullYear(), d.getMonth(), 1);
  }

  function isoWeek(date: Date): number {
    const d = new Date(Date.UTC(date.getFullYear(), date.getMonth(), date.getDate()));
    const dayNum = d.getUTCDay() || 7;
    d.setUTCDate(d.getUTCDate() + 4 - dayNum);
    const yearStart = new Date(Date.UTC(d.getUTCFullYear(), 0, 1));
    return Math.ceil(((d.getTime() - yearStart.getTime()) / 86400000 + 1) / 7);
  }

  let now = $state(new Date());
  let calDate = $state(startOfMonth(new Date()));

  $effect(() => {
    const id = setInterval(() => (now = new Date()), 30000);
    return () => clearInterval(id);
  });

  const monthTitle = $derived(
    calDate.toLocaleDateString('en-US', { month: 'long', year: 'numeric' })
  );

  const cells = $derived.by(() => {
    const y = calDate.getFullYear();
    const m = calDate.getMonth();
    const offset = (new Date(y, m, 1).getDay() + 6) % 7;
    const daysInMonth = new Date(y, m + 1, 0).getDate();
    const today = new Date();
    const isCurrentMonth =
      today.getFullYear() === y && today.getMonth() === m;
    const out: Array<{ day: number | null; isToday: boolean; weekend: boolean }> = [];
    for (let i = 0; i < offset; i++) out.push({ day: null, isToday: false, weekend: false });
    for (let d = 1; d <= daysInMonth; d++) {
      const col = (offset + d - 1) % 7;
      out.push({
        day: d,
        isToday: isCurrentMonth && d === today.getDate(),
        weekend: col >= 5
      });
    }
    const total = offset + daysInMonth;
    const target = total <= 35 ? 35 : 42;
    while (out.length < target) out.push({ day: null, isToday: false, weekend: false });
    return out;
  });

  const rows = $derived(Math.max(5, cells.length / 7));
  const todayWeekday = $derived(now.toLocaleDateString('en-US', { weekday: 'long' }));
  const todayFull = $derived(
    now.toLocaleDateString('en-US', { month: 'long', day: 'numeric', year: 'numeric' })
  );
  const todayMonth = $derived(now.toLocaleDateString('en-US', { month: 'short' }).toUpperCase());
  const weekNo = $derived(isoWeek(now));
  const isViewingToday = $derived(
    calDate.getFullYear() === now.getFullYear() && calDate.getMonth() === now.getMonth()
  );

  function shiftMonth(delta: number) {
    calDate = new Date(calDate.getFullYear(), calDate.getMonth() + delta, 1);
  }

  function goToday() {
    now = new Date();
    calDate = startOfMonth(now);
  }
</script>

<div class="calendar">
  <div class="today-card">
    <div class="today-copy">
      <span class="eyebrow today-kicker">Today · Week {weekNo}</span>
      <span class="today-weekday font-display">{todayWeekday}</span>
      <span class="today-date">{todayFull}</span>
    </div>
    <div class="tear-off" aria-hidden="true">
      <span class="tear-month">{todayMonth}</span>
      <span class="tear-num font-display">{now.getDate()}</span>
    </div>
  </div>

  <div class="cal-nav">
    <div class="month-title font-display">{monthTitle}</div>
    <div class="nav-btns">
      <button
        type="button"
        class="px-btn icon sm"
        aria-label="Previous month"
        onclick={() => shiftMonth(-1)}
      >
        <PixelIcon name="chevron-left" size={10} />
      </button>
      <button
        type="button"
        class="px-btn sm today-btn"
        class:is-today={isViewingToday}
        onclick={goToday}
      >
        Today
      </button>
      <button
        type="button"
        class="px-btn icon sm"
        aria-label="Next month"
        onclick={() => shiftMonth(1)}
      >
        <PixelIcon name="chevron-right" size={10} />
      </button>
    </div>
  </div>

  <div class="weekdays" aria-hidden="true">
    {#each ['Mo', 'Tu', 'We', 'Th', 'Fr', 'Sa', 'Su'] as day, i (day)}
      <span class:weekend={i >= 5}>{day}</span>
    {/each}
  </div>

  <div class="days" style={`grid-template-rows: repeat(${rows}, minmax(0, 1fr))`}>
    {#each cells as cell, i (i)}
      <div
        class="day"
        class:blank={cell.day === null}
        class:weekend={cell.weekend && cell.day !== null}
        class:today={cell.isToday}
        aria-current={cell.isToday ? 'date' : undefined}
      >
        {cell.day ?? ''}
      </div>
    {/each}
  </div>

  <footer class="cal-foot">
    <span class="micro foot-note">Monday-first weeks · local time</span>
    <button
      type="button"
      class="px-btn ghost sm jump-btn"
      disabled={isViewingToday}
      onclick={goToday}
    >
      Jump to today
    </button>
  </footer>
</div>

<style>
  .calendar {
    flex: 1;
    min-height: 0;
    display: flex;
    flex-direction: column;
    padding: 0 16px 10px;
    gap: 8px;
  }
  .today-card {
    position: relative;
    flex-shrink: 0;
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
    min-height: 76px;
    padding: 10px 12px 10px 15px;
    background: var(--ink);
    color: var(--paper);
    border: 2px solid var(--ink);
    border-radius: 13px;
    box-shadow: var(--hard-sm);
  }
  .today-copy {
    display: flex;
    flex-direction: column;
    gap: 2px;
    min-width: 0;
  }
  .today-kicker {
    color: var(--butter);
  }
  .today-weekday {
    font-size: 36px;
    line-height: 0.86;
    color: var(--paper);
  }
  .today-date {
    font-size: 13.5px;
    color: rgba(251, 243, 230, 0.64);
    font-weight: 500;
    margin-top: 1px;
  }
  .tear-off {
    position: relative;
    flex-shrink: 0;
    width: 64px;
    height: 62px;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: 0;
    background: var(--coral);
    color: var(--ink);
    border: 2px solid var(--ink);
    border-radius: 9px;
    box-shadow: 2px 2px 0 rgba(251, 243, 230, 0.3);
    transform: rotate(2.5deg);
  }
  .tear-off::before {
    content: '';
    position: absolute;
    top: -7px;
    left: 50%;
    width: 30px;
    height: 9px;
    transform: translateX(-50%) rotate(-4deg);
    background: rgba(255, 209, 102, 0.9);
    border: 1.5px solid var(--ink);
  }
  .tear-month {
    font-family: var(--font-micro);
    font-size: 7px;
    letter-spacing: 0.14em;
    line-height: 1;
  }
  .tear-num {
    font-size: 40px;
    line-height: 0.8;
    padding-top: 4px;
  }
  .cal-nav {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
    flex-shrink: 0;
    padding-top: 2px;
  }
  .month-title {
    font-size: 27px;
    line-height: 1;
    white-space: nowrap;
    color: var(--ink);
  }
  .nav-btns {
    display: flex;
    align-items: center;
    gap: 5px;
  }
  .nav-btns .icon {
    width: 30px;
    height: 30px;
    padding: 0;
  }
  .today-btn {
    padding: 5px 9px;
    font-size: 12.5px;
  }
  .today-btn.is-today {
    background: var(--butter);
  }
  .weekdays {
    display: grid;
    grid-template-columns: repeat(7, 1fr);
    gap: 4px;
    flex-shrink: 0;
    padding: 0 1px;
  }
  .weekdays span {
    font-family: var(--font-micro);
    font-size: 8px;
    letter-spacing: 0.06em;
    text-align: center;
    color: var(--ink-soft);
    text-transform: uppercase;
  }
  .weekdays span.weekend {
    color: var(--coral);
  }
  .days {
    flex: 1;
    min-height: 0;
    display: grid;
    grid-template-columns: repeat(7, 1fr);
    gap: 4px;
  }
  .day {
    position: relative;
    display: flex;
    align-items: center;
    justify-content: center;
    min-height: 29px;
    border: 2px solid transparent;
    border-radius: 8px;
    font-family: var(--font-body);
    font-weight: 600;
    font-size: 14px;
    color: var(--ink);
    line-height: 1;
  }
  .day:not(.blank):hover {
    background: var(--paper-2);
    border-color: var(--ink-faint);
  }
  .day.weekend {
    color: var(--ink-soft);
  }
  .day.blank {
    pointer-events: none;
  }
  .day.today {
    background: var(--coral);
    border-color: var(--ink);
    color: var(--ink);
    font-weight: 700;
    box-shadow: 2px 2px 0 var(--ink);
    transform: translate(-1px, -1px);
    z-index: 1;
  }
  .cal-foot {
    flex-shrink: 0;
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
    padding-top: 2px;
    border-top: 2px dashed var(--ink-faint);
    margin-top: 1px;
  }
  .foot-note {
    font-size: 6.5px;
    text-transform: uppercase;
    letter-spacing: 0.07em;
    color: var(--ink-soft);
  }
  .jump-btn {
    font-size: 11px;
    padding: 4px 7px;
  }
</style>
