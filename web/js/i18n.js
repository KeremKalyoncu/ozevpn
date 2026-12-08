import { TR } from './i18n_tr.js';
import { EN } from './i18n_en.js';

export const TRANSLATIONS = { tr: TR, en: EN };

let currentLang = 'tr';
try {
  const saved = localStorage.getItem('ozevpn_lang');
  if (saved === 'en' || saved === 'tr') currentLang = saved;
} catch {}

export function getLang() {
  return currentLang;
}

export function setLang(lang, persist = true) {
  currentLang = lang === 'en' ? 'en' : 'tr';
  if (typeof document !== 'undefined' && document.documentElement) {
    document.documentElement.lang = currentLang;
  }
  if (persist) {
    try { localStorage.setItem('ozevpn_lang', currentLang); } catch {}
  }
  return currentLang;
}

export function t(key, vars = null) {
  const dict = TRANSLATIONS[currentLang] || TRANSLATIONS.tr;
  let str = dict[key] ?? TRANSLATIONS.tr[key] ?? key;
  if (vars) {
    for (const [k, v] of Object.entries(vars)) {
      str = str.replaceAll(`{${k}}`, String(v ?? ''));
    }
  }
  return str;
}

const regionDisplay = { tr: null, en: null };
export function regionName(code) {
  const upper = String(code || '').toUpperCase();
  const lang = currentLang;
  try {
    if (!regionDisplay[lang]) {
      regionDisplay[lang] = new Intl.DisplayNames([lang], { type: 'region' });
    }
    return regionDisplay[lang].of(upper) || upper;
  } catch {
    return upper;
  }
}

export function applyI18n(root = typeof document !== 'undefined' ? document : null) {
  if (!root) return;
  const ver = (typeof document !== 'undefined' && document.querySelector('.ver')?.textContent) || '';
  if (typeof document !== 'undefined') {
    document.documentElement.lang = currentLang;
    document.title = t('app.title', { ver: ver.trim() });
  }
  root.querySelectorAll('[data-i18n]').forEach((el) => {
    const key = el.getAttribute('data-i18n');
    if (key) el.textContent = t(key, { ver: ver.trim() });
  });
  root.querySelectorAll('[data-i18n-title]').forEach((el) => {
    const key = el.getAttribute('data-i18n-title');
    if (key) el.title = t(key);
  });
  root.querySelectorAll('[data-i18n-placeholder]').forEach((el) => {
    const key = el.getAttribute('data-i18n-placeholder');
    if (key) el.placeholder = t(key);
  });
  root.querySelectorAll('[data-i18n-aria]').forEach((el) => {
    const key = el.getAttribute('data-i18n-aria');
    if (key) el.setAttribute('aria-label', t(key));
  });
}
