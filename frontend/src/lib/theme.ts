import type { Config } from './types';

export function hexToRgb(hex: string): [number, number, number] {
  let h = (hex || '').trim().replace('#', '');
  if (h.length === 3) h = h.split('').map((c) => c + c).join('');
  if (!/^[0-9a-fA-F]{6}$/.test(h)) return [27, 20, 32];
  return [parseInt(h.slice(0, 2), 16), parseInt(h.slice(2, 4), 16), parseInt(h.slice(4, 6), 16)];
}

export function rgba(hex: string, alpha: number): string {
  const [r, g, b] = hexToRgb(hex);
  return `rgba(${r}, ${g}, ${b}, ${alpha})`;
}

export function luminance(hex: string): number {
  const [r, g, b] = hexToRgb(hex);
  return (0.2126 * r + 0.7152 * g + 0.0722 * b) / 255;
}

export function isLight(hex: string): boolean {
  return luminance(hex) > 0.58;
}

/** Push the saved appearance into CSS custom properties. */
export function applyTheme(cfg: Config | null | undefined) {
  const el = document.documentElement;
  if (!cfg) return;
  const a = cfg.appearance;
  const bg = a.background || '#1B1420';
  const fg = a.foreground || '#FFF6E9';
  const accent = a.accent || '#FF6B57';
  const [br, bgc, bb] = hexToRgb(bg);
  const [fr, fgc, fb] = hexToRgb(fg);
  const [ar, ag, ab] = hexToRgb(accent);

  el.style.setProperty('--panel-bg', bg);
  el.style.setProperty('--panel-bg-rgb', `${br}, ${bgc}, ${bb}`);
  el.style.setProperty('--panel-fg', fg);
  el.style.setProperty('--panel-fg-rgb', `${fr}, ${fgc}, ${fb}`);
  el.style.setProperty('--panel-accent', accent);
  el.style.setProperty('--panel-accent-rgb', `${ar}, ${ag}, ${ab}`);
  el.style.setProperty('--accent', accent);
  el.style.setProperty('--accent-rgb', `${ar}, ${ag}, ${ab}`);
  el.style.setProperty('--panel-opacity', String(Math.min(1, Math.max(0.25, a.opacity || 0.86))));
  el.style.setProperty('--radius', `${Math.min(32, Math.max(0, a.radius ?? 18))}px`);
  el.style.setProperty(
    '--panel-height',
    `${Math.min(68, Math.max(30, cfg.panel?.height ?? 38))}px`
  );
  el.style.setProperty('--icon-size', `${Math.min(30, Math.max(12, a.iconSize ?? 20))}px`);
  el.style.setProperty('--panel-font-size', `${Math.min(20, Math.max(10, a.fontSize ?? 14))}px`);
  el.style.setProperty('--widget-gap', `${Math.min(20, Math.max(2, a.widgetSpacing ?? 8))}px`);
  el.style.setProperty('--panel-on-accent', isLight(accent) ? '#1B1420' : '#FFF6E9');
  el.style.setProperty('--panel-fg-soft', rgba(fg, 0.64));
  el.style.setProperty('--panel-fg-faint', rgba(fg, 0.14));
  el.style.setProperty('--panel-border', rgba(fg, 0.2));
  if (a.fontFamily === 'system' || a.fontFamily === 'jakarta') {
    el.style.setProperty('--font-display', '"Segoe UI", system-ui, sans-serif');
    el.style.setProperty('--font-body', '"Segoe UI", system-ui, sans-serif');
    el.style.setProperty('--font-micro', '"Segoe UI", system-ui, sans-serif');
  } else {
    el.style.setProperty('--font-display', "'Jersey 10', 'Pixelify Sans', ui-monospace, monospace");
    el.style.setProperty('--font-body', "'Pixelify Sans', 'Segoe UI', sans-serif");
    el.style.setProperty('--font-micro', "'Silkscreen', 'Pixelify Sans', ui-monospace, monospace");
  }
  document.body.dataset.motion = cfg.general?.animations === false ? 'off' : 'on';
}
