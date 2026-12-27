// Advanced > Log: what this window did, the network it sees and the repair tools.
import { el, card, button, busy, confirmBox, toast, tr, setText, language } from './ui.js';
import { view, history, call, post, fail, record, refresh, changed } from './store.js';
import { diagnosticReport } from './logic.js';
import { offerUpdate } from './flow-update.js';

export async function emergencyReset() {
  if (!await confirmBox({ title: tr('resetTitle'), text: tr('resetText'), action: tr('resetAction'), danger: true })) return false;
  try {
    await post('emergency-reset');
    record(tr('resetDone'));
    toast('ok', tr('resetDone'));
    await refresh();
    return true;
  } catch (err) {
    fail('actionFailed', err);
    return false;
  }
}

async function copyDiagnostics() {
  try {
    const health = await call('healthz');
    const report = diagnosticReport(health, view.status, view.config,
      history.map((e) => `${e.at.toISOString()} ${e.text}`));
    await navigator.clipboard.writeText(report);
    toast('ok', tr('diagCopied'));
  } catch (err) {
    fail('copyFailed', err);
  }
}

export function logTab(panel) {
  const net = el('dl', { className: 'facts' });
  const version = el('p', { className: 'muted' });
  const lines = el('ol', { className: 'log', role: 'log', label: 'logTitle', tabIndex: 0 });
  const check = button('checkUpdate', () => busy(check, async () => {
    try {
      const result = await call('update/check');
      const text = result.update_available ? tr('updateFound', { latest: result.latest }) : tr('updateNone', { current: result.current });
      record(text);
      toast('ok', text);
      offerUpdate(result);
    } catch (err) {
      fail('actionFailed', err);
    }
  }));

  panel.append(
    card('netTitle', net, version),
    card('toolsTitle', el('div', { className: 'row wrap' },
      button('copyDiag', copyDiagnostics), check, button('emergencyReset', emergencyReset))),
    card('logTitle', lines),
  );

  let data = null;
  let fetched = 0;
  let shown = '';
  return () => {
    // Network details change rarely; ask at most once a minute while this tab is open.
    if (view.reachable && Date.now() - fetched > 60000) {
      fetched = Date.now();
      Promise.all([call('netinfo'), call('healthz'), call('metrics')])
        .then(([info, health, metrics]) => { data = { info, health, metrics }; changed(); })
        .catch((err) => { fetched = 0; console.warn(err.message); });
    }
    const info = data?.info;
    const masked = localStorage.getItem('ozevpn_ui_mask_ip') === '1';
    const rows = [
      ['netModem', !info ? '…' : masked ? tr('masked') : info.modem_hint || '—'],
      ['netDns', !info ? '…' : masked ? tr('masked') : view.status?.running ? tr('dnsEncrypted') : (info.dns_servers || []).slice(0, 2).join(', ') || tr('automatic')],
      ['netIpv6', !info ? '…' : tr(info.ipv6_active ? 'open' : 'closed')],
    ];
    const key = JSON.stringify([rows, language(), history.length, history.at(-1)?.text]);
    if (data) {
      setText(version, tr('versionLine', {
        version: data.health.version, commit: data.health.build_commit || 'dev', connects: data.metrics.connects,
      }));
    }
    if (key === shown) return;
    shown = key;
    net.replaceChildren(...rows.flatMap(([name, value]) => [el('dt', { textContent: tr(name) }), el('dd', { textContent: value })]));
    lines.replaceChildren(...(history.length
      ? history.map((e) => el('li', { className: e.kind }, el('time', { textContent: e.at.toLocaleTimeString(language()) }), el('span', { textContent: e.text })))
      : [el('li', { className: 'muted', textContent: tr('logEmpty') })]));
    lines.scrollTop = lines.scrollHeight;
  };
}
