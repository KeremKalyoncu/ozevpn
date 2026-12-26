import { t } from './i18n.js';
import { LANES, laneOf, withRoute, withRoutes, panelApps, canUse, suggestion, stateKind, duration } from './logic.js';

const $ = (id) => document.getElementById(id);
const APPS_KEY = 'ozevpn_ui_apps';
const DISMISSED_KEY = 'ozevpn_ui_dismissed';
// Every route change restarts sing-box, so quick successive choices are applied together.
const APPLY_DELAY = 700;

const view = {
  lang: 'tr', status: null, config: null, services: [], running: [], trace: null,
  editing: false, pending: {}, busy: false, savingLang: false, reachable: true, problem: '', dragged: '',
};
const tr = (key, vars) => t(view.lang, key, vars);

async function call(path, body, method = body === undefined ? 'GET' : 'POST') {
  const res = await fetch('/api/' + path, {
    method, cache: 'no-store',
    headers: body === undefined ? undefined : { 'Content-Type': 'application/json' },
    body: body === undefined ? undefined : JSON.stringify(body),
  });
  const data = await res.json().catch(() => ({}));
  if (!res.ok) throw new Error(data.error || `HTTP ${res.status}`);
  return data;
}

function stored(key) {
  try { return JSON.parse(localStorage.getItem(key)); } catch { return null; }
}
const store = (key, value) => localStorage.setItem(key, JSON.stringify(value));

const routes = () => {
  let config = view.config || {};
  for (const [id, route] of Object.entries(view.pending)) config = withRoute(config, id, route);
  return config.service_routes || {};
};
const apps = () => panelApps(stored(APPS_KEY), view.services);
const service = (id) => view.services.find((s) => s.id === id);

function fail(key, err) {
  console.error(err);
  view.problem = tr(key, { why: err.message });
  render();
}

let applyTimer = 0;
let saving = Promise.resolve();
function setRoute(id, lane) {
  if (!canUse(service(id), lane)) return;
  if (laneOf(routes(), id) === lane) { draw(); return; }
  view.pending[id] = lane;
  view.problem = '';
  draw();
  clearTimeout(applyTimer);
  applyTimer = setTimeout(() => { saving = saving.then(flush); }, APPLY_DELAY);
}

async function flush() {
  const batch = { ...view.pending };
  if (!Object.keys(batch).length) return;
  try {
    // Read right before writing: the tray or the web panel may have changed something else.
    const config = await call('config');
    const next = withRoutes(config, batch);
    view.config = next ? await call('config', next) : config;
    if (next) await call('reload', undefined, 'POST');
  } catch (err) {
    fail('saveFailed', err);
  }
  for (const [id, route] of Object.entries(batch)) if (view.pending[id] === route) delete view.pending[id];
  render();
}

function setApps(list, lane, id) {
  store(APPS_KEY, list);
  if (id && lane) setRoute(id, lane);
  else draw();
}
const removeApp = (id) => setApps(apps().filter((x) => x !== id));
const addApp = (id, lane) => setApps([...apps().filter((x) => x !== id), id], lane, id);

function element(tag, props = {}, ...children) {
  const node = Object.assign(document.createElement(tag), props);
  node.append(...children);
  return node;
}

function chip(id, onShelf) {
  const s = service(id);
  const lane = laneOf(routes(), id);
  const node = element('button', { type: 'button', className: 'chip', draggable: true });
  node.dataset.id = id;
  node.style.viewTransitionName = 'app-' + id;
  if (onShelf) {
    node.append('+ ' + s.name);
    node.setAttribute('aria-label', tr('add', { app: s.name }));
    node.onclick = () => addApp(id);
  } else {
    node.classList.toggle('auto', lane === 'auto');
    if (view.running.includes(id)) node.append(element('span', { className: 'dot', title: tr('running') }));
    node.append(s.name);
    if (s.blocked_in?.includes('TR')) node.append(element('span', { className: 'tag', textContent: tr('blocked') }));
    node.setAttribute('aria-label', tr('chip', { app: s.name, route: tr(lane) }));
    node.setAttribute('aria-haspopup', 'menu');
    node.onclick = (e) => { e.stopPropagation(); openMenu(id, node); };
  }
  node.ondragstart = (e) => { view.dragged = id; e.dataTransfer.setData('text/plain', id); closeMenu(); };
  node.ondragend = () => { view.dragged = ''; render(); };
  return node;
}

