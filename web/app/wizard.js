// First run: six steps, each can be skipped. Nothing is written until "Finish"; routes change only
// for the suggestions the user ticked.
import { el, button, dialog, toast, tr, badge, appName } from './ui.js';
import { view, call, post, save, fail, record, refresh, changed } from './store.js';
import { withRoutes, stateKind, laneOf } from './logic.js';
import { setPanelApps } from './simple.js';

const STEPS = ['welcome', 'permissions', 'apps', 'panel', 'routes', 'ready'];

const check = (label, checked) => {
  const input = el('input', { type: 'checkbox', checked });
  return { input, node: el('label', { className: 'pick' }, input, el('span', { className: 'grow' }, ...[label].flat())) };
};

export async function openWizard() {
  if (document.querySelector('dialog.wizard')) return;
  if (!view.services.length) view.services = (await call('services')).services;
  let found = [];
  let resident = true;
  try {
    found = (await call('apps/installed')).installed;
  } catch (err) {
    console.warn('apps', err.message);
  }
  try {
    const status = await call('install/status');
    // A first run suggests starting with Windows; a later one shows what is set.
    resident = view.config?.setup_completed ? status.resident_enabled : true;
  } catch (err) {
    console.warn('install', err.message);
  }

  let step = 0;
  let panel = null; // chosen apps; null until the panel step was passed
  const routes = {};
  let autostart = null;
  const body = el('div', { className: 'step' });
  const count = el('p', { className: 'muted' });
  const dots = el('ol', { className: 'dots', 'aria-hidden': 'true' }, ...STEPS.map(() => el('li')));

  const skipAll = button('wizardSkipAll', async () => {
    await save((config) => (config.setup_completed ? null : { ...config, setup_completed: true }));
    sheet.close();
  }, { className: 'quiet' });
  const back = button('back', () => show(step - 1));
  const skip = button('skipStep', () => {
    if (step === STEPS.length - 1) skipAll.click();
    else show(step + 1);
  });
  const next = button('next', () => advance(), { className: 'primary' });
  const sheet = dialog('wizardTitle', 'wizard', dots, count, body,
    el('div', { className: 'row wrap end' }, el('span', { className: 'grow' }, skipAll), back, skip, next));

  let read = () => {};
  const screens = {
    welcome: () => [el('img', { className: 'mascot', src: '/brand.png', alt: '', width: 96, height: 96 }), el('p', { t: 'welcomeText' }), el('p', { className: 'muted', t: 'welcomeNote' })],
    permissions: () => [el('dl', { className: 'reasons' }, ...['admin', 'tray', 'autostart', 'data'].flatMap((name) => [
      el('dt', { t: `perm_${name}` }), el('dd', { t: `perm_${name}Why` })]))],
    apps: () => {
      const names = view.services.filter((s) => found.includes(s.id)).map((s) => el('li', {}, badge(s.id, appName(s)), appName(s)));
      return [el('p', { t: names.length ? 'appsFound' : 'appsNone' }), el('ul', { className: 'found' }, ...names)];
    },
    panel: () => {
      const chosen = panel ?? (found.length ? found : ['discord', 'roblox', 'browsers']);
      const boxes = view.services.map((s) => ({ id: s.id, ...check([badge(s.id, appName(s)), appName(s)], chosen.includes(s.id)) }));
      read = () => { panel = boxes.filter((b) => b.input.checked).map((b) => b.id); };
      return [el('p', { t: 'panelText' }), el('div', { className: 'picks' }, ...boxes.map((b) => b.node))];
    },
    routes: () => {
      const offered = view.services.filter((s) => (panel ?? found).includes(s.id) && s.suggested
        && laneOf(view.config?.service_routes, s.id) === 'auto');
      const boxes = offered.map((s) => ({ service: s, ...check(tr('suggest', { app: appName(s), route: tr(s.suggested) }), !!routes[s.id]) }));
      read = () => {
        for (const { service, input } of boxes) {
          if (input.checked) routes[service.id] = service.suggested;
          else delete routes[service.id];
        }
      };
      return [el('p', { t: boxes.length ? 'routesText' : 'routesNone' }), el('div', { className: 'picks one' }, ...boxes.map((b) => b.node))];
    },
    ready: () => {
      const box = check([el('strong', { t: 'autostartTitle' }), el('small', { t: 'autostartDesc' })], autostart ?? resident);
      read = () => { autostart = box.input.checked; };
      return [el('p', { t: 'readyText' }), box.node];
    },
  };

  function show(index) {
    step = index;
    read = () => {};
    body.replaceChildren(...screens[STEPS[step]]());
    count.textContent = tr('stepCount', { n: step + 1, total: STEPS.length, name: tr(`step_${STEPS[step]}`) });
    [...dots.children].forEach((dot, i) => { dot.className = i < step ? 'done' : i === step ? 'now' : ''; });
    back.hidden = step === 0;
    const last = step === STEPS.length - 1;
    next.dataset.i18n = !last ? 'next' : stateKind(view.status) === 'off' ? 'finishConnect' : 'finish';
    next.textContent = tr(next.dataset.i18n);
    if (sheet.node.open) next.focus();
  }

  async function advance() {
    // The ticks of this step are kept; "skip" leaves them out.
    read();
    if (step < STEPS.length - 1) {
      show(step + 1);
      return;
    }
    next.disabled = true;
    const connect = stateKind(view.status) === 'off';
    try {
      if (panel) setPanelApps(panel);
      await save((config) => withRoutes(config, routes), { reload: true });
      const config = await call('config');
      // Mode and engine are sent as they are: the wizard does not change them.
      await post('install/setup', {
        install_style: autostart ? 'resident' : 'on_demand', mode: config.mode, engine_profile: config.engine_profile,
        connect_now: connect, require_admin: false,
      });
      view.config = await call('config');
      record(tr('wizardDone'));
      toast('ok', tr('wizardDone'));
      sheet.close();
      await refresh();
    } catch (err) {
      next.disabled = false;
      fail('actionFailed', err);
    }
    changed();
  }

  show(0);
  sheet.open();
  next.focus();
}
