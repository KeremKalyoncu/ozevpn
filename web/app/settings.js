// The settings sheet, opened over the current view from the gear.
import { dialog, el, button, selectRow, switchRow, confirmBox, toast, tr, translate, setLanguage } from './ui.js';
import { view, set, post, fail, changed } from './store.js';
import { openWizard } from './wizard.js';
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
