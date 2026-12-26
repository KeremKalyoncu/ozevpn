// The status card both views share.
import { stateKind, duration } from './logic.js';
import { $, tr, setText, country } from './ui.js';
import { view, togglePower } from './store.js';
import { openDiagnosis } from './flow-connect.js';

let busy = false;

export function mountHero() {
  $('why').onclick = openDiagnosis;
  $('power').onclick = async () => {
    const cancel = stateKind(view.status) === 'wait';
    if (busy && !cancel) return;
    busy = true;
    await togglePower();
    busy = false;
    updateHero();
  };
}

export function updateHero() {
  const known = view.status && view.reachable;
  const kind = known ? stateKind(view.status) : 'off';
  $('lynx').className = 'lynx ' + kind;
  setText($('state'), !view.reachable ? tr('unreachable') : known ? tr(kind) : tr('loading'));
  setText($('detail'), known ? tr(kind + 'Detail') : '');
  $('why').hidden = kind !== 'err';
  const loc = view.trace?.loc;
  setText($('meta'), kind === 'on'
    ? [loc && tr('via', { country: country(loc) }), tr('time', duration(view.status.uptime_sec))].filter(Boolean).join(', ') : '');
  const power = $('power');
  setText(power, tr({ on: 'disconnect', wait: 'cancel', err: 'retry', off: 'connect' }[kind]));
  power.classList.toggle('primary', kind === 'off' || kind === 'err');
  power.disabled = !known || (busy && kind !== 'wait');
}
