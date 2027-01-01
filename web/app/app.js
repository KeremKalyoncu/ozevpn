// Start of the interface: builds the screens, then keeps them fed.
import { $, translate, setLanguage, language } from './ui.js';
import { view, subscribe, refresh, refreshSlow, every, togglePower, fail } from './store.js';
import { mountHero, updateHero } from './hero.js';
import { mountSimple, updateSimple, closeMenu } from './simple.js';
import { applyTheme, watchView, setView } from './prefs.js';
import { openSettings } from './settings.js';
import { mountAdvanced, updateAdvanced } from './advanced.js';
import { openRescue } from './flow-site.js';
import { openTest } from './flow-test.js';
import { mountUpdate, checkUpdateStatus } from './flow-update.js';
import { openWizard } from './wizard.js';

let updateCard = () => {};

function update() {
  const wanted = view.config?.language === 'en' ? 'en' : 'tr';
  if (view.config && wanted !== language() && !document.querySelector('dialog[open]')) {
    setLanguage(wanted);
    translate();
  }
  updateHero();
  updateCard();
  updateSimple();
  updateAdvanced();
}

function showView(name) {
  closeMenu();
  for (const node of document.querySelectorAll('[data-view]')) node.hidden = node.dataset.view !== name;
  // The same status block is a big lynx in the simple view and a thin bar in the advanced one.
  document.body.classList.toggle('advanced', name === 'advanced');
  for (const node of document.querySelectorAll('[data-show]')) node.setAttribute('aria-pressed', node.dataset.show === name);
  updateAdvanced();
}

// Alt+letter works everywhere; e.code keeps it the same key on a Turkish layout. "/" opens the
// site rescue unless the user is typing.
const shortcuts = { KeyC: togglePower, KeyT: openTest };
document.addEventListener('keydown', (e) => {
  if (e.repeat || e.ctrlKey || e.metaKey || document.querySelector('dialog[open]')) return;
  const typing = e.target.closest('input:not([type=checkbox]):not([type=radio]), textarea, select');
  const action = e.altKey ? shortcuts[e.code] : e.key === '/' && !typing ? openRescue : null;
  if (action) {
    e.preventDefault();
    action();
  }
});

// Windows and menus opened from the keyboard appear at once; only a pointer gets the motion.
for (const [type, input] of [['keydown', 'key'], ['pointerdown', 'pointer']]) {
  document.addEventListener(type, () => { document.documentElement.dataset.input = input; }, true);
}

applyTheme();
translate();
mountHero();
updateCard = mountUpdate();
$('openRescue').onclick = openRescue;
$('openTest').onclick = openTest;
mountSimple();
mountAdvanced();
for (const node of document.querySelectorAll('[data-show]')) node.onclick = () => setView(node.dataset.show);
$('gear').onclick = () => openSettings();
watchView(showView);
subscribe(update);

update();
await refreshSlow();
await refresh();
// Only a first run: finishing or skipping the wizard records setup_completed in the core.
if (view.config && !view.config.setup_completed) openWizard().catch((err) => fail('actionFailed', err));
every(2000, refresh);
every(5000, refreshSlow);
await checkUpdateStatus();
every(3600000, checkUpdateStatus);
