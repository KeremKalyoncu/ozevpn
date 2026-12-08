import { els, state } from './state.js';
import { addLog, showToast } from './ui.js';
import { t } from './i18n.js';

let renderConfigFn = () => {};
export function setRenderConfigHook(fn) {
  renderConfigFn = fn;
}

export function getSessionToken() {
  const m = document.querySelector('meta[name="ozevpn-token"]');
  return m ? (m.getAttribute('content') || '').trim() : '';
}

export async function api(path, opts = {}, timeoutMs = 15000) {
  const controller = new AbortController();
  const timer = setTimeout(() => controller.abort(), timeoutMs);
  try {
    const hdrs = { 'Content-Type': 'application/json', ...(opts.headers || {}) };
    const tok = getSessionToken();
    if (tok) hdrs['X-OzeVPN-Token'] = tok;
    const res = await fetch(path, { ...opts, headers: hdrs, signal: controller.signal });
    const raw = await res.text();
    let data = {};
    if (raw) {
      try {
        data = JSON.parse(raw);
      } catch {
        data = { error: res.ok ? '' : t('msg.apiBadResp') };
      }
    }
    if (!res.ok) {
      if (res.status === 429) {
        throw new Error(data.error || t('msg.apiRateLimit'));
      }
      throw new Error(data.error || t('msg.apiHttpErr', { status: res.status }));
    }
    return data;
  } catch (err) {
    if (err && err.name === 'AbortError') {
      throw new Error(t('msg.apiTimeout'));
    }
    throw err;
  } finally {
    clearTimeout(timer);
  }
}

export function setOfflineState(isOffline) {
  if (!els.offlineBanner) return;
  els.offlineBanner.classList.toggle('hidden', !isOffline);
  if (isOffline) {
    els.statusText.textContent = t('offline.title');
    els.statusSub.textContent = t('offline.sub');
  }
}

export async function saveConfig() {
  state.appConfig = await api('/api/config', {
    method: 'POST',
    body: JSON.stringify(state.appConfig),
  });
}

export async function commitConfig(mutator, logMsg, hotReload = false) {
  if (!state.appConfig) return false;
  const snapshot = JSON.parse(JSON.stringify(state.appConfig));
  try {
    mutator(state.appConfig);
    renderConfigFn();
    await saveConfig();
    renderConfigFn();
    if (logMsg) addLog(logMsg);
    if (hotReload && state.engineStatus && state.engineStatus.running) {
      try {
        const r = await api('/api/reload', { method: 'POST' }, 15000);
        const msg = r.message || t('msg.reloadOk');
        addLog(msg);
        showToast(msg, 'ok', 'hot-reload');
      } catch (rErr) {
        addLog(t('msg.reloadWarnLog', { err: rErr.message }));
        showToast(t('msg.reloadWarnToast', { err: rErr.message }), 'error');
      }
    } else if (logMsg) {
      showToast(logMsg, 'ok', 'config-save');
    }
    return true;
  } catch (err) {
    state.appConfig = snapshot;
    renderConfigFn();
    addLog(t('msg.cfgSaveErr', { err: err.message }));
    showToast(t('msg.cfgSaveErr', { err: err.message }), 'error');
    return false;
  }
}
