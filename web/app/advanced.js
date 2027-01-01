// The advanced view: a tab list, one panel per subject. Only the open panel is updated.
import { $, el, icon } from './ui.js';
import { connectionTab } from './tab-connection.js';
import { appsTab } from './tab-apps.js';
import { sitesTab } from './tab-sites.js';
import { networkTab } from './tab-network.js';
import { engineTab } from './tab-engine.js';
import { logTab } from './tab-log.js';

const TABS = [
  ['connection', connectionTab, 'M5 12.5a10 10 0 0114 0M8.5 16a5 5 0 017 0M2 9a15 15 0 0120 0M12 19.5h.01'],
  ['apps', appsTab, 'M4 4h6v6H4zM14 4h6v6h-6zM4 14h6v6H4zM14 14h6v6h-6z'],
  ['sites', sitesTab, 'M12 3a9 9 0 100 18 9 9 0 000-18zM3 12h18M12 3c3 3 3 15 0 18M12 3c-3 3-3 15 0 18'],
  ['network', networkTab, 'M12 3l8 3v6c0 5-3.5 8-8 9-4.5-1-8-4-8-9V6z'],
  ['engine', engineTab, 'M4 13h16v7H4zM7.5 16.5h.01M11.5 16.5h.01M12 13V9M8 6.5a6 6 0 018 0'],
  ['log', logTab, 'M5 6h14M5 12h14M5 18h9'],
];

const panels = new Map();
let open = 'connection';

export function mountAdvanced() {
  const list = el('div', { role: 'tablist', className: 'tabs', label: 'view_advanced' });
  // The menu stands at the side of a wide window and lies above the panel in a narrow one.
  const narrow = matchMedia('(max-width: 600px)');
  const orient = () => list.setAttribute('aria-orientation', narrow.matches ? 'horizontal' : 'vertical');
  narrow.addEventListener('change', orient);
  orient();
  const tabs = TABS.map(([name, build, path]) => {
    const tab = el('button', { type: 'button', role: 'tab', id: `tab-${name}`, 'aria-controls': `panel-${name}` },
      icon(path), el('span', { t: `tab_${name}` }));
    tab.onclick = () => select(name);
    const panel = el('div', { role: 'tabpanel', id: `panel-${name}`, 'aria-labelledby': tab.id });
    panels.set(name, { tab, panel, update: build(panel) });
    return tab;
  });
  list.append(...tabs);
  list.addEventListener('keydown', (e) => {
    const step = { ArrowRight: 1, ArrowDown: 1, ArrowLeft: -1, ArrowUp: -1, Home: -TABS.length, End: TABS.length }[e.key];
    if (!step) return;
    e.preventDefault();
    const at = TABS.findIndex(([name]) => name === open);
    const next = TABS[Math.min(TABS.length - 1, Math.max(0, at + step))][0];
    select(next);
    panels.get(next).tab.focus();
  });
  $('advanced').append(list, el('div', { className: 'panels' }, ...[...panels.values()].map((p) => p.panel)));
  select(open);
}

export function select(name) {
  open = name;
  for (const [key, { tab, panel }] of panels) {
    tab.setAttribute('aria-selected', key === name);
    tab.tabIndex = key === name ? 0 : -1;
    panel.hidden = key !== name;
  }
  panels.get(name)?.tab.scrollIntoView?.({ block: 'nearest', inline: 'nearest' });
  updateAdvanced();
}

export function updateAdvanced() {
  if (!$('advanced').hidden) panels.get(open)?.update();
}
