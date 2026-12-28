// Small DOM helpers shared by every screen. Static text is marked with data-i18n* attributes,
// so a language change only has to run translate() again.
import { t } from './i18n.js';

let lang = 'tr';
export const language = () => lang;
export const setLanguage = (next) => { lang = next; };
export const tr = (key, vars) => t(lang, key, vars);

export const $ = (id) => document.getElementById(id);

// Error text can quote an outside answer; on one line it cannot pass for another log entry.
export const warn = (key, err) => console.warn(key, err.message.replace(/[\r\n]+/g, ' '));

export function el(tag, props = {}, ...children) {
  const node = document.createElement(tag);
  for (const [key, value] of Object.entries(props)) {
    if (value === undefined) continue;
    if (key === 't') { node.dataset.i18n = value; node.textContent = tr(value); }
    else if (key === 'label') { node.dataset.i18nLabel = value; node.setAttribute('aria-label', tr(value)); }
    else if (key === 'hint') { node.dataset.i18nPlaceholder = value; node.placeholder = tr(value); }
    else if (key === 'role' || key.includes('-')) node.setAttribute(key, value);
    else node[key] = value;
  }
  node.append(...children.filter((c) => c !== null && c !== undefined && c !== false));
  return node;
}

export function translate(root = document) {
  document.documentElement.lang = lang;
  for (const node of root.querySelectorAll('[data-i18n]')) node.textContent = tr(node.dataset.i18n);
  for (const node of root.querySelectorAll('[data-i18n-label]')) node.setAttribute('aria-label', tr(node.dataset.i18nLabel));
  for (const node of root.querySelectorAll('[data-i18n-placeholder]')) node.placeholder = tr(node.dataset.i18nPlaceholder);
}

// Text set by update functions; writing only on change keeps screen readers and selection quiet.
export function setText(node, text) {
  if (node.textContent !== text) node.textContent = text;
}

// The lynx in each app's colour (app.css paints it): the catalog ships no icons. Two apps can share
// a colour, so the name always stands beside it.
const BADGES = {
  discord: '#5865f2', roblox: '#c8322b', telegram: '#1b78ab', x: '#33404f', instagram: '#b12d6f', youtube: '#c62217',
  twitch: '#7a3fe0', wattpad: '#b9540b', spotify: '#137a39', riot: '#b91c3c', epic: '#4b5563', steam: '#1b6fa8', browsers: '#0d9488',
};
export function badge(id) {
  const node = el('span', { className: 'badge', 'aria-hidden': 'true' });
  node.style.setProperty('--m', BADGES[id] || '#4b5563');
  return node;
}

// The catalog's names are proper nouns, except the one for the browsers.
export const appName = (service) => (service.id === 'browsers' ? tr('app_browsers') : service.name);

// A line icon from path data, drawn in the text colour.
export function icon(path) {
  const ns = 'http://www.w3.org/2000/svg';
  const svg = document.createElementNS(ns, 'svg');
  svg.setAttribute('viewBox', '0 0 24 24');
  svg.setAttribute('aria-hidden', 'true');
  svg.setAttribute('class', 'icon');
  const line = document.createElementNS(ns, 'path');
  line.setAttribute('d', path);
  svg.append(line);
  return svg;
}

export const button = (key, onclick, props = {}) => el('button', { type: 'button', t: key, onclick, ...props });

export const card = (titleKey, ...children) =>
  el('section', { className: 'card' }, titleKey ? el('h2', { t: titleKey }) : null, el('div', { className: 'group' }, ...children));

// busy disables a button while its action runs; a second click cannot start it twice.
export async function busy(node, action) {
  if (node.disabled) return undefined;
  node.disabled = true;
  node.classList.add('busy');
  try {
    return await action();
  } finally {
    node.disabled = false;
    node.classList.remove('busy');
  }
}

let ids = 0;
const nextId = () => `c${++ids}`;

function row(titleKey, descKey, control) {
  control.id = nextId();
  const desc = descKey ? el('small', { t: descKey, id: `${control.id}d` }) : null;
  if (desc) control.setAttribute('aria-describedby', desc.id);
  return el('div', { className: 'field' },
    el('div', { className: 'grow' }, el('label', { t: titleKey, htmlFor: control.id }), desc), control);
}

export function switchRow(titleKey, descKey, onchange) {
  const input = el('input', { type: 'checkbox', role: 'switch' });
  input.onchange = () => onchange(input.checked);
  const node = row(titleKey, descKey, input);
  return { node, input, set: (on, disabled = false) => { input.checked = !!on; input.disabled = disabled; } };
}

// options are [value, i18n key] pairs, or [value, null, plain text].
export function selectRow(titleKey, descKey, options, onchange) {
  const select = el('select');
  const fill = (list) => select.replaceChildren(...list.map(([value, key, text]) =>
    el('option', key ? { value: String(value), t: key } : { value: String(value), textContent: text })));
  fill(options);
  select.onchange = () => onchange(select.value);
  const node = row(titleKey, descKey, select);
  return {
    node, select, fill,
    set: (value, disabled = false) => {
      // Do not move the choice under the user while the list is open.
      if (document.activeElement !== select) select.value = String(value);
      select.disabled = disabled;
    },
  };
}

