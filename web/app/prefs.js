// Choices that belong to this window only, not to the core's configuration.
export const VIEWS = ['simple', 'advanced'];
export const THEMES = ['system', 'dark', 'light'];

const read = (key, allowed) => {
  const value = localStorage.getItem(key);
  return allowed.includes(value) ? value : allowed[0];
};

export const preferences = {
  view: read('ozevpn_ui_view', VIEWS),
  theme: read('ozevpn_ui_theme', THEMES),
};

let onView = () => {};
export function setView(view) {
  preferences.view = view;
  localStorage.setItem('ozevpn_ui_view', view);
  onView(view);
}
export function watchView(listener) {
  onView = listener;
  listener(preferences.view);
}

export function setTheme(theme) {
  preferences.theme = theme;
  localStorage.setItem('ozevpn_ui_theme', theme);
  applyTheme();
}
export function applyTheme() {
  if (preferences.theme === 'system') delete document.documentElement.dataset.theme;
  else document.documentElement.dataset.theme = preferences.theme;
}
