// The simple view: one lane per way out, apps moved between lanes by drag or menu.
import { LANES, laneOf, withRoute, withRoutes, panelApps, canUse, suggestion, stateKind } from './logic.js';
import { $, el, tr, country, badge, appName } from './ui.js';
import { view, save } from './store.js';
import { openMeasure } from './flow-site.js';

const APPS_KEY = 'ozevpn_ui_apps';
const DISMISSED_KEY = 'ozevpn_ui_dismissed';
// Every route change restarts sing-box, so quick successive choices are applied together.
const APPLY_DELAY = 700;

const state = { editing: false, pending: {}, dragged: '' };

function stored(key) {
  try { return JSON.parse(localStorage.getItem(key)); } catch { return null; }
}
const store = (key, value) => localStorage.setItem(key, JSON.stringify(value));

export const routes = () => {
  let config = view.config || {};
  for (const [id, route] of Object.entries(state.pending)) config = withRoute(config, id, route);
  return config.service_routes || {};
};
const apps = () => panelApps(stored(APPS_KEY), view.services);
const service = (id) => view.services.find((s) => s.id === id);

let applyTimer = 0;
export function setRoute(id, lane) {
  if (!canUse(service(id), lane)) return;
  if (laneOf(routes(), id) === lane) { draw(); return; }
  state.pending[id] = lane;
  draw();
  clearTimeout(applyTimer);
  applyTimer = setTimeout(flush, APPLY_DELAY);
}

async function flush() {
  const batch = { ...state.pending };
  if (!Object.keys(batch).length) return;
  await save((config) => withRoutes(config, batch), { reload: true });
  for (const [id, route] of Object.entries(batch)) if (state.pending[id] === route) delete state.pending[id];
  updateSimple();
}

function setApps(list, lane, id) {
  store(APPS_KEY, list);
  if (id && lane) setRoute(id, lane);
  else draw();
}
// The wizard chooses the whole panel at once.
export function setPanelApps(list) {
  store(APPS_KEY, list);
  draw();
}
const removeApp = (id) => setApps(apps().filter((x) => x !== id));
const addApp = (id, lane) => setApps([...apps().filter((x) => x !== id), id], lane, id);

function chip(id, onShelf) {
  const s = service(id);
  const lane = laneOf(routes(), id);
  const node = el('button', { type: 'button', className: 'chip', draggable: true });
  node.dataset.id = id;
  node.style.viewTransitionName = 'app-' + id;
  const name = appName(s);
  const tile = badge(id);
  if (onShelf) {
    node.append(tile, '+ ' + name);
    node.setAttribute('aria-label', tr('add', { app: name }));
    node.onclick = () => addApp(id);
  } else {
    node.classList.toggle('auto', lane === 'auto');
    if (view.running.includes(id)) tile.append(el('span', { className: 'dot', title: tr('running') }));
    node.append(tile, name);
    if (s.blocked_in?.includes('TR')) node.append(el('span', { className: 'tag', textContent: tr('blocked') }));
    node.setAttribute('aria-label', tr('chip', { app: name, route: tr(lane) }));
    node.setAttribute('aria-haspopup', 'menu');
    node.onclick = (e) => { e.stopPropagation(); openMenu(id, node); };
  }
  node.ondragstart = (e) => {
    state.dragged = id;
    e.dataTransfer.setData('text/plain', id);
    closeMenu();
    // Empty lanes open up as targets. Changing the layout inside dragstart cancels the drag.
    setTimeout(() => { if (state.dragged) $('map').classList.add('dragging'); });
  };
  node.ondragend = () => { state.dragged = ''; $('map').classList.remove('dragging'); updateSimple(); };
  return node;
}

function dropTarget(node, accepts, drop) {
  node.ondragover = (e) => {
    if (!state.dragged || !accepts(state.dragged)) return;
    e.preventDefault();
    node.classList.add('over');
  };
  node.ondragleave = () => node.classList.remove('over');
  node.ondrop = (e) => {
    e.preventDefault();
    const id = state.dragged;
    state.dragged = '';
    node.classList.remove('over');
    if (id && accepts(id)) drop(id);
  };
}

function exitLabel(lane) {
  const loc = view.trace?.loc;
  if (lane === 'direct' || lane === 'dpi') return tr('turkishIP');
  if (lane === 'europe') return view.status?.exit_country ? country(view.status.exit_country) : tr('europe');
  if (lane === 'tunnel') return loc && loc !== 'TR' ? country(loc) : tr('abroad');
  return '';
}

