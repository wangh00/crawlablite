import {computed, ref, readonly} from 'vue';

export type UiTheme = 'light' | 'dark';
export const THEME_KEY = 'crawlablite.ui.theme';
const normalize = (value: unknown): UiTheme => value === 'dark' ? 'dark' : 'light';
const theme = ref<UiTheme>(typeof document === 'undefined' ? 'light' : normalize(document.documentElement.dataset.theme));
let stopSync: (() => void) | undefined;

const applyTheme = (value: UiTheme) => {
  theme.value = value;
  if (typeof document !== 'undefined') {
    document.documentElement.dataset.theme = value;
    document.documentElement.style.colorScheme = value;
  }
};

export function initTheme() {
  try { applyTheme(normalize(localStorage.getItem(THEME_KEY))); }
  catch { applyTheme(theme.value); }
}

export function setTheme(value: UiTheme) {
  const next = normalize(value);
  applyTheme(next);
  // Storage can be unavailable (private mode/quota); switching must still work.
  try { localStorage.setItem(THEME_KEY, next); } catch {}
}

export function startThemeSync() {
  stopSync?.();
  const onStorage = (event: StorageEvent) => {
    if ((event.key === THEME_KEY || event.key === null) && (!event.storageArea || event.storageArea === localStorage)) {
      applyTheme(normalize(event.newValue));
    }
  };
  window.addEventListener('storage', onStorage);
  const stop = () => window.removeEventListener('storage', onStorage);
  stopSync = stop;
  return stop;
}

export function useTheme() {
  return {theme: readonly(theme), isDark: computed(() => theme.value === 'dark'),
    toggleTheme: () => setTheme(theme.value === 'dark' ? 'light' : 'dark')};
}
