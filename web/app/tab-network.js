// Advanced > Network and privacy: start with Windows, sharing on the home network and what may
// be asked from outside.
import { el, card, button, switchRow, toast, tr, setText, warn } from './ui.js';
import { view, call, post, save, set, fail, record, changed } from './store.js';
import { maskAddress } from './logic.js';

const reload = { reload: true };

export function networkTab(panel) {
  let install = null;
  let asked = false;
  const autostart = switchRow('autostartTitle', 'autostartDesc', async (on) => {
    autostart.input.disabled = true;
    try {
      const config = await call('config');
      const result = await post('install/setup', {
        install_style: on ? 'resident' : 'on_demand', mode: config.mode, engine_profile: config.engine_profile,
        connect_now: false, require_admin: false,
      });
      install = result.install;
      view.config = result.config;
      record(tr(on ? 'autostartOn' : 'autostartOff'));
      toast('ok', tr(on ? 'autostartOn' : 'autostartOff'));
    } catch (err) {
      fail('actionFailed', err);
    }
    changed();
  });

  // Sharing on the home network cannot work while the local network is cut off.
  const share = switchRow('shareTitle', 'shareDesc', (on) => save((config) => {
    if (!!config.share_lan_proxy === on) return null;
    config.share_lan_proxy = on;
    if (on) config.block_lan = false;
    return config;
  }, reload));
  const address = el('span');
  const copy = button('copy', async () => {
    try {
      await navigator.clipboard.writeText(view.status?.lan_share_addr || '');
      toast('ok', tr('copied'));
    } catch (err) {
      fail('copyFailed', err);
    }
  });
  const shareBar = el('div', { className: 'row end' }, el('span', { className: 'grow' }, address), copy);

  const bridge = switchRow('bridgeTitle', 'bridgeDesc', (on) => set('tor_bridge', on));
  const isolate = switchRow('isolateTitle', 'isolateDesc', (on) => set('block_lan', on, reload));
  const probe = switchRow('probeTitle', 'probeDesc', (on) => set('disable_startup_net_probe', !on));
  const updates = switchRow('updateCheckTitle', 'updateCheckDesc', (on) => set('disable_update_check', !on));

  panel.append(
    card('startTitle', autostart.node),
    card('lanTitle', share.node, shareBar, isolate.node),
    card('privacyTitle', bridge.node, probe.node, updates.node),
  );

  return () => {
    const config = view.config;
    if (!asked && config) {
      asked = true;
      call('install/status').then((s) => { install = s; changed(); }).catch((err) => { asked = false; warn('install', err); });
    }
    autostart.set(install?.resident_enabled, !install);
    share.set(config?.share_lan_proxy, !config);
    shareBar.hidden = !config?.share_lan_proxy;
    const addr = view.status?.lan_share_addr;
    const masked = localStorage.getItem('ozevpn_ui_mask_ip') === '1';
    address.className = addr ? 'mono' : 'muted';
    setText(address, addr ? (masked ? maskAddress(addr) : addr) : tr('shareWait'));
    copy.disabled = !addr;
    bridge.set(config?.tor_bridge, !config);
    isolate.set(config?.block_lan, !config);
    probe.set(config && !config.disable_startup_net_probe, !config);
    updates.set(config && !config.disable_update_check, !config);
  };
}
