// "A site does not open": try it on every path, and measure which route suits an app.
import { el, button, dialog, taskArea, toast, tr, appName } from './ui.js';
import { view, call, post, record, refreshSlow } from './store.js';
import { cleanDomain, measuredRoute, stateKind } from './logic.js';

function pathList(report) {
  return el('ul', { className: 'results' }, ...report.paths.map((p) => {
    const state = p.reachable ? 'ok' : p.path_down ? 'down' : 'no';
    return el('li', { className: state },
      el('span', { className: 'grow', textContent: tr(p.path) }),
      el('span', { textContent: p.reachable ? tr('opensIn', { ms: p.latency_ms }) : tr(p.path_down ? 'pathDown' : 'noOpen') }));
  }));
}

// While disconnected the core can only try the direct line.
const offlineNote = () => (stateKind(view.status) === 'on' ? null : el('p', { className: 'muted', t: 'connectToCompare' }));

export function openRescue() {
  const input = el('input', { type: 'text', id: 'rescueDomain', hint: 'rescuePlaceholder', spellcheck: false, autocomplete: 'off', autofocus: true });
  const result = taskArea();
  const test = () => {
    const domain = cleanDomain(input.value);
    if (!domain) {
      result.node.replaceChildren(el('p', { className: 'error', t: 'badDomain' }));
      return;
    }
    result.run('rescueWorking', async () => {
      const report = await post('rescue', { domain, add_to_eu: false });
      const open = report.recommended !== 'none';
      const add = button('addToEurope', async () => {
        add.disabled = true;
        await result.run('addingSite', async () => {
          await call('rescue', { domain, add_to_eu: true });
          record(tr('siteAdded', { domain }));
          toast('ok', tr('siteAdded', { domain }));
          await refreshSlow();
          return el('p', { textContent: tr('siteAdded', { domain }) });
        });
      }, { className: 'primary' });
      const direct = report.recommended === 'direct';
      return [
        el('p', {}, el('strong', {
          textContent: !open ? tr('noPath', { domain }) : direct ? tr('opensDirect', { domain }) : tr('recommendPath', { route: tr(report.recommended) }),
        })),
        pathList(report), offlineNote(), direct ? null : el('div', { className: 'row end' }, add),
      ];
    });
  };
  input.onkeydown = (e) => { if (e.key === 'Enter') test(); };
  dialog('rescueTitle', 'flow',
    el('label', { t: 'rescueLabel', htmlFor: input.id }),
    el('div', { className: 'row' }, input, button('rescueTest', test, { className: 'primary' })),
    result.node).open();
}

// apply(id, route) is only called when the user presses the button.
export function openMeasure(service, apply) {
  const result = taskArea();
  const sheet = dialog('measureTitle', 'flow', el('p', { textContent: appName(service) }), result.node);
  sheet.open();
  result.run('rescueWorking', async () => {
    const report = await post('rescue', { domain: service.domains[0], add_to_eu: false });
    const route = measuredRoute(report, service.routes);
    return [
      el('p', {}, el('strong', { textContent: route ? tr('recommendPath', { route: tr(route) }) : tr('noPath', { domain: report.domain }) })),
      pathList(report), offlineNote(),
      route ? el('div', { className: 'row end' }, button('notNow', sheet.close),
        button('apply', () => { apply(service.id, route); sheet.close(); }, { className: 'primary' })) : null,
    ];
  });
}
