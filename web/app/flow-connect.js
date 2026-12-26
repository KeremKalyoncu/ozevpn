// "Why could it not connect": check the pieces one by one, then offer what can be tried.
import { el, button, dialog, taskArea, confirmBox, tr } from './ui.js';
import { view, call, set, togglePower, refresh } from './store.js';
import { diagnosis } from './logic.js';
import { emergencyReset } from './tab-log.js';

export function openDiagnosis() {
  const result = taskArea();
  const sheet = dialog('whyTitle', 'flow', result.node);

  const tryDpi = button('tryDpi', async () => {
    if (!await confirmBox({ title: tr('dpiConfirmTitle'), text: tr('dpiConfirmText'), action: tr('dpiConfirmOk') })) return;
    await set('mode', 'dpi');
    sheet.close();
    await togglePower();
  });
  const retry = button('retry', async () => {
    sheet.close();
    await togglePower();
  }, { className: 'primary' });
  const reset = button('emergencyReset', async () => {
    if (await emergencyReset()) sheet.close();
  });

  const check = () => result.run('whyWorking', async () => {
    await refresh();
    const status = view.reachable ? view.status : null;
    // Without a tunnel the probe goes over the plain line, so it shows whether the internet works.
    const targets = status ? (await call('probe')).targets : null;
    const found = diagnosis(status, targets);
    return [
      el('ul', { className: 'results' }, ...found.checks.map(([name, ok]) => el('li', { className: ok ? 'ok' : ok === false ? 'no' : 'down' },
        el('span', { className: 'grow', textContent: tr(`check_${name}`) }),
        el('span', { textContent: tr(ok ? 'checkOk' : ok === false ? 'checkBad' : 'checkUnknown') })))),
      el('p', {}, el('strong', { textContent: tr(`advice_${found.advice}`) })),
      status?.last_error ? el('details', {}, el('summary', { t: 'technical' }), el('p', { className: 'muted', textContent: status.last_error })) : null,
      el('div', { className: 'row end wrap' }, reset, view.config?.mode === 'dpi' ? null : tryDpi, retry),
    ];
  });

  sheet.open();
  check();
}
