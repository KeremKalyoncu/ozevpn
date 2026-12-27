// The settings sheet, opened over the current view from the gear.
import { dialog, el, button, icon, segmentedRow, switchRow, confirmBox, toast, tr, translate, setLanguage } from './ui.js';
import { view, set, post, fail, changed } from './store.js';
import { openWizard } from './wizard.js';
import { THEMES, VIEWS, preferences, setView, setTheme } from './prefs.js';

const ICONS = {
  view: 'M3 5h18v14H3zM9 5v14',
  lang: 'M12 3a9 9 0 100 18 9 9 0 000-18zM3 12h18M12 3c3 3 3 15 0 18M12 3c-3 3-3 15 0 18',
  theme: 'M20 14.5A8 8 0 019.5 4a8 8 0 1010.5 10.5z',
  app: 'M6 16v-5a6 6 0 0112 0v5l1.5 2h-15zM10 20.5h4',
  sound: 'M4 9h4l5-4v14l-5-4H4zM16.5 9a4 4 0 010 6',
  full: 'M4 9V4h5M15 4h5v5M20 15v5h-5M9 20H4v-5',
};

export function openSettings() {
  const views = segmentedRow('viewMode', VIEWS.map((v) => [v, 'view_' + v]), (v) => setView(v));
  const lang = segmentedRow('languageLabel', [['tr', null, 'Türkçe'], ['en', null, 'English']], (value) => {
    setLanguage(value);
    translate();
    changed();
    set('language', value);
  });
  const theme = segmentedRow('themeLabel', THEMES.map((v) => [v, 'theme_' + v]), (v) => setTheme(v));
  const appNotify = switchRow('appNotifyTitle', 'appNotifyDesc', (on) => set('disable_app_notify', !on));
  const sound = switchRow('soundTitle', 'soundDesc', (on) => set('notify_sound', on));
  const mute = switchRow('muteFullTitle', 'muteFullDesc', (on) => set('notify_mute_fullscreen', on));
  const quit = button('quitApp', async () => {
    if (!await confirmBox({ title: tr('quitTitle'), text: tr('quitText'), action: tr('quitAction'), danger: true })) return;
    try {
      await post('shutdown');
      sheet.close();
      toast('warn', tr('quitDone'));
    } catch (err) {
      fail('actionFailed', err);
    }
  });
  const wizard = button('wizardOpen', () => {
    sheet.close();
    openWizard().catch((err) => fail('actionFailed', err));
  });
  for (const [row, name] of [[views, 'view'], [lang, 'lang'], [theme, 'theme'], [appNotify, 'app'], [sound, 'sound'], [mute, 'full']]) {
    row.node.prepend(icon(ICONS[name]));
  }
  const sheet = dialog('settings', 'sheet',
    el('h3', { t: 'appearance' }), views.node, lang.node, theme.node,
    el('h3', { t: 'notifications' }), appNotify.node, sound.node, mute.node,
    el('h3', { t: 'appTitle' }), el('div', { className: 'row end wrap' }, wizard, quit));
  views.set(preferences.view);
  lang.set(view.config?.language === 'en' ? 'en' : 'tr');
  theme.set(preferences.theme);
  appNotify.set(!view.config?.disable_app_notify, !view.config);
  sound.set(view.config?.notify_sound, !view.config);
  mute.set(view.config?.notify_mute_fullscreen, !view.config);
  sheet.open();
  return sheet;
}
