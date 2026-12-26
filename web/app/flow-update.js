// A newer version: a card at the top; installing is asked first.
import { $, el, button, confirmBox, tr, setText } from './ui.js';
import { call, post, fail, record, changed } from './store.js';

let found = null;
let dismissed = '';
let phase = 'offer';

export function offerUpdate(result) {
  found = result?.update_available ? result : null;
  changed();
}

export async function checkUpdateStatus() {
  try {
    offerUpdate(await call('update/status'));
  } catch (err) {
    console.warn('update', err.message);
  }
}

// The new core starts its own interface, so this window is closed by the program itself.
async function install() {
  const { latest } = found;
  if (!await confirmBox({ title: tr('updateTitle', { latest }), text: tr('updateText'), action: tr('updateAction') })) return;
  phase = 'working';
  changed();
  try {
    await post('update/apply');
    phase = 'restarting';
    record(tr('updateRestarting'));
  } catch (err) {
    phase = 'failed';
    found = { ...found, install_cmd: err.data?.install_cmd || found.install_cmd };
    fail('updateFailed', err);
  }
  changed();
}

export function mountUpdate() {
  const title = el('strong', { id: 'updateTitle' });
  const note = el('p', { className: 'muted' });
  const command = el('code', { className: 'mono' });
  const later = button('notNow', () => { dismissed = found.latest; changed(); });
  const apply = button('updateAction', install, { className: 'primary' });
  $('update').append(el('div', { className: 'grow' }, title, note, command), later, apply);

  return () => {
    const show = !!found && found.latest !== dismissed;
    $('update').hidden = !show;
    if (!show) return;
    setText(title, tr('updateFound', { latest: found.latest }));
    setText(note, tr(`update_${phase}`));
    command.hidden = phase !== 'failed';
    setText(command, found.install_cmd || '');
    later.hidden = phase === 'working' || phase === 'restarting';
    apply.hidden = later.hidden;
  };
}
