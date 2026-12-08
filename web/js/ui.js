import { $, els, state } from './state.js';
import { nowStamp } from './helpers.js';
import { getLang, t } from './i18n.js';

export function setUseIcon(svgEl, iconId) {
  if (!svgEl) return;
  const useEl = svgEl.querySelector('use');
  if (useEl) useEl.setAttribute('href', '#' + iconId);
}

export function createSVGIcon(iconId, cls = 'ico') {
  const ns = 'http://www.w3.org/2000/svg';
  const svg = document.createElementNS(ns, 'svg');
  svg.setAttribute('class', cls);
  svg.setAttribute('aria-hidden', 'true');
  const use = document.createElementNS(ns, 'use');
  use.setAttribute('href', '#' + iconId);
  svg.appendChild(use);
  return svg;
}

export function addLog(msg) {
  if (!els.logBox) return;
  const div = document.createElement('div');
  div.className = 'log-line';
  const text = String(msg || '');
  const locale = getLang() === 'en' ? 'en-US' : 'tr-TR';
  div.textContent = /^\[\d{2}:\d{2}:\d{2}\]/.test(text) ? text : `[${nowStamp(locale)}] ${text}`;
  els.logBox.appendChild(div);
  while (els.logBox.children.length > 200) {
    els.logBox.removeChild(els.logBox.firstChild);
  }
  els.logBox.scrollTop = els.logBox.scrollHeight;
}

const activeToasts = new Map();

export function showToast(msg, kind = 'info', dedupeKey = '') {
  if (!els.toastStack || !msg) return;
  const key = dedupeKey || `${kind}:${msg}`;
  if (activeToasts.has(key)) {
    const existing = activeToasts.get(key);
    existing.msgEl.textContent = msg;
    existing.resetTimer();
    return;
  }
  while (els.toastStack.children.length >= 3) {
    const oldest = els.toastStack.firstElementChild;
    if (oldest && oldest.dataset.toastKey) {
      const entry = activeToasts.get(oldest.dataset.toastKey);
      if (entry) entry.dismiss();
      else oldest.remove();
    } else break;
  }
  const toast = document.createElement('div');
  toast.className = `toast ${kind}`;
  toast.dataset.toastKey = key;
  toast.setAttribute('role', kind === 'error' ? 'alert' : 'status');
  const iconId = kind === 'ok' ? 'ico-check' : kind === 'error' ? 'ico-alert' : 'ico-shield';
  const ico = createSVGIcon(iconId, 'ico toast-ico');
  const msgEl = document.createElement('span');
  msgEl.className = 'toast-msg';
  msgEl.textContent = msg;
  const closeBtn = document.createElement('button');
  closeBtn.type = 'button';
  closeBtn.className = 'toast-close';
  closeBtn.setAttribute('aria-label', t('toast.closeAria'));
  closeBtn.appendChild(createSVGIcon('ico-x', 'ico ico-xs'));
  let timer = null;
  const dismiss = () => {
    if (timer) clearTimeout(timer);
    activeToasts.delete(key);
    toast.remove();
  };
  const resetTimer = () => {
    if (timer) clearTimeout(timer);
    if (kind !== 'error') {
      timer = setTimeout(dismiss, 3800);
    }
  };
  closeBtn.addEventListener('click', dismiss);
  toast.addEventListener('mouseenter', () => { if (timer) clearTimeout(timer); });
  toast.addEventListener('mouseleave', resetTimer);
  toast.addEventListener('focusin', () => { if (timer) clearTimeout(timer); });
  toast.addEventListener('focusout', resetTimer);
  toast.append(ico, msgEl, closeBtn);
  els.toastStack.appendChild(toast);
  activeToasts.set(key, { el: toast, msgEl, dismiss, resetTimer });
  resetTimer();
}

export function showInlineError(el, inputEl, msg) {
  if (el) {
    el.textContent = msg || '';
    el.classList.toggle('hidden', !msg);
  }
  if (inputEl) {
    if (msg) inputEl.setAttribute('aria-invalid', 'true');
    else inputEl.removeAttribute('aria-invalid');
  }
}

export function setToolsMenuOpen(open, restoreFocus = false) {
  if (!els.toolsMenu || !els.toolsMenuBtn) return;
  els.toolsMenu.classList.toggle('hidden', !open);
  els.toolsMenuBtn.setAttribute('aria-expanded', String(open));
  if (open) {
    const first = els.toolsMenu.querySelector('.menu-item:not([disabled])');
    if (first) first.focus();
  } else if (restoreFocus) {
    els.toolsMenuBtn.focus();
  }
}

export function applyTheme(theme, persist) {
  const th = theme === 'light' ? 'light' : 'dark';
  document.documentElement.dataset.theme = th;
  if (persist) {
    try { localStorage.setItem('ozevpn_theme', th); } catch {}
  }
  if (els.themeToggleBtn) {
    const isLight = th === 'light';
    setUseIcon(els.themeIcon, isLight ? 'ico-moon' : 'ico-sun');
    const lbl = t(isLight ? 'topbar.themeDark' : 'topbar.themeLight');
    els.themeToggleBtn.title = lbl;
    els.themeToggleBtn.setAttribute('aria-label', lbl);
    els.themeToggleBtn.setAttribute('aria-pressed', String(isLight));
  }
}

