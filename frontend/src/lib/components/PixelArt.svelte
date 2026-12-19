<script lang="ts">
  import type { PixelArt } from '../pixelArt';

  interface Props {
    art: PixelArt;
    /** CSS width; omit to fill the container. */
    width?: string;
    class?: string;
  }

  let { art, width, class: className = '' }: Props = $props();

  const cols = $derived(art.rows[0]?.length ?? 0);
  const rowCount = $derived(art.rows.length);

  interface Rect {
    x: number;
    y: number;
    w: number;
    fill: string;
  }

  const rects = $derived.by(() => {
    const out: Rect[] = [];
    for (let y = 0; y < art.rows.length; y++) {
      const row = art.rows[y];
      let x = 0;
      while (x < row.length) {
        const ch = row[x];
        const fill = art.palette[ch];
        if (!fill) {
          x++;
          continue;
        }
        let run = 1;
        while (x + run < row.length && row[x + run] === ch) run++;
        out.push({ x, y, w: run, fill });
        x += run;
      }
    }
    return out;
  });
</script>

<svg
  class="pixel-art {className}"
  viewBox="0 0 {cols} {rowCount}"
  style={width ? `width:${width}` : 'width:100%'}
  preserveAspectRatio="xMidYMid meet"
  shape-rendering="crispEdges"
  aria-hidden="true"
>
  {#each rects as r}
    <rect x={r.x} y={r.y} width={r.w} height="1" fill={r.fill} />
  {/each}
</svg>

<style>
  .pixel-art {
    display: block;
    height: auto;
    image-rendering: pixelated;
  }
</style>