function dropTarget(node, accepts, drop) {
  node.ondragover = (e) => {
    if (!view.dragged || !accepts(view.dragged)) return;
    e.preventDefault();
    node.classList.add('over');
  };
  node.ondragleave = () => node.classList.remove('over');
  node.ondrop = (e) => {
    e.preventDefault();
    const id = view.dragged;
    view.dragged = '';
    node.classList.remove('over');
    if (id && accepts(id)) drop(id);
  };
}

function country(code) {
  try { return new Intl.DisplayNames([view.lang], { type: 'region' }).of(code.toUpperCase()); } catch { return code; }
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
  const lanes = LANES.filter((lane) => lane !== 'auto' || view.editing || shown.some((id) => laneOf(chosen, id) === 'auto'));
  $('map').replaceChildren(...lanes.map((lane) => {
    const track = element('div', { className: 'track' }, ...shown.filter((id) => laneOf(chosen, id) === lane).map((id) => chip(id)));
    track.dataset.empty = tr('dragHere');
    const node = element('div', { className: 'lane' },
      element('div', {}, element('strong', { textContent: tr(lane) }), element('small', { textContent: tr(lane + 'Sub') })),
      track, element('span', { className: 'exit', textContent: exitLabel(lane) }));
    node.dataset.r = lane;
    dropTarget(node, (id) => canUse(service(id), lane), (id) => addApp(id, lane));
    return node;
  }));
  const others = view.services.filter((s) => !shown.includes(s.id));
  $('shelf').hidden = !view.editing;
  $('shelf').replaceChildren(...others.map((s) => chip(s.id, true)));
  $('hint').textContent = view.editing ? tr('hintEdit') : !shown.length && view.services.length ? tr('none')
    : tr(stateKind(view.status) === 'on' ? 'hint' : 'hintOff');
}

function render() {
  if (view.dragged) return; // redrawing would remove the element being dragged
  document.documentElement.lang = view.lang;
  for (const node of document.querySelectorAll('[data-i18n]')) node.textContent = tr(node.dataset.i18n);
  $('lang').textContent = tr('langButton');

  const known = view.status && view.reachable;
  const kind = known ? stateKind(view.status) : 'off';
  $('lynx').className = 'lynx ' + kind;
  $('state').textContent = !view.reachable ? tr('unreachable') : known ? tr(kind) : tr('loading');
  $('detail').textContent = known ? (kind === 'err' && view.status.last_error) || tr(kind + 'Detail') : '';
  const loc = view.trace?.loc;
  $('meta').textContent = kind === 'on'
    ? [loc && tr('via', { country: country(loc) }), tr('time', duration(view.status.uptime_sec))].filter(Boolean).join(', ') : '';
  const power = $('power');
  power.textContent = tr({ on: 'disconnect', wait: 'cancel', err: 'retry', off: 'connect' }[kind]);
  power.classList.toggle('primary', kind === 'off' || kind === 'err');
  power.disabled = !known || (view.busy && kind !== 'wait');

  $('problem').hidden = !view.problem;
  $('problem').textContent = view.problem;

  const hint = kind === 'on' && !view.editing
    ? suggestion(view.services, apps(), routes(), stored(DISMISSED_KEY) || []) : null;
  $('suggest').hidden = !hint;
  if (hint) {
    $('suggestText').textContent = tr('suggest', { app: hint.name, route: tr(hint.suggested) });
    $('apply').onclick = () => setRoute(hint.id, hint.suggested);
    $('dismiss').onclick = () => { store(DISMISSED_KEY, [...(stored(DISMISSED_KEY) || []), hint.id]); draw(); };
  }

  $('edit').textContent = tr(view.editing ? 'done' : 'edit');
  $('edit').setAttribute('aria-pressed', view.editing);
  if ($('menu').hidden) {
    const focused = document.activeElement?.dataset?.id;
    renderMap();
    if (focused) document.querySelector(`[data-id="${CSS.escape(focused)}"]`)?.focus();
  }
}

