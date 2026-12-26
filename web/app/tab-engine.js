// Advanced > Engine and router: how the way out is built.
import { el, card, button, selectRow, toast, dialog, tr } from './ui.js';
import { view, save, set, fail, record } from './store.js';

const reload = { reload: true };

export async function download(path, name) {
  const res = await fetch(path, { cache: 'no-store' });
  if (!res.ok) throw new Error(`HTTP ${res.status}`);
  const url = URL.createObjectURL(await res.blob());
  el('a', { href: url, download: name }).click();
  setTimeout(() => URL.revokeObjectURL(url), 10000);
}

export function engineTab(panel) {
  const profile = selectRow('engineLabel', null, ['hybrid_eu', 'tor_eu', 'warp_fast', 'custom'].map((v) => [v, `engine_${v}`]),
    (v) => set('engine_profile', v));
  const protocol = selectRow('protocolLabel', null, ['Auto', 'WireGuard', 'MASQUE'].map((v) => [v, `protocol_${v}`]),
    (v) => set('protocol', v));
  const mtu = selectRow('mtuLabel', null, ['0', '1280', '1360', '1400', '1420'].map((v) => [v, `mtu_${v}`]),
    (v) => set('wg_mtu', Number(v), reload));
  const dns = selectRow('dnsLabel', null, ['off', 'malware', 'full'].map((v) => [v, `dns_${v}`]),
    (v) => set('dns_families', v, reload));

  // The key inside a server link is a secret: it is never shown again after saving.
  const server = el('input', { type: 'password', id: 'customServer', spellcheck: false, autocomplete: 'off' });
  const serverState = el('p', { className: 'muted' });
  const saveServer = button('saveBtn', async () => {
    const value = server.value.trim();
    if (!value) return;
    if (await save((config) => ({ ...config, custom_server: value }))) {
      server.value = '';
      record(tr('serverSaved'));
      toast('ok', tr('serverSaved'));
    }
  });
  const clearServer = button('clearBtn', () => save((config) => (config.custom_server_set
    ? { ...config, custom_server: '', clear_custom_server: true } : null)));
  const serverBox = el('div', { className: 'namelist' },
    el('label', { t: 'serverLabel', htmlFor: server.id }),
    el('div', { className: 'row' }, server, saveServer, clearServer), serverState);

  const openwrt = button('openwrtDownload', async () => {
    try {
      await download('/api/export/openwrt', 'sing-box-openwrt.json');
    } catch (err) {
      fail('actionFailed', err);
    }
  });
  const pac = button('pacShow', async () => {
    try {
      const res = await fetch('/proxy.pac', { cache: 'no-store' });
      if (!res.ok) throw new Error(`HTTP ${res.status}`);
      dialog('pacTitle', 'wide', el('pre', { textContent: await res.text(), tabIndex: 0 })).open();
    } catch (err) {
      fail('actionFailed', err);
    }
  });

  panel.append(
    card('engineTitle', profile.node, protocol.node, mtu.node, dns.node, serverBox),
    card('routerTitle', el('p', { className: 'muted', t: 'routerDesc' }), el('div', { className: 'row end' }, pac, openwrt)),
  );

  return () => {
    const config = view.config;
    profile.set(config?.engine_profile || 'hybrid_eu', !config);
    protocol.set(config?.protocol || 'Auto', !config);
    mtu.set(config?.wg_mtu || 0, !config);
    dns.set(config?.dns_families || 'off', !config);
    serverBox.hidden = config?.engine_profile !== 'custom';
    serverState.textContent = tr(config?.custom_server_set ? 'serverSet' : 'serverNone');
    clearServer.disabled = !config?.custom_server_set;
  };
}