function renderMap() {
  const shown = apps();
  const chosen = routes();
  const inLane = (lane) => shown.filter((id) => laneOf(chosen, id) === lane);
  const lanes = LANES.map((lane) => {
    const track = el('div', { className: 'track' }, ...inLane(lane).map((id) => chip(id)));
    track.dataset.empty = tr('dragHere');
    const node = el('div', { className: inLane(lane).length ? 'lane' : 'lane vacant' },
      el('div', {}, el('strong', { textContent: tr(lane) }), el('small', { textContent: tr(lane + 'Sub') })),
      track, el('span', { className: 'exit', textContent: exitLabel(lane) }));
    node.dataset.r = lane;
    dropTarget(node, (id) => canUse(service(id), lane), (id) => addApp(id, lane));
    return node;
  });
  // Ways out that nothing uses share one line until something is dragged.
  const vacant = LANES.filter((lane) => !inLane(lane).length);
  const line = vacant.length ? el('p', { className: 'vacantLine' }, tr('vacant'),
    ...vacant.map((lane) => el('span', { textContent: tr(lane) }))) : null;
  const map = $('map');
  map.classList.remove('dragging');
  map.classList.toggle('editing', state.editing);
  map.replaceChildren(...lanes, ...(line ? [line] : []));
  $('shelf').hidden = !state.editing;
  $('shelf').replaceChildren(...view.services.filter((s) => !shown.includes(s.id)).map((s) => chip(s.id, true)));
  const hint = state.editing ? tr('hintEdit') : !shown.length && view.services.length ? tr('none')
    : stateKind(view.status) === 'on' ? '' : tr('hintOff');
  $('hint').textContent = hint;
  $('hint').hidden = !hint;
}

let drawn = '';
export function updateSimple() {
  if (state.dragged) return; // redrawing would remove the element being dragged
  const kind = view.status && view.reachable ? stateKind(view.status) : 'off';
  const hint = kind === 'on' && !state.editing
    ? suggestion(view.services, apps(), routes(), stored(DISMISSED_KEY) || []) : null;
  $('suggest').hidden = !hint;
  if (hint) {
    $('suggestText').textContent = tr('suggest', { app: appName(hint), route: tr(hint.suggested) });
    $('apply').onclick = () => setRoute(hint.id, hint.suggested);
    $('dismiss').onclick = () => { store(DISMISSED_KEY, [...(stored(DISMISSED_KEY) || []), hint.id]); draw(); };
  }
  $('edit').textContent = tr(state.editing ? 'done' : 'edit');
  $('edit').setAttribute('aria-pressed', state.editing);
  if (!$('menu').hidden) return;
  // Rebuilding the lanes on every poll would drop keyboard focus and restart transitions.
  const next = JSON.stringify([routes(), apps(), view.running, state.editing, kind, view.trace?.loc,
    view.status?.exit_country, view.services.length, document.documentElement.lang]);
  if (next === drawn) return;
  drawn = next;
  const focused = document.activeElement?.dataset?.id;
  renderMap();
  if (focused) document.querySelector(`#map [data-id="${CSS.escape(focused)}"], #shelf [data-id="${CSS.escape(focused)}"]`)?.focus();
}

// draw animates a change the user made; polling renders without motion.
function draw() {
  // A newer change skips the running transition; that rejection is expected.
  // A choice made from the keyboard is applied at once.
  const byKey = document.documentElement.dataset.input === 'key';
  if (document.startViewTransition && !state.dragged && !byKey) document.startViewTransition(updateSimple).ready.catch(() => {});
  else updateSimple();
}

function openMenu(id, anchor) {
  const s = service(id);
  const current = laneOf(routes(), id);
  const item = (label, action, checked) => {
    const node = el('button', { type: 'button', textContent: label, role: checked === undefined ? 'menuitem' : 'menuitemradio' });
    if (checked !== undefined) node.setAttribute('aria-checked', checked);
    node.onclick = () => { closeMenu(); action(); };
    return node;
  };
  const menu = $('menu');
  menu.replaceChildren(
    ...LANES.filter((lane) => canUse(s, lane)).map((lane) => item(
      tr(lane), () => setRoute(id, lane), lane === current)),
    ...(s.domains?.length ? [item(tr('measure'), () => openMeasure(s, setRoute))] : []),
    item(tr('remove'), () => removeApp(id)));
  menu.setAttribute('aria-label', appName(s));
  menu.hidden = false;
  menu.dataset.app = id;
  const box = anchor.getBoundingClientRect();
  const fitsBelow = box.bottom + 6 + menu.offsetHeight <= innerHeight - 8;
  const left = Math.max(8, Math.min(box.left, innerWidth - menu.offsetWidth - 8));
  const top = fitsBelow ? box.bottom + 6 : Math.max(8, box.top - menu.offsetHeight - 6);
  menu.style.transformOrigin = `${fitsBelow ? 'top' : 'bottom'} ${left < box.left ? 'right' : 'left'}`;
  menu.style.left = left + 'px';
  menu.style.top = top + 'px';
  menu.querySelector('[aria-checked=true]')?.focus();
}

export function closeMenu() {
  $('menu').hidden = true;
}

export function mountSimple() {
  $('edit').onclick = () => { state.editing = !state.editing; closeMenu(); draw(); };
  document.addEventListener('click', (e) => { if (!$('menu').contains(e.target)) closeMenu(); });
  $('menu').addEventListener('keydown', (e) => {
    const items = [...$('menu').querySelectorAll('button')];
    const at = items.indexOf(document.activeElement);
    const step = { ArrowDown: 1, ArrowUp: -1 }[e.key];
    if (step) {
      e.preventDefault();
      items[(at + step + items.length) % items.length].focus();
    }
    if (e.key === 'Escape' || e.key === 'Tab') {
      e.preventDefault();
      const id = $('menu').dataset.app;
      closeMenu();
      document.querySelector(`#map [data-id="${CSS.escape(id)}"]`)?.focus();
    }
  });
  dropTarget($('shelf'), (id) => apps().includes(id), removeApp);
}