// draw animates a change the user made; polling renders without motion.
function draw() {
  // A newer change skips the running transition; that rejection is expected.
  if (document.startViewTransition && !view.dragged) document.startViewTransition(render).ready.catch(() => {});
  else render();
}

function openMenu(id, anchor) {
  const s = service(id);
  const current = laneOf(routes(), id);
  const item = (label, action, checked) => {
    const node = element('button', { type: 'button', textContent: label });
    node.setAttribute('role', checked === undefined ? 'menuitem' : 'menuitemradio');
    if (checked !== undefined) node.setAttribute('aria-checked', checked);
    node.onclick = () => { closeMenu(); action(); };
    return node;
  };
  const menu = $('menu');
  menu.replaceChildren(
    ...LANES.filter((lane) => canUse(s, lane)).map((lane) => item(
      tr(lane), () => setRoute(id, lane), lane === current)),
    item(tr('remove'), () => removeApp(id)));
  menu.setAttribute('aria-label', s.name);
  menu.hidden = false;
  const box = anchor.getBoundingClientRect();
  menu.style.left = Math.min(box.left, innerWidth - menu.offsetWidth - 8) + 'px';
  menu.style.top = Math.max(8, Math.min(box.bottom + 6, innerHeight - menu.offsetHeight - 8)) + 'px';
  menu.querySelector('[aria-checked=true]')?.focus();
}

function closeMenu() {
  if ($('menu').hidden) return;
  $('menu').hidden = true;
}

let lastState = '';
async function refresh() {
  try {
    view.status = await call('status');
    view.reachable = true;
    if (view.status.state !== lastState) {
      lastState = view.status.state;
      view.trace = null;
      if (stateKind(view.status) === 'on') call('trace').then((x) => { view.trace = x; render(); }).catch(console.error);
    }
  } catch (err) {
    console.error(err);
    view.reachable = false;
  }
  render();
}

async function refreshSlow() {
  try {
    const [running, config] = await Promise.all([call('services/running'), call('config')]);
    view.running = running.running;
    view.config = config;
    if (!view.savingLang) view.lang = config.language === 'en' ? 'en' : 'tr';
    if (!view.services.length) view.services = (await call('services')).services;
    render();
  } catch (err) {
    console.error(err);
  }
}

// Sequential loops: a slow answer never piles up requests, and a hidden window asks nothing.
function every(ms, task) {
  const tick = async () => {
    if (!document.hidden) await task();
    setTimeout(tick, ms);
  };
  setTimeout(tick, ms);
}

$('power').onclick = async () => {
  const connect = !['on', 'wait'].includes(stateKind(view.status));
  view.busy = true;
  view.problem = '';
  if (connect) view.status = { ...view.status, state: 'Connecting' };
  render();
  try {
    await call(connect ? 'connect' : 'disconnect', undefined, 'POST');
  } catch (err) {
    fail('actionFailed', err);
  }
  view.busy = false;
  await refresh();
};
$('edit').onclick = () => { view.editing = !view.editing; closeMenu(); draw(); };
$('lang').onclick = () => {
  view.lang = view.lang === 'en' ? 'tr' : 'en';
  view.savingLang = true;
  render();
  saving = saving.then(async () => {
    try {
      view.config = await call('config', { ...await call('config'), language: view.lang });
    } catch (err) {
      fail('saveFailed', err);
    }
    view.savingLang = false;
  });
};
document.addEventListener('click', (e) => { if (!$('menu').contains(e.target)) closeMenu(); });
document.addEventListener('keydown', (e) => {
  if (e.key === 'Escape' && !$('menu').hidden) {
    closeMenu();
    render();
  }
});
dropTarget($('shelf'), (id) => apps().includes(id), removeApp);

render();
await refreshSlow();
await refresh();
every(2000, refresh);
every(5000, refreshSlow);
