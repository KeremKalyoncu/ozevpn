// What the screens know about the core, and the only places that talk to it.
import { stateKind } from './logic.js';
import { toast, tr } from './ui.js';

export const view = {
  status: null, config: null, services: [], running: [], trace: null, reachable: true,
};

export async function call(path, body, method = body === undefined ? 'GET' : 'POST') {
  const res = await fetch('/api/' + path, {
    method, cache: 'no-store',
    headers: body === undefined ? undefined : { 'Content-Type': 'application/json' },
    body: body === undefined ? undefined : JSON.stringify(body),
  });
  const data = await res.json().catch(() => ({}));
  if (!res.ok) throw Object.assign(new Error(data.error || `HTTP ${res.status}`), { data });
  return data;
}

export const post = (path, body) => call(path, body, 'POST');

// The log of this window's own actions; the newest last.
export const history = [];
export function record(text, kind = 'ok') {
  history.push({ at: new Date(), text, kind });
  if (history.length > 200) history.shift();
  changed();
}

export function fail(key, err) {
  console.warn(key, err.message);
  record(`${tr(key)}: ${err.message}`, 'err');
  toast('err', tr(key), err.message);
}

const listeners = [];
export const subscribe = (listener) => listeners.push(listener);
export function changed() {
  for (const listener of listeners) listener();
}

// Every write of the configuration goes through one queue: read right before writing (the tray or
// another window may have changed something else), write only when something really changes.
let queue = Promise.resolve();
export function save(mutate, { reload = false } = {}) {
  const job = queue.then(async () => {
    const current = await call('config');
    const next = mutate(structuredClone(current));
    if (!next) {
      view.config = current;
      return false;
    }
    view.config = await call('config', next);
    // Restarting the tunnel is only needed, and only possible, while it runs.
    if (reload && view.status?.running) await post('reload');
    return true;
  });
  queue = job.catch(() => {});
  return job.catch((err) => { fail('saveFailed', err); return false; }).finally(changed);
}

// set writes one field.
export const set = (field, value, options) => save((config) => {
  if (config[field] === value) return null;
  config[field] = value;
  return config;
}, options);

let lastState = '';
export async function refresh() {
  try {
    view.status = await call('status');
    view.reachable = true;
    if (view.status.state !== lastState) {
      if (lastState) record(tr(stateKind(view.status)), stateKind(view.status));
      lastState = view.status.state;
      view.trace = null;
      if (stateKind(view.status) === 'on') refreshTrace();
    }
  } catch (err) {
    console.warn('status', err.message);
    view.reachable = false;
  }
  changed();
}

export async function refreshTrace() {
  try {
    view.trace = await call('trace');
    changed();
  } catch (err) {
    console.warn('trace', err.message);
  }
}

export async function refreshSlow() {
  try {
    const [running, config] = await Promise.all([call('services/running'), call('config')]);
    view.running = running.running;
    view.config = config;
    if (!view.services.length) view.services = (await call('services')).services;
    changed();
  } catch (err) {
    console.warn('refresh', err.message);
  }
}

// Sequential loops: a slow answer never piles up requests, and a hidden window asks nothing.
export function every(ms, task) {
  const tick = async () => {
    if (!document.hidden) await task();
    setTimeout(tick, ms);
  };
  setTimeout(tick, ms);
}

export async function togglePower() {
  if (!view.status || !view.reachable) return;
  const connect = !['on', 'wait'].includes(stateKind(view.status));
  if (connect) view.status = { ...view.status, state: 'Connecting' };
  changed();
  try {
    await post(connect ? 'connect' : 'disconnect');
  } catch (err) {
    fail('actionFailed', err);
  }
  await refresh();
}
