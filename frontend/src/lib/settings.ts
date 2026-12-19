import { focusStore } from './stores/focusStore.svelte';
import type { Config } from './types';

/** Clone the live config, apply a mutation, and persist (debounced by default). */
export function updateConfig(mutator: (draft: Config) => void, immediate = false) {
  const cur = focusStore.config;
  if (!cur) return;
  const copy: Config = JSON.parse(JSON.stringify(cur));
  mutator(copy);
  if (immediate) void focusStore.saveConfig(copy);
  else focusStore.saveConfigSoon(copy);
}

export interface ThemePresetDef {
  id: string;
  name: string;
  tagline: string;
  style: string;
  background: string;
  foreground: string;
  accent: string;
  opacity: number;
  frosted: boolean;
  radius: number;
  iconSize: number;
  fontSize: number;
  widgetSpacing: number;
  height: number;
}

/** Frontend presets mirror the backend's built-in IDs so saved configs stay valid. */
export const THEME_PRESETS: ThemePresetDef[] = [
  {
    id: 'pixel',
    name: 'Pixel Picnic',
    tagline: 'Cream, coral & chunky pixel glass',
    style: 'pixel',
    background: '#1B1420',
    foreground: '#FFF6E9',
    accent: '#FF6B57',
    opacity: 0.86,
    frosted: true,
    radius: 18,
    iconSize: 20,
    fontSize: 14,
    widgetSpacing: 8,
    height: 38
  },
  {
    id: 'macos',
    name: 'Translucent',
    tagline: 'Frosted glass, airy spacing',
    style: 'macos',
    background: '#1B1C23',
    foreground: '#F5F5F7',
    accent: '#0A84FF',
    opacity: 0.72,
    frosted: true,
    radius: 20,
    iconSize: 18,
    fontSize: 13,
    widgetSpacing: 8,
    height: 38
  },
  {
    id: 'linux',
    name: 'Minimal',
    tagline: 'Crisp, compact KDE-style bar',
    style: 'linux',
    background: '#0E0F11',
    foreground: '#FAFAFA',
    accent: '#3DAEE9',
    opacity: 0.94,
    frosted: false,
    radius: 8,
    iconSize: 16,
    fontSize: 12,
    widgetSpacing: 5,
    height: 34
  },
  {
    id: 'dark',
    name: 'Solid Dark',
    tagline: 'Deep graphite, high contrast',
    style: 'dark',
    background: '#111318',
    foreground: '#F3F4F6',
    accent: '#3B82F6',
    opacity: 1,
    frosted: false,
    radius: 14,
    iconSize: 18,
    fontSize: 13,
    widgetSpacing: 8,
    height: 38
  },
  {
    id: 'light',
    name: 'Solid Light',
    tagline: 'Soft porcelain, crisp ink',
    style: 'light',
    background: '#F2F3F6',
    foreground: '#14161B',
    accent: '#2563EB',
    opacity: 1,
    frosted: false,
    radius: 16,
    iconSize: 18,
    fontSize: 13,
    widgetSpacing: 8,
    height: 38
  }
];

export function applyPreset(id: string) {
  const p = THEME_PRESETS.find((x) => x.id === id);
  if (!p) return;
  updateConfig((c) => {
    const a = c.appearance;
    a.theme = p.id;
    a.background = p.background;
    a.foreground = p.foreground;
    a.accent = p.accent;
    a.opacity = p.opacity;
    a.frosted = p.frosted;
    a.radius = p.radius;
    a.iconSize = p.iconSize;
    a.fontSize = p.fontSize;
    a.widgetSpacing = p.widgetSpacing;
    c.panel.height = p.height;
  });
}

export const ACCENT_SWATCHES: string[] = [
  '#FF6B57',
  '#FFD166',
  '#7BD8A8',
  '#7CC6F2',
  '#C7A6F5',
  '#FF9FB2',
  '#FF9F43',
  '#F45B8A',
  '#4ECDC4',
  '#FFE9A8'
];

export interface WidgetMeta {
  label: string;
  description: string;
  icon: string;
}

export const WIDGET_META: Record<string, WidgetMeta> = {
  launcher: { label: 'App Launcher', description: 'Brand button that opens the application launcher', icon: 'flower' },
  'pinned-apps': { label: 'Pinned Apps', description: 'Quick-launch tiles for pinned applications', icon: 'launcher' },
  workspaces: { label: 'Workspaces', description: 'Cycle open windows with the arrows; center opens Task View', icon: 'desktop' },
  media: { label: 'Now Playing', description: 'Current song or video with play, pause and skip controls', icon: 'music' },
  indicators: { label: 'Quick Status', description: 'Wi-Fi, volume and battery cluster with Control Center', icon: 'wifi' },
  clock: { label: 'Clock', description: 'Pixel clock, date and calendar popup', icon: 'calendar' },
  battery: { label: 'Battery', description: 'Standalone battery indicator', icon: 'battery' },
  wifi: { label: 'Wi-Fi', description: 'Standalone wireless status indicator', icon: 'wifi' },
  volume: { label: 'Volume', description: 'Standalone master volume indicator', icon: 'volume' },
  cpu: { label: 'CPU Usage', description: 'Live processor utilisation', icon: 'cpu' },
  memory: { label: 'Memory', description: 'Live physical memory usage', icon: 'ram' },
  network: { label: 'Network Speed', description: 'Live download throughput', icon: 'sparkle' },
  label: { label: 'Text Label', description: 'A short custom label or monogram', icon: 'shortcut' },
  separator: { label: 'Separator', description: 'Thin divider between widget groups', icon: 'sliders' },
  spacer: { label: 'Spacer', description: 'Fixed empty gap between widgets', icon: 'sliders' }
};

export function widgetMeta(type: string): WidgetMeta {
  return WIDGET_META[type] ?? { label: type, description: 'Panel widget', icon: 'sparkle' };
}
