// Access and speed test.
import { el, button, dialog, taskArea, tr, country, decimal } from './ui.js';
import { call, record } from './store.js';

export function openTest() {
  if (document.querySelector('dialog[open]')) return;
  const access = taskArea();
  const speed = taskArea();
  const start = () => {
    access.run('probeWorking', async () => {
      const report = await call('probe');
      const open = report.targets.filter((t) => t.reachable).length;
      record(tr('probeDone', { ok: open, total: report.targets.length }));
      const where = report.trace?.loc;
      return [
        el('p', {}, el('strong', { textContent: tr('probeDone', { ok: open, total: report.targets.length }) })),
        where ? el('p', { className: 'muted', textContent: tr('via', { country: country(where) }) }) : null,
        report.targets.length ? el('ul', { className: 'results' }, ...report.targets.map((t) => el('li', { className: t.reachable ? 'ok' : 'no' },
          el('span', { className: 'grow', textContent: t.name }),
          el('span', { textContent: t.reachable ? tr('opensIn', { ms: t.latency_ms }) : tr('noOpen') })))) : el('p', { t: 'probeEmpty' }),
      ];
    });
    speed.run('speedWorking', async () => {
      const r = await call('speedtest');
      if (r.error) throw new Error(r.error);
      const line = tr('speedLine', { mbps: decimal(r.download_mbps), ping: r.ping_ms, jitter: r.jitter_ms });
      record(line);
      return [el('p', {}, el('strong', { textContent: line })),
        el('p', { className: 'muted', t: r.via_proxy ? 'speedTunnel' : 'speedDirect' })];
    });
  };
  dialog('testTitle', 'flow', access.node, speed.node,
    el('div', { className: 'row end' }, button('testAgain', start, { autofocus: true }))).open();
  start();
}
