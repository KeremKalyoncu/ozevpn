// Advanced > Connection: mode, exit location, protection switches and what is going on now.
import { el, card, button, busy, switchRow, selectRow, confirmBox, toast, tr, country, setText, language } from './ui.js';
import { view, call, post, set, fail, record, refreshTrace, changed } from './store.js';
import { stateKind, formatBytes } from './logic.js';
import { openTest } from './flow-test.js';

const MODES = ['full', 'smart', 'pac', 'dpi'];
const MASK_KEY = 'ozevpn_ui_mask_ip';
const reload = { reload: true };

export function connectionTab(panel) {
  const radios = MODES.map((mode) => {
    const input = el('input', { type: 'radio', name: 'mode', value: mode });
    input.onchange = () => set('mode', mode, reload);
    return { input, node: el('label', { className: 'choice' }, input,
      el('span', {}, el('strong', { t: `mode_${mode}` }), el('small', { t: `mode_${mode}Desc` }))) };
  });

  let countries = [];
  let asked = false;
  let filled = '';
  const exit = selectRow('exitLabel', 'exitHint', [['', 'exitAuto']], async (code) => {
    if (code && !await confirmBox({
      title: tr('exitConfirmTitle', { country: country(code) }), text: tr('exitConfirmText'), action: tr('exitConfirmOk'),
    })) {
      exit.select.value = view.config?.tor_exit_country || '';
      return;
    }
    await set('tor_exit_country', code, reload);
  });
  const fillCountries = () => {
    const key = language() + countries.map((c) => c.code).join();
    if (key === filled) return;
    filled = key;
    exit.fill([['', 'exitAuto'], ...countries.map((c) => [c.code, null,
      c.speed === 'slow' ? `${country(c.code)} (${tr('exitSlow')})` : country(c.code)])]);
  };

  const ip = el('p', { className: 'muted' });
  const masked = () => localStorage.getItem(MASK_KEY) === '1';
  const mask = button('ipHide', () => {
    localStorage.setItem(MASK_KEY, masked() ? '0' : '1');
    changed();
  });
  const identity = button('newIp', () => busy(identity, async () => {
    try {
      await post('new-identity');
      record(tr('newIpDone'));
      toast('ok', tr('newIpDone'));
      await refreshTrace();
    } catch (err) {
      fail('actionFailed', err);
    }
  }));

  const adBlock = switchRow('adBlockTitle', 'adBlockDesc', (on) => set('ad_block_speed', on, reload));
  const killSwitch = switchRow('killSwitchTitle', 'killSwitchDesc', (on) => set('kill_switch', on));
  const appNotify = switchRow('appNotifyTitle', 'appNotifyDesc', (on) => set('disable_app_notify', !on));

  const facts = el('dl', { className: 'facts' });

  panel.append(
    card('modeTitle', el('div', { role: 'radiogroup', className: 'choices', label: 'modeTitle' }, ...radios.map((r) => r.node))),
    card('exitTitle', exit.node, ip, el('div', { className: 'row end' }, mask, identity)),
    card('protectTitle', adBlock.node, killSwitch.node, appNotify.node),
    card('nowTitle', facts, el('div', { className: 'row end' }, button('testTitle', openTest))),
  );

  let shown = '';
  return () => {
    const config = view.config;
    const status = view.status;
    const kind = status && view.reachable ? stateKind(status) : 'off';
    for (const { input } of radios) {
      input.checked = config?.mode === input.value;
      input.disabled = !config;
    }
    if (!asked && config) {
      asked = true;
      call('tor/countries').then((r) => { countries = r.countries; changed(); }).catch((err) => { asked = false; console.warn(err.message); });
    }
    fillCountries();
    const custom = config?.engine_profile === 'custom';
    exit.set(config?.tor_exit_country || '', !config || custom);

    const trace = view.trace;
    mask.dataset.i18n = masked() ? 'ipShow' : 'ipHide';
    setText(mask, tr(mask.dataset.i18n));
    mask.setAttribute('aria-pressed', masked());
    setText(ip, trace?.ip
      ? tr('ipLine', { ip: masked() ? '•••.•••.•••.•••' : trace.ip, where: trace.loc ? country(trace.loc) : '—' })
      : tr('ipUnknown'));
    identity.disabled = kind !== 'on' || identity.classList.contains('busy');

    adBlock.set(config?.ad_block_speed, !config);
    killSwitch.set(config?.kill_switch, !config);
    appNotify.set(config && !config.disable_app_notify, !config);

    const rows = [
      ['factConnection', tr(kind)],
      ['factScope', kind === 'on' ? tr(status.is_admin && config?.mode !== 'pac' ? 'scopeSystem' : 'scopeBrowser') : '—'],
      ['factLayer', kind === 'on' && status.capture_layer ? status.capture_layer : '—'],
      ['factKill', tr(status?.kill_switch_active ? 'factKillOn' : config?.kill_switch ? 'factKillReady' : 'factKillOff')],
      ['factTraffic', kind === 'on' ? `↓ ${formatBytes(status.down_bps, language())}/s · ↑ ${formatBytes(status.up_bps, language())}/s` : '—'],
      ['factTotal', kind === 'on' ? `↓ ${formatBytes(status.total_down_bytes, language())} · ↑ ${formatBytes(status.total_up_bytes, language())}` : '—'],
    ];
    const key = JSON.stringify([rows, language()]);
    if (key !== shown) {
      shown = key;
      facts.replaceChildren(...rows.flatMap(([name, value]) => [el('dt', { textContent: tr(name) }), el('dd', { textContent: value })]));
    }
  };
}
