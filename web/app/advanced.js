// The advanced view: a tab list, one panel per subject. Only the open panel is updated.
import { $, el } from './ui.js';
import { connectionTab } from './tab-connection.js';
import { appsTab } from './tab-apps.js';
import { sitesTab } from './tab-sites.js';
import { networkTab } from './tab-network.js';
import { engineTab } from './tab-engine.js';
import { logTab } from './tab-log.js';

const TABS = [['connection', connectionTab], ['apps', appsTab], ['sites', sitesTab],
  ['network', networkTab], ['engine', engineTab], ['log', logTab]];

const panels = new Map();
let open = 'connection';

export function mountAdvanced() {
  const list = el('div', { role: 'tablist', className: 'tabs', label: 'view_advanced' });
  const tabs = TABS.map(([name, build]) => {
    const tab = el('button', { type: 'button', role: 'tab', id: `tab-${name}`, t: `tab_${name}`, 'aria-controls': `panel-${name}` });
    tab.onclick = () => select(name);
    const panel = el('div', { role: 'tabpanel', id: `panel-${name}`, 'aria-labelledby': tab.id });
    panels.set(name, { tab, panel, update: build(panel) });
    return tab;
  });
  list.append(...tabs);
  list.addEventListener('keydown', (e) => {
    const step = { ArrowRight: 1, ArrowLeft: -1, Home: -TABS.length, End: TABS.length }[e.key];
    if (!step) return;
    e.preventDefault();
    const at = TABS.findIndex(([name]) => name === open);
    const next = TABS[Math.min(TABS.length - 1, Math.max(0, at + step))][0];
    select(next);
    panels.get(next).tab.focus();
  });
  $('advanced').append(list, ...[...panels.values()].map((p) => p.panel));
  select(open);
}

export function select(name) {
  open = name;
  for (const [key, { tab, panel }] of panels) {
    tab.setAttribute('aria-selected', key === name);
    tab.tabIndex = key === name ? 0 : -1;
    panel.hidden = key !== name;
  }
  updateAdvanced();
}

export function updateAdvanced() {
  if (!$('advanced').hidden) panels.get(open)?.update();
}
