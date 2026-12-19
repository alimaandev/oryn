import { Call, Events } from '@wailsio/runtime';
import type {
  AppDTO,
  Config,
  CustomShortcut,
  MediaStatus,
  Monitor,
  StatePayload,
  SysSnapshot
} from '../types';

const SERVICE = 'focusflow/internal/wailsapp.FocusService';

async function invoke<T>(method: string, ...args: unknown[]): Promise<T> {
  return Call.ByName(`${SERVICE}.${method}`, ...args) as Promise<T>;
}

class FocusStore {
  config = $state<Config | null>(null);
  pinned = $state<string[]>([]);
  shortcuts = $state<CustomShortcut[]>([]);
  monitors = $state<Monitor[]>([]);
  sysInfo = $state<SysSnapshot | null>(null);
  media = $state<MediaStatus | null>(null);
  /** Epoch ms when the media snapshot arrived, used to interpolate progress. */
  mediaAt = $state(0);
  startup = $state(false);
  dataPath = $state('');
  version = $state('0.1.0');
  apps = $state<AppDTO[]>([]);
  icons = $state<Record<string, string>>({});
  loading = $state(true);
  error = $state<string | null>(null);
  popupKind = $state<'launcher' | 'quick' | 'calendar'>('launcher');

  private cleanups: Array<() => void> = [];
  private saveTimer: ReturnType<typeof setTimeout> | undefined;
  private saveSeq = 0;

  async init() {
    try {
      this.loading = true;
      const state = await invoke<StatePayload>('GetState');
      this.config = state.config;
      this.pinned = Array.isArray(state.pinned) ? [...state.pinned] : [];
      this.shortcuts = state.shortcuts ?? [];
      this.monitors = state.monitors ?? [];
      this.sysInfo = state.sysInfo;
      if (state.media) {
        this.media = state.media;
        this.mediaAt = Date.now();
      }
      this.startup = state.startup;
      this.dataPath = state.dataPath;
      this.version = state.version;
      this.apps = await invoke<AppDTO[]>('SearchApps', '');
      this.error = null;
      // Re-sync native panel placement once the webview is fully alive.
      void invoke<void>('ApplyGeometry').catch(() => {});
    } catch (err) {
      this.error = err instanceof Error ? err.message : String(err);
    } finally {
      this.loading = false;
    }

    this.cleanups.push(
      Events.On('sysinfo:update', (ev: { data: SysSnapshot | SysSnapshot[] }) => {
        const d = Array.isArray(ev?.data) ? ev.data[0] : ev?.data;
        if (d) this.sysInfo = d;
      }),
      Events.On('media:update', (ev: { data: MediaStatus | MediaStatus[] }) => {
        const d = Array.isArray(ev?.data) ? ev.data[0] : ev?.data;
        if (d) {
          this.media = d;
          this.mediaAt = Date.now();
        }
      }),
      Events.On('config:changed', (ev: { data: Config | Config[] }) => {
        if (this.saveTimer !== undefined) return;
        const d = Array.isArray(ev?.data) ? ev.data[0] : ev?.data;
        if (d) this.config = d;
      }),
      Events.On('pinned:changed', (ev: { data: string[] | string[][] }) => {
        const d = Array.isArray(ev?.data) && Array.isArray(ev.data[0]) ? ev.data[0] : (ev?.data as string[]);
        if (Array.isArray(d)) this.pinned = d;
      }),
      Events.On('shortcuts:changed', (ev: { data: CustomShortcut[] | CustomShortcut[][] }) => {
        const d = Array.isArray(ev?.data) && Array.isArray(ev.data[0]) ? ev.data[0] : (ev?.data as CustomShortcut[]);
        if (d) this.shortcuts = d;
      }),
      Events.On('popup:open', (ev: { data: 'launcher' | 'quick' | 'calendar' | Array<'launcher' | 'quick' | 'calendar'> }) => {
        const d = Array.isArray(ev?.data) ? ev.data[0] : ev?.data;
        if (d) this.popupKind = d;
      })
    );
  }

  destroy() {
    for (const off of this.cleanups) off();
    this.cleanups = [];
  }

  async ensureIcon(id: string) {
    if (this.icons[id] !== undefined) return;
    this.icons[id] = '';
    const uri = await invoke<string>('GetAppIcon', id);
    if (uri) this.icons[id] = uri;
  }

  async saveConfig(next: Config) {
    if (this.saveTimer !== undefined) {
      clearTimeout(this.saveTimer);
      this.saveTimer = undefined;
    }
    const seq = ++this.saveSeq;
    this.config = next;
    const saved = await invoke<Config>('SaveConfig', next);
    if (seq === this.saveSeq) this.config = saved;
    return saved;
  }

  /** Optimistically apply a config change and persist it after a short pause. */
  saveConfigSoon(next: Config, delay = 140) {
    this.config = next;
    const seq = ++this.saveSeq;
    if (this.saveTimer !== undefined) clearTimeout(this.saveTimer);
    this.saveTimer = setTimeout(async () => {
      this.saveTimer = undefined;
      try {
        const saved = await invoke<Config>('SaveConfig', next);
        if (seq === this.saveSeq) this.config = saved;
      } catch (err) {
        this.error = err instanceof Error ? err.message : String(err);
      }
    }, delay);
  }

  async resetConfig() {
    this.config = await invoke<Config>('ResetConfig');
  }

  async setPinned(ids: string[]) {
    const next = Array.isArray(ids) ? [...ids] : [];
    const prev = this.pinned;
    this.pinned = next;
    try {
      const saved = await invoke<string[] | null>('SetPinned', next);
      this.pinned = Array.isArray(saved) ? saved : next;
    } catch (err) {
      this.pinned = prev;
      this.error = err instanceof Error ? err.message : String(err);
      throw err;
    }
  }

  async setShortcuts(items: CustomShortcut[]) {
    this.shortcuts = await invoke<CustomShortcut[]>('SetShortcuts', items);
    this.apps = await invoke<AppDTO[]>('SearchApps', '');
  }

  async searchApps(query: string): Promise<AppDTO[]> {
    return invoke<AppDTO[]>('SearchApps', query);
  }

  async refreshApps() {
    this.apps = await invoke<AppDTO[]>('SearchApps', '');
  }

  async launchApp(id: string) {
    await invoke<void>('LaunchApp', id);
  }

  async setVolume(level: number) {
    await invoke<void>('SetVolume', level);
  }

  async toggleMute() {
    await invoke<void>('ToggleMute');
  }

  async setBrightness(level: number) {
    await invoke<void>('SetBrightness', level);
  }

  async mediaAction(action: 'toggle' | 'next' | 'prev' | 'play' | 'pause') {
    await invoke<void>('MediaAction', action);
  }

  async switchWindow(dir: number) {
    await invoke<void>('SwitchWindow', dir);
  }

  async openSystemSettings(target: string) {
    await invoke<void>('OpenSystemSettings', target);
  }

  async powerAction(action: string) {
    await invoke<void>('PowerAction', action);
  }

  async setStartup(enabled: boolean) {
    await invoke<void>('SetStartup', enabled);
    this.startup = enabled;
  }

  async openDataFolder() {
    await invoke<void>('OpenDataFolder');
  }

  async openSettings() {
    await invoke<void>('OpenSettings');
  }

  async togglePopup(kind: 'launcher' | 'quick' | 'calendar') {
    this.popupKind = kind;
    await invoke<void>('TogglePopup', kind);
  }

  async hidePopup() {
    await invoke<void>('HidePopup');
  }

  async quit() {
    await invoke<void>('Quit');
  }
}

export const focusStore = new FocusStore();
