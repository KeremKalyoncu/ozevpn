// Start of the interface: builds the screens, then keeps them fed.
import { $, translate, setLanguage, language } from './ui.js';
import { view, subscribe, refresh, refreshSlow, every, togglePower } from './store.js';
import { mountHero, updateHero } from './hero.js';
import { mountSimple, updateSimple, closeMenu } from './simple.js';
import { applyTheme, watchView, setView } from './prefs.js';
import { openSettings } from './settings.js';
import { mountAdvanced, updateAdvanced } from './advanced.js';

function update() {
  const wanted = view.config?.language === 'en' ? 'en' : 'tr';
  if (view.config && wanted !== language() && !document.querySelector('dialog[open]')) {
    setLanguage(wanted);
    translate();
  }
  updateHero();
  updateSimple();
  updateAdvanced();
}

function showView(name) {
  closeMenu();
  for (const node of document.querySelectorAll('[data-view]')) node.hidden = node.dataset.view !== name;
  for (const node of document.querySelectorAll('[data-show]')) node.setAttribute('aria-pressed', node.dataset.show === name);
  updateAdvanced();
}

// Alt+letter works everywhere; e.code keeps it the same key on a Turkish layout.
const shortcuts = { KeyC: togglePower };
document.addEventListener('keydown', (e) => {
  if (e.altKey && !e.ctrlKey && shortcuts[e.code] && !document.querySelector('dialog[open]')) {
    e.preventDefault();
    shortcuts[e.code]();
  }
});

applyTheme();
translate();
mountHero();
mountSimple();
mountAdvanced();
for (const node of document.querySelectorAll('[data-show]')) node.onclick = () => setView(node.dataset.show);
$('gear').onclick = () => openSettings();
watchView(showView);
subscribe(update);

update();
await refreshSlow();
await refresh();
every(2000, refresh);
every(5000, refreshSlow);
