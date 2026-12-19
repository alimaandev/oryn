export interface WidgetConfig {
  id: string;
  type: string;
  align: 'left' | 'center' | 'right';
  order: number;
  size: string;
  visible: boolean;
  config?: Record<string, string>;
}

export interface PanelConfig {
  monitor: string;
  edge: 'top' | 'bottom';
  floating: boolean;
  widthPercent: number;
  height: number;
  floatMargin: number;
  autoHide: boolean;
  autoHideDelayMs: number;
  reserveSpace: boolean;
  alwaysOnTop: boolean;
}

export interface AppearanceConfig {
  theme: string;
  accent: string;
  background: string;
  foreground: string;
  opacity: number;
  frosted: boolean;
  radius: number;
  iconSize: number;
  fontSize: number;
  fontFamily: string;
  widgetSpacing: number;
}

export interface GeneralConfig {
  confirmPower: boolean;
  animations: boolean;
  includeSystemApps: boolean;
}

export interface Config {
  general: GeneralConfig;
  panel: PanelConfig;
  appearance: AppearanceConfig;
  widgets: WidgetConfig[];
}

export interface CustomShortcut {
  id: string;
  name: string;
  target: string;
  args?: string;
  icon?: string;
}

export interface Monitor {
  device: string;
  name: string;
  x: number;
  y: number;
  width: number;
  height: number;
  scale: number;
  primary: boolean;
}

export interface SysSnapshot {
  cpuPercent: number;
  ramPercent: number;
  batteryPercent: number;
  batteryPresent: boolean;
  batteryCharging: boolean;
  wifiConnected: boolean;
  wifiSSID: string;
  volumePercent: number;
  volumeMuted: boolean;
  brightness: number;
  brightnessSupported: boolean;
  netDownKBps: number;
  netUpKBps: number;
}

export interface MediaStatus {
  supported: boolean;
  available: boolean;
  playing: boolean;
  title: string;
  artist: string;
  album: string;
  sourceApp: string;
  sourceAppName: string;
  canPlay: boolean;
  canPause: boolean;
  canNext: boolean;
  canPrev: boolean;
  canToggle: boolean;
  positionSeconds: number;
  durationSeconds: number;
  error?: string;
}

export interface AppDTO {
  id: string;
  name: string;
  source: string;
  command: string;
}

export interface StatePayload {
  config: Config;
  pinned: string[];
  shortcuts: CustomShortcut[];
  monitors: Monitor[];
  sysInfo: SysSnapshot;
  media: MediaStatus;
  startup: boolean;
  dataPath: string;
  version: string;
}
