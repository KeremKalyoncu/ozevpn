// The settings sheet, opened over the current view from the gear.
import { dialog, el, button, selectRow, switchRow, tr, translate, setLanguage } from './ui.js';
import { view, set, changed } from './store.js';
import { THEMES, VIEWS, preferences, setView, setTheme } from './prefs.js';

export function openSettings() {
  const views = selectRow('viewMode', null, VIEWS.map((v) => [v, 'view_' + v]), (v) => setView(v));
  const lang = selectRow('languageLabel', null, [['tr', null, 'Türkçe'], ['en', null, 'English']], (value) => {
    setLanguage(value);
    translate();
    changed();
    set('language', value);
  });
  const theme = selectRow('themeLabel', null, THEMES.map((v) => [v, 'theme_' + v]), (v) => setTheme(v));
  const appNotify = switchRow('appNotifyTitle', 'appNotifyDesc', (on) => set('disable_app_notify', !on));
  const sheet = dialog('settings', 'sheet',
    el('h3', { t: 'appearance' }), views.node, lang.node, theme.node,
    el('h3', { t: 'notifications' }), appNotify.node);
  views.set(preferences.view);
  lang.set(view.config?.language === 'en' ? 'en' : 'tr');
  theme.set(preferences.theme);
  appNotify.set(!view.config?.disable_app_notify, !view.config);
  sheet.open();
  return sheet;
}