export function updateMaskButtonUI() {
  if (!els.maskIpBtn) return;
  if (els.maskIpLabel) els.maskIpLabel.textContent = t(state.maskSensitiveIP ? 'metrics.maskHidden' : 'metrics.maskHide');
  setUseIcon(els.maskIpIcon, state.maskSensitiveIP ? 'ico-eye-off' : 'ico-eye');
  els.maskIpBtn.setAttribute('aria-pressed', String(state.maskSensitiveIP));
}

export function updateLangButtonUI() {
  if (els.langLabel) els.langLabel.textContent = t('topbar.langLabel');
  if (els.langToggleBtn) {
    els.langToggleBtn.title = t('topbar.langTitle');
    els.langToggleBtn.setAttribute('aria-label', t('topbar.langTitle'));
  }
}

export function setAppInert(isInert) {
  if (els.appShell && 'inert' in els.appShell) {
    els.appShell.inert = isInert;
  }
}

export function getFocusableElements(container) {
  return Array.from(container.querySelectorAll(
    'button:not([disabled]), [href], input:not([disabled]), select:not([disabled]), textarea:not([disabled]), [tabindex]:not([tabindex="-1"])'
  )).filter((el) => el.offsetParent !== null && !el.closest('.hidden'));
}

export function openModal(overlayEl, triggerEl) {
  setToolsMenuOpen(false, false);
  const candidate = triggerEl || document.activeElement;
  if (candidate && candidate !== document.body && !candidate.classList?.contains('skip-link') && els.appShell?.contains(candidate)) {
    state.lastFocusedBeforeModal = candidate;
  } else {
    state.lastFocusedBeforeModal = els.powerBtn;
  }
  state.activeModal = overlayEl;
  overlayEl.classList.remove('hidden');
  setAppInert(true);
  const focusables = getFocusableElements(overlayEl);
  if (focusables.length > 0) {
    focusables[0].focus();
  } else {
    const card = overlayEl.querySelector('.wizard-card');
    if (card) card.focus();
  }
}

export function closeModal(overlayEl) {
  overlayEl.classList.add('hidden');
  if (state.activeModal === overlayEl) state.activeModal = null;
  const anyOpen = !els.wizardOverlay.classList.contains('hidden') || !els.confirmOverlay.classList.contains('hidden');
  if (!anyOpen) setAppInert(false);
  const target = (state.lastFocusedBeforeModal && !state.lastFocusedBeforeModal.classList?.contains('skip-link') && state.lastFocusedBeforeModal.offsetParent !== null)
    ? state.lastFocusedBeforeModal
    : els.powerBtn;
  if (target && typeof target.focus === 'function') {
    target.focus({ preventScroll: true });
  }
  state.lastFocusedBeforeModal = null;
}

export function askConfirm(title, desc, okLabel, triggerEl) {
  return new Promise((resolve) => {
    state.confirmResolve = resolve;
    els.confirmTitle.textContent = title;
    els.confirmDesc.textContent = desc;
    els.confirmOkBtn.textContent = okLabel || t('confirm.ok');
    openModal(els.confirmOverlay, triggerEl);
  });
}

export function finishConfirm(answer) {
  const r = state.confirmResolve;
  state.confirmResolve = null;
  closeModal(els.confirmOverlay);
  if (r) r(answer);
}

export function switchView(viewName, moveFocus = false, persist = true) {
  const navTabButtons = Array.from(document.querySelectorAll('.nav-tab[role="tab"]'));
  const btn = navTabButtons.find((b) => b.dataset.view === viewName) || navTabButtons[0];
  if (!btn) return;
  navTabButtons.forEach((b) => {
    const isSel = b === btn;
    b.classList.toggle('active', isSel);
    b.setAttribute('aria-selected', String(isSel));
    b.setAttribute('tabindex', isSel ? '0' : '-1');
    const panel = $('view-' + b.dataset.view);
    if (panel) {
      panel.classList.toggle('active', isSel);
      panel.hidden = !isSel;
    }
  });
  if (persist && btn.dataset.view) {
    try { sessionStorage.setItem('ozevpn_active_view', btn.dataset.view); } catch {}
  }
  if (moveFocus) btn.focus();
}

export function activateTab(btn, moveFocus, persist = true) {
  const tabButtons = Array.from(document.querySelectorAll('.tab[role="tab"]'));
  tabButtons.forEach((b) => {
    const isSel = b === btn;
    b.classList.toggle('active', isSel);
    b.setAttribute('aria-selected', String(isSel));
    b.setAttribute('tabindex', isSel ? '0' : '-1');
    const panel = $('tab-' + b.dataset.tab);
    if (panel) {
      panel.classList.toggle('active', isSel);
      panel.hidden = !isSel;
    }
  });
  if (persist && btn && btn.dataset.tab) {
    try { sessionStorage.setItem('ozevpn_active_tab', btn.dataset.tab); } catch {}
  }
  if (moveFocus) btn.focus();
}
