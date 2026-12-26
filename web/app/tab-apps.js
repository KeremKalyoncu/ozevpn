// Advanced > Apps: every app of the catalog with its route.
import { el, card, tr, language } from './ui.js';
import { view, save } from './store.js';
import { laneOf, canUse, withRoutes, LANES } from './logic.js';

export function appsTab(panel) {
  const list = el('div');
  panel.append(card('appsTitle', el('p', { className: 'muted', t: 'appsDesc' }), list));
  let built = '';
  let rows = [];
  return () => {
    const key = language() + view.services.map((s) => s.id).join();
    if (key !== built) {
      built = key;
      rows = view.services.map((service) => {
        const select = el('select', { id: `route-${service.id}` },
          ...LANES.filter((lane) => canUse(service, lane)).map((lane) => el('option', {
            value: lane, textContent: tr(lane) + (service.suggested === lane ? ` (${tr('suggested')})` : ''),
          })));
        select.onchange = () => save((config) => withRoutes(config, { [service.id]: select.value }), { reload: true });
        const dot = el('span', { className: 'dot', title: tr('running') });
        const node = el('div', { className: 'field' },
          el('div', { className: 'grow' },
            el('label', { htmlFor: select.id }, service.name),
            service.blocked_in?.includes('TR') ? el('span', { className: 'tag', textContent: tr('blocked') }) : null),
          dot, select);
        return { service, node, select, dot };
      });
      list.replaceChildren(...rows.map((r) => r.node));
    }
    for (const { service, select, dot } of rows) {
      if (document.activeElement !== select) select.value = laneOf(view.config?.service_routes, service.id);
      select.disabled = !view.config;
      dot.hidden = !view.running.includes(service.id);
    }
  };
}
