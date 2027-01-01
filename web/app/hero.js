// The status card both views share.
import { stateKind, duration } from './logic.js';
import { $, tr, setText, country } from './ui.js';
import { view, togglePower } from './store.js';
import { openDiagnosis } from './flow-connect.js';

let busy = false;

export function mountHero() {
  $('why').onclick = openDiagnosis;
  $('power').onclick = async (e) => {
    if (e?.detail >= 2) return;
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
  const power = $('power');
  power.className = 'lynx ' + kind;
  power.disabled = !known || (busy && kind !== 'wait');
  // The lynx is the button, so its name says what a press will do now.
  power.setAttribute('aria-label', tr({ on: 'disconnect', wait: 'cancel', err: 'retry', off: 'connect' }[kind]));
  setText($('state'), !view.reachable ? tr('unreachable')
    : known ? tr(kind === 'on' ? 'onTitle' : kind) : tr('loading'));
  // The line under the state when connected changes every minute, so it stays out of the live region.
  setText($('detail'), known && kind !== 'on' ? tr(kind + 'Detail') : '');
  $('why').hidden = kind !== 'err';
  const loc = view.trace?.loc;
  setText($('meta'), kind === 'on'
    ? [loc && tr('via', { country: country(loc) }), tr('time', duration(view.status.uptime_sec))].filter(Boolean).join(', ') : '');
}