// A choice between a few values shown side by side. options are [value, i18n key] or
// [value, null, plain text].
export function segmentedRow(titleKey, options, onchange) {
  const id = nextId();
  const set = (value) => {
    for (const b of buttons) b.setAttribute('aria-pressed', b.dataset.value === value);
  };
  const buttons = options.map(([value, key, text]) => el('button', {
    type: 'button', 'data-value': value, ...(key ? { t: key } : { textContent: text }),
    onclick: () => { set(value); onchange(value); },
  }));
  const node = el('div', { className: 'field' }, el('span', { className: 'grow', t: titleKey, id }),
    el('div', { className: 'segmented', role: 'group', 'aria-labelledby': id }, ...buttons));
  return { node, set };
}

// A modal <dialog>: the browser traps focus, closes on Escape and returns focus to the opener.
export function dialog(titleKey, className, ...children) {
  const id = nextId();
  const title = el('h2', { t: titleKey, id, className: 'grow' });
  const node = el('dialog', { className, 'aria-labelledby': id });
  const close = () => node.close();
  node.append(el('div', { className: 'row' }, title,
    el('button', { type: 'button', className: 'quiet', textContent: '✕', label: 'close', onclick: close })), ...children);
  node.addEventListener('close', () => node.remove());
  return {
    node, title,
    open: () => { document.body.append(node); node.showModal(); },
    close,
  };
}

// The action button names what will happen; Escape and Cancel answer no.
export function confirmBox({ title, text, action, danger }) {
  return new Promise((resolve) => {
    const id = nextId();
    const node = el('dialog', { className: 'confirm', 'aria-labelledby': id, role: 'alertdialog' },
      el('h2', { id, textContent: title }), el('p', { textContent: text }));
    const answer = (value) => { node.returnValue = value; node.close(value); };
    node.append(el('div', { className: 'row end' },
      button('cancel', () => answer(''), { autofocus: true }),
      el('button', { type: 'button', className: danger ? 'danger' : 'primary', textContent: action, onclick: () => answer('yes') })));
    node.addEventListener('close', () => { node.remove(); resolve(node.returnValue === 'yes'); });
    document.body.append(node);
    node.showModal();
  });
}

const TOAST_MS = 5000;
// An error stays longer; it is also in the log, so nothing is lost when it goes.
const ERROR_MS = 12000;
const LEAVE_MS = 180;
// Two cards at most, so they never wall off what is under them.
const MAX_TOASTS = 2;

// Notification cards. kind: ok, warn or err.
export function toast(kind, title, detail = '') {
  const box = $('toasts');
  const close = () => {
    node.classList.add('leaving');
    setTimeout(() => node.remove(), LEAVE_MS);
  };
  const node = el('div', { className: `toast ${kind}` },
    el('div', { className: 'grow' }, el('strong', { textContent: title }), detail ? el('small', { textContent: detail }) : null),
    el('button', { type: 'button', className: 'quiet', textContent: '✕', label: 'close', onclick: close }));
  // Shown before the card is added: a live region that is not on screen announces nothing.
  // Showing again also puts the cards above a dialog opened after the last one.
  if (box.showPopover) {
    if (box.matches(':popover-open')) box.hidePopover();
    box.showPopover();
  }
  box.append(node);
  while (box.childElementCount > MAX_TOASTS) box.firstElementChild.remove();
  const expire = () => {
    // Not from under the pointer or the keyboard.
    if (node.matches(':hover, :focus-within')) setTimeout(expire, TOAST_MS);
    else close();
  };
  setTimeout(expire, kind === 'err' ? ERROR_MS : TOAST_MS);
}

export const decimal = (value, digits = 1) =>
  value.toLocaleString(lang, { minimumFractionDigits: digits, maximumFractionDigits: digits });

export function country(code) {
  try { return new Intl.DisplayNames([lang], { type: 'region' }).of(code.toUpperCase()); } catch { return code; }
}

// The result area of a flow: working, failed (with a retry) or whatever the task returns.
export function taskArea() {
  const node = el('div', { className: 'task', 'aria-live': 'polite' });
  let latest = 0;
  const run = async (workingKey, task) => {
    const turn = ++latest;
    node.setAttribute('aria-busy', 'true');
    node.replaceChildren(el('p', { className: 'working', t: workingKey }));
    let content;
    try {
      content = [await task()].flat();
    } catch (err) {
      warn(workingKey, err);
      content = [el('p', { className: 'error', t: 'flowFailed' }), el('p', { className: 'muted', textContent: err.message }),
        button('retry', () => run(workingKey, task))];
    }
    // A newer run owns the area now.
    if (turn !== latest) return;
    node.removeAttribute('aria-busy');
    node.replaceChildren(...content.filter(Boolean));
  };
  return { node, run };
}
