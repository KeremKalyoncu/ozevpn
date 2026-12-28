// Advanced > Sites: what goes around the tunnel and what is sent into it.
import { el, card, button, switchRow, tr, language } from './ui.js';
import { view, save } from './store.js';
import { cleanDomain, cleanApp } from './logic.js';
import { openRescue } from './flow-site.js';

const QUICK_APPS = ['obs64.exe', 'steam.exe', 'epicgameslauncher.exe', 'qbittorrent.exe'];
const reload = { reload: true };

// A list of names with an input to add one and a button per entry to remove it.
function nameList({ field, labelKey, placeholderKey, clean, invalidKey, quick = [] }) {
  const input = el('input', { type: 'text', id: `add-${field}`, hint: placeholderKey, spellcheck: false, autocomplete: 'off' });
  const error = el('p', { className: 'error', role: 'alert' });
  const chips = el('ul', { className: 'names' });
  input.setAttribute('aria-describedby', `err-${field}`);
  error.id = `err-${field}`;

  const change = (update) => save((config) => {
    const next = update(config[field] || []);
    if (!next) return null;
    config[field] = next;
    return config;
  }, reload);

  const add = async (raw) => {
    const value = clean(raw);
    error.textContent = value ? '' : tr(invalidKey);
    input.setAttribute('aria-invalid', !value);
    if (!value) return;
    if ((view.config?.[field] || []).includes(value)) {
      error.textContent = tr('duplicate', { val: value });
      return;
    }
    if (await change((list) => (list.includes(value) ? null : [...list, value]))) input.value = '';
  };
  input.onkeydown = (e) => { if (e.key === 'Enter') void add(input.value); };

  const node = el('div', { className: 'namelist' },
    el('label', { t: labelKey, htmlFor: input.id }),
    el('div', { className: 'row' }, input, button('addBtn', () => add(input.value))),
    error,
    quick.length ? el('div', { className: 'quick' }, el('span', { className: 'muted', t: 'quickAdd' }),
      ...quick.map((name) => el('button', { type: 'button', textContent: name, onclick: () => add(name) }))) : null,
    chips);

  let shown = '';
  const update = () => {
    const list = view.config?.[field] || [];
    const key = language() + list.join();
    if (key === shown) return;
    shown = key;
    chips.replaceChildren(...list.map((name) => el('li', {}, el('span', { textContent: name, title: name }),
      el('button', {
        type: 'button', className: 'quiet', textContent: '✕', 'aria-label': tr('removeName', { val: name }),
        onclick: async () => {
          await change((now) => (now.includes(name) ? now.filter((x) => x !== name) : null));
          input.focus();
        },
      }))));
  };
  return { node, update };
}

// The ready-made groups come from the core in Turkish; the English screen translates the known ones.
const PRESET_EN = {
  tr_gov_bank: ['Government, public (.gov.tr, .edu.tr) and Turkish banks', 'All .gov.tr, .edu.tr and .bel.tr institutions and Turkish banks go direct on your normal line.'],
  game_cdns: ['Steam, Epic and Riot download servers', 'Large game downloads stay out of the tunnel and run at full speed.'],
  video_cdn_speed: ['4K video, YouTube, Netflix and large downloads', 'Video and file servers that are not blocked stay out of the tunnel and run at full speed.'],
  discord: ['Discord', 'Discord web, desktop, media and voice domains.'],
  roblox: ['Roblox', 'Roblox web, API, CDN and game client domains.'],
  blocked_common: ['Commonly blocked services', 'Pastebin, Wattpad, Imgur, Archive.org and the like.'],
};

// Ready-made groups of sites that are switched on or off together.
function presets(field) {
  const node = el('div');
  let built = '';
  let rows = [];
  const update = () => {
    const groups = view.config?.[field] || [];
    const key = language() + groups.map((g) => g.id).join();
    if (key !== built) {
      built = key;
      rows = groups.map((group) => {
        const row = switchRow('presetName', 'presetDesc', (on) => save((config) => {
          const target = (config[field] || []).find((g) => g.id === group.id);
          if (!target || target.enabled === on) return null;
          target.enabled = on;
          return config;
        }, reload));
        // The names come from the core's configuration, not from the translation files.
        const label = row.node.querySelector('label');
        const desc = row.node.querySelector('small');
        delete label.dataset.i18n;
        delete desc.dataset.i18n;
        const [name, about] = (language() === 'en' && PRESET_EN[group.id]) || [group.name, group.description || ''];
        label.textContent = `${name} (${(group.domains || []).length})`;
        desc.textContent = about;
        return { id: group.id, ...row };
      });
      node.replaceChildren(...rows.map((r) => r.node));
    }
    for (const row of rows) row.set(groups.find((g) => g.id === row.id)?.enabled);
  };
  return { node, update };
}

export function sitesTab(panel) {
  const directGroups = presets('bypass_presets');
  const direct = nameList({ field: 'custom_bypass', labelKey: 'directAdd', placeholderKey: 'directPlaceholder', clean: cleanDomain, invalidKey: 'badDomain' });
  const tunnelGroups = presets('tunnel_presets');
  const tunnel = nameList({ field: 'custom_tunnel', labelKey: 'tunnelAdd', placeholderKey: 'tunnelPlaceholder', clean: cleanDomain, invalidKey: 'badDomain' });
  const apps = nameList({ field: 'custom_bypass_apps', labelKey: 'directAppAdd', placeholderKey: 'directAppPlaceholder', clean: cleanApp, invalidKey: 'badApp', quick: QUICK_APPS });
  panel.append(
    el('div', { className: 'help' }, el('span', { className: 'muted', t: 'helpTitle' }), button('rescueTitle', openRescue)),
    card('directTitle', el('p', { className: 'muted', t: 'directDesc' }), directGroups.node, direct.node),
    card('tunnelTitle', el('p', { className: 'muted', t: 'tunnelDesc' }), tunnelGroups.node, tunnel.node),
    card('directAppsTitle', el('p', { className: 'muted', t: 'directAppsDesc' }), apps.node),
  );
  return () => { for (const part of [directGroups, direct, tunnelGroups, tunnel, apps]) part.update(); };
}
