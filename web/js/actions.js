import { els, state } from './state.js';
import { cleanAppName, cleanClientDomain, maskLanAddr, nowStamp, scrubDiagnosticText } from './helpers.js';
import { addLog, askConfirm, closeModal, openModal, setToolsMenuOpen, showInlineError, showToast } from './ui.js';
import { api, commitConfig, setOfflineState } from './api.js';
import { loadExitCountries, loadServices, refreshRunningServices, renderConfig, renderExitCountry, renderInstall, renderNetInfo, renderProbeSummary, renderStatus, syncWizardChoicesUI } from './render.js';
import { getLang, t } from './i18n.js';

export function maybeTrace(force) {
  if (!force && Date.now() - state.traceAt < 30000) return;
  state.traceAt = Date.now();
  void refreshExitTrace();
}

export async function refreshStatus(force) {
  if (state.appShuttingDown || state.relaunchingAdmin || (state.busy && !force)) return;
  if (state.statusInFlight && !force) return;
  state.statusInFlight = true;
  const seq = ++state.statusSeq;
  try {
    const fresh = await api('/api/status', {}, 6000);
    if (seq !== state.statusSeq || state.appShuttingDown || state.relaunchingAdmin) return;
    state.engineStatus = fresh;
    if (state.consecutiveStatusFails > 0) {
      state.consecutiveStatusFails = 0;
      setOfflineState(false);
      addLog(t('msg.reconnected'));
      showToast(t('msg.reconnected'), 'ok', 'online');
    }
    renderStatus();
  } catch (err) {
    if (seq !== state.statusSeq || state.appShuttingDown || state.relaunchingAdmin) return;
    state.consecutiveStatusFails++;
    if (state.consecutiveStatusFails === 1) addLog(t('msg.statusErr', { err: err.message }));
    if (state.consecutiveStatusFails >= 2) setOfflineState(true);
  } finally {
    state.statusInFlight = false;
  }
}

export function startPolling() {
  if (state.pollTimer) clearInterval(state.pollTimer);
  state.pollTimer = setInterval(() => {
    if (document.hidden) return;
    void refreshStatus(false);
    // The "open" marks are only on the home view; no process snapshots while it is not shown.
    if (!document.getElementById('view-home')?.hidden) void refreshRunningServices();
  }, 5000);
}

export async function refreshNetInfo() {
  try {
    state.lastNetInfo = await api('/api/netinfo', {}, 10000);
    renderNetInfo();
  } catch {
    if (!state.maskSensitiveIP) {
      els.modemHint.textContent = t('netinfo.failed');
      els.modemHint.title = t('netinfo.failedTitle');
    }
  }
}

export async function refreshExitTrace() {
  if (state.appConfig && state.appConfig.disable_startup_net_probe) return;
  try {
    const tr = await api('/api/trace', {}, 9000);
    if (tr && tr.ip) {
      const locale = getLang() === 'en' ? 'en-US' : 'tr-TR';
      state.lastProbeReport = { timestamp: nowStamp(locale), via_proxy: !!(state.engineStatus && state.engineStatus.running), trace: tr };
      renderProbeSummary();
    }
  } catch {}
}

export async function togglePower() {
  if (state.busy) return;
  state.busy = true;
  els.powerBtn.disabled = true;
  let connectedNow = false;
  try {
    const isRunning = state.engineStatus && state.engineStatus.running;
    if (isRunning) {
      addLog(t('msg.stopping'));
      await api('/api/disconnect', { method: 'POST' }, 20000);
      if (els.coloBadge) els.coloBadge.textContent = '—';
      if (els.nodeExitVal) els.nodeExitVal.textContent = '—';
      addLog(t('msg.disconnectedLog'));
      showToast(t('msg.disconnectedToast'), 'info', 'power');
    } else {
      els.powerBtn.className = 'power-btn connecting';
      if (els.cockpitHero) els.cockpitHero.dataset.state = 'connecting';
      if (els.routeSchematic) els.routeSchematic.dataset.state = 'connecting';
      els.statusText.textContent = t('status.connecting');
      els.statusSub.textContent = t('status.connectingWarp');
      addLog(t('msg.starting'));
      const res = await api('/api/connect', { method: 'POST' }, 60000);
      (res.logs || []).forEach(addLog);
      connectedNow = true;
      showToast(t('msg.connectedToast'), 'ok', 'power');
    }
  } catch (err) {
    addLog('Hata: ' + err.message);
    showToast(t('msg.connectErr', { err: err.message }), 'error', 'power-err');
  } finally {
    state.busy = false;
    els.powerBtn.disabled = false;
    await refreshStatus(true);
    if (connectedNow) void refreshExitTrace();
  }
}

export async function runProbe() {
  els.probeBtn.disabled = true;
  const origLabel = els.probeBtn.querySelector('span');
  if (origLabel) origLabel.textContent = t('sites.measuring');
  els.probeGrid.replaceChildren();
  const loading = document.createElement('div');
  loading.className = 'probe-empty';
  loading.textContent = t('sites.probeRunning');
  els.probeGrid.appendChild(loading);
  try {
    const rep = await api('/api/probe', {}, 25000);
    state.lastProbeReport = rep;
    renderProbeSummary();
    els.probeGrid.replaceChildren();
    let okCount = 0;
    (rep.targets || []).forEach((item) => {
      if (item.reachable) okCount++;
      const card = document.createElement('div');
      card.className = 'probe-item ' + (item.reachable ? 'ok' : 'fail');
      const top = document.createElement('div');
      top.className = 'probe-top';
      const nameSpan = document.createElement('span');
      nameSpan.textContent = item.name || '';
      const msSpan = document.createElement('span');
      msSpan.className = 'probe-ms mono';
      msSpan.textContent = item.reachable ? `${item.latency_ms} ms` : t('probe.blocked');
      top.append(nameSpan, msSpan);
      const bar = document.createElement('div');
      bar.className = 'probe-bar';
      const fill = document.createElement('div');
      const pct = item.reachable ? Math.max(8, Math.min(100, Math.round((item.latency_ms / 800) * 100))) : 100;
      fill.className = 'probe-bar-fill' + (!item.reachable ? ' fail' : item.latency_ms > 350 ? ' warn' : '');
      fill.style.width = `${pct}%`;
      bar.appendChild(fill);
      const errDiv = document.createElement('div');
      errDiv.className = 'probe-err';
      errDiv.textContent = item.reachable ? `HTTP ${item.status_code}` : (item.error || t('probe.unreachable'));
      card.append(top, bar, errDiv);
      els.probeGrid.appendChild(card);
    });
    showToast(t('probe.doneToast', { ok: okCount, total: (rep.targets || []).length }), okCount > 0 ? 'ok' : 'error', 'probe');
  } catch (err) {
    els.probeGrid.replaceChildren();
    const errBox = document.createElement('div');
    errBox.className = 'probe-empty';
    errBox.textContent = t('probe.errText', { err: err.message });
    els.probeGrid.appendChild(errBox);
    showToast(t('probe.errToast', { err: err.message }), 'error', 'probe');
  } finally {
    els.probeBtn.disabled = false;
    if (origLabel) origLabel.textContent = t('sites.probeBtn');
  }
}

export async function runSpeedTest() {
  els.speedBtn.disabled = true;
  const sp = els.speedBtn.querySelector('span');
  if (sp) sp.textContent = t('sites.measuring');
  try {
    const s = await api('/api/speedtest', {}, 30000);
    if (s.error) {
      els.traceSummary.textContent = t('speed.errToast', { err: s.error });
      showToast(t('speed.errToast', { err: s.error }), 'error', 'speed');
    } else {
      const mode = t(s.via_proxy ? 'probe.viaTunnel' : 'probe.viaDirect');
      const locale = getLang() === 'en' ? 'en-US' : 'tr-TR';
      const ts = nowStamp(locale);
      if (els.speedStrip) {
        els.speedStrip.classList.remove('hidden');
        els.speedMbps.textContent = `${s.download_mbps} Mbps`;
        els.speedPing.textContent = `${s.ping_ms} ms`;
        els.speedJitter.textContent = `${s.jitter_ms} ms`;
        els.speedPath.textContent = mode;
      }
      els.traceSummary.textContent = t('speed.summary', { mode, mbps: s.download_mbps, ping: s.ping_ms, jitter: s.jitter_ms, ts });
      addLog(t('speed.log', { mode, mbps: s.download_mbps, ping: s.ping_ms, jitter: s.jitter_ms }));
      showToast(t('speed.toast', { mbps: s.download_mbps, ping: s.ping_ms }), 'ok', 'speed');
    }
  } catch (err) {
    els.traceSummary.textContent = t('speed.errToast', { err: err.message });
    addLog(t('speed.errToast', { err: err.message }));
    showToast(t('speed.errToast', { err: err.message }), 'error', 'speed');
  } finally {
    els.speedBtn.disabled = false;
    if (sp) sp.textContent = t('sites.speedBtn');
  }
}

export async function saveCustomServer() {
  const val = els.customServerInput.value.trim();
  if (!val) {
    showInlineError(els.customServerErr, els.customServerInput, t('msg.customEmptyErr'));
    return;
  }
  showInlineError(els.customServerErr, els.customServerInput, '');
  els.saveServerBtn.disabled = true;
  els.saveServerBtn.textContent = t('net.saving');
  try {
    const ok = await commitConfig((cfg) => { cfg.custom_server = val; }, t('msg.customSaved'));
    if (ok) els.customServerInput.value = '';
    else showInlineError(els.customServerErr, els.customServerInput, t('msg.customSaveErr'));
  } finally {
    els.saveServerBtn.disabled = false;
    els.saveServerBtn.textContent = t('net.saveBtn');
  }
}

export async function runRescueTest() {
  const dom = els.rescueInput.value.trim();
  if (!dom) {
    els.rescueInput.setAttribute('aria-invalid', 'true');
    els.rescueResult.textContent = t('rescue.emptyTest');
    els.rescueInput.focus();
    return;
  }
  els.rescueInput.removeAttribute('aria-invalid');
  els.rescueTestBtn.disabled = true;
  els.rescueAddBtn.disabled = true;
  els.rescueTestBtn.textContent = t('sites.rescueTesting');
  els.rescueResult.textContent = t('rescue.testingMsg');
  try {
    const r = await api('/api/rescue', { method: 'POST', body: JSON.stringify({ domain: dom, add_to_eu: false }) }, 40000);
    const routeName = (id) => (id === 'none' ? t('rescue.none') : t(`svc.route.${id}`));
    const parts = (r.paths || []).map((p) => `${routeName(p.path)}: ${p.reachable ? 'OK ' + p.latency_ms + ' ms' : p.path_down ? t('rescue.pathDown') : `${t('probe.blocked')} (${p.error || 'Error'})`}`);
    els.rescueResult.textContent = `${r.domain} → ${parts.join(' | ')} (${t('rescue.rec', { rec: routeName(r.recommended) })})`;
  } catch (err) {
    els.rescueResult.textContent = t('probe.errText', { err: err.message });
  } finally {
    els.rescueTestBtn.disabled = false;
    els.rescueAddBtn.disabled = false;
    els.rescueTestBtn.textContent = t('sites.rescueTest');
  }
}

export async function runRescueAdd() {
  const dom = els.rescueInput.value.trim();
  if (!dom) {
    els.rescueInput.setAttribute('aria-invalid', 'true');
    els.rescueResult.textContent = t('rescue.emptyAdd');
    els.rescueInput.focus();
    return;
  }
  els.rescueInput.removeAttribute('aria-invalid');
  els.rescueTestBtn.disabled = true;
  els.rescueAddBtn.disabled = true;
  els.rescueAddBtn.textContent = t('sites.rescueAdding');
  try {
    const r = await api('/api/rescue', { method: 'POST', body: JSON.stringify({ domain: dom, add_to_eu: true }) }, 25000);
    state.appConfig = r.config;
    renderConfig();
    els.rescueInput.value = '';
    els.rescueResult.textContent = t('rescue.addedMsg', { domain: r.domain, msg: r.message });
    addLog(`${r.domain} → ${r.message}`);
    showToast(t('rescue.addedToast', { domain: r.domain }), 'ok', 'rescue');
  } catch (err) {
    els.rescueResult.textContent = err.message;
    showToast(t('rescue.addErrToast', { err: err.message }), 'error');
  } finally {
    els.rescueTestBtn.disabled = false;
    els.rescueAddBtn.disabled = false;
    els.rescueAddBtn.textContent = t('sites.rescueAdd');
  }
}

export async function addCustomDomain(kind) {
  const isBypass = kind === 'bypass';
  const input = isBypass ? els.customBypassInput : els.customTunnelInput;
  const errEl = isBypass ? els.bypassErr : els.tunnelErr;
  const btn = isBypass ? els.addBypassBtn : els.addTunnelBtn;
  const rawVal = input.value.trim();
  if (!rawVal) {
    showInlineError(errEl, input, t('domain.emptyErr'));
    input.focus();
    return;
  }
  const val = cleanClientDomain(rawVal);
  if (!val) {
    showInlineError(errEl, input, t('domain.invalidErr'));
    input.focus();
    return;
  }
  const existing = isBypass ? (state.appConfig && state.appConfig.custom_bypass || []) : (state.appConfig && state.appConfig.custom_tunnel || []);
  if (existing.includes(val)) {
    showInlineError(errEl, input, t('domain.dupErr', { val }));
    input.focus();
    return;
  }
  showInlineError(errEl, input, '');
  btn.disabled = true;
  btn.textContent = t('sites.addingBtn');
  try {
    const ok = await commitConfig((cfg) => {
      if (isBypass) cfg.custom_bypass = [...(cfg.custom_bypass || []), val];
      else cfg.custom_tunnel = [...(cfg.custom_tunnel || []), val];
    }, t('domain.added', { val }), true);
    if (ok) input.value = '';
    else showInlineError(errEl, input, t('domain.saveErr'));
  } finally {
    btn.disabled = false;
    btn.textContent = t('sites.addBtn');
  }
}

export async function addBypassApp() {
  const input = els.customBypassAppInput;
  const errEl = els.bypassAppErr;
  const btn = els.addBypassAppBtn;
  if (!input || !btn) return;
  const rawVal = input.value.trim();
  if (!rawVal) {
    showInlineError(errEl, input, t('sites.appEmptyErr'));
    input.focus();
    return;
  }
  const val = cleanAppName(rawVal);
  if (!val) {
    showInlineError(errEl, input, t('sites.appInvalidErr'));
    input.focus();
    return;
  }
  const existing = (state.appConfig && state.appConfig.custom_bypass_apps) || [];
  if (existing.includes(val)) {
    showInlineError(errEl, input, t('sites.appDupErr', { val }));
    input.focus();
    return;
  }
  showInlineError(errEl, input, '');
  btn.disabled = true;
  btn.textContent = t('sites.addingBtn');
  try {
    const ok = await commitConfig((cfg) => {
      cfg.custom_bypass_apps = [...(cfg.custom_bypass_apps || []), val];
    }, t('sites.appAdded', { val }), true);
    if (ok) input.value = '';
    else showInlineError(errEl, input, t('sites.appSaveErr'));
  } finally {
    btn.disabled = false;
    btn.textContent = t('sites.addBtn');
  }
}

export async function copyDiagnostics() {
  setToolsMenuOpen(false, false);
  let hz = {};
  try { hz = await api('/api/healthz', {}, 4000); } catch {}
  const rawLogs = (els.logBox ? els.logBox.textContent : '').trim().split('\n').slice(-15).map(scrubDiagnosticText).join('\n');
  const st = state.engineStatus || {};
  const cfg = state.appConfig || {};
  const report = [
    '```text',
    `OzeVPN Diagnostic · commit=${hz.build_commit || 'dev'} date=${hz.build_date || 'unknown'}`,
    `State=${st.state || 'unknown'} AdminTUN=${!!st.is_admin} NativeWG=${!!st.warp_native_wg} SingBox=${!!st.singbox_alive} Tor=${!!st.tor_alive}`,
    `Profile=${cfg.engine_profile || '-'} Mode=${cfg.mode || '-'} AdBlock=${!!cfg.ad_block_speed} KillSwitch=${!!cfg.kill_switch} LANShare=${!!st.lan_share_active}`,
    '--- Last Logs (Redacted) ---',
    rawLogs || '(empty)',
    '```',
  ].join('\n');
  try {
    await navigator.clipboard.writeText(report);
    showToast(t('msg.diagCopied'), 'ok', 'diag');
  } catch {
    showToast(t('msg.diagCopyFail'), 'error', 'diag');
  }
}

export async function waitForAdminTakeover(successToast) {
  state.relaunchingAdmin = true;
  setOfflineState(false);
  els.statusSub.textContent = t('msg.adminSwitchWait');
  let switched = false;
  for (let i = 0; i < 32; i++) {
    await new Promise((r) => setTimeout(r, 500));
    try {
      const st = await api('/api/status', {}, 2500);
      if (st && st.is_admin) {
        state.engineStatus = st;
        switched = true;
        break;
      }
    } catch {}
  }
  state.relaunchingAdmin = false;
  state.consecutiveStatusFails = 0;
  setOfflineState(false);
  try { state.installStatus = await api('/api/install/status', {}, 5000); } catch {}
  if (switched) {
    renderStatus();
    renderInstall();
    const msg = successToast || t('msg.adminReady');
    addLog(msg);
    showToast(msg, 'ok', 'admin-tun');
  } else {
    await refreshStatus(true);
    renderInstall();
    addLog(t('msg.adminUnverified'));
  }
}

export async function triggerAdminRelaunch(installTask) {
  if (state.relaunchingAdmin) return;
  state.relaunchingAdmin = true;
  if (els.relaunchAdminBtn) els.relaunchAdminBtn.disabled = true;
  if (els.setupAdminTaskBtn) els.setupAdminTaskBtn.disabled = true;
  const lbl = els.relaunchAdminBtn ? els.relaunchAdminBtn.querySelector('.btn-label') : null;
  if (lbl) lbl.textContent = t('topbar.adminWaiting');
  setOfflineState(false);
  addLog(t('msg.adminPrompt'));
  try {
    await api('/api/relaunch-admin', {
      method: 'POST',
      body: JSON.stringify({ install_task: !!installTask, autoconnect: false }),
    }, 60000);
    if (lbl) lbl.textContent = t('topbar.adminSwitching');
    addLog(t('msg.adminTakeover'));
    await waitForAdminTakeover(t(installTask ? 'msg.adminAutoReady' : 'msg.adminReady'));
  } catch (err) {
    state.relaunchingAdmin = false;
    addLog(t('msg.adminCancel', { err: err.message }));
    showToast(t('msg.adminCancelToast'), 'info');
    renderStatus();
  }
}

export function markUpdateAvailable(u) {
  if (els.checkUpdateLabel) els.checkUpdateLabel.textContent = t('tools.newVersion', { ver: u.latest });
}

export async function offerOneClickUpdate(u) {
  const manual = () => addLog(t('msg.updManual', { cmd: u.install_cmd }));
  if (state.updating) return;
  if (!await askConfirm(
    t('msg.updConfirmTitle', { latest: u.latest }),
    t('msg.updConfirmDesc'),
    t('msg.updConfirmOk'),
    els.checkUpdateBtn
  )) return manual();
  state.updating = true;
  showToast(t('msg.updDownloading', { latest: u.latest }), 'info', 'upd');
  try {
    const r = await api('/api/update/apply', { method: 'POST' }, 600000);
    addLog(r.message);
    for (const end = Date.now() + 120000; Date.now() < end;) {
      await new Promise((ok) => setTimeout(ok, 1500));
      try { if ((await (await fetch('/api/healthz')).json()).version === r.version) return location.reload(); } catch {}
    }
    throw new Error(t('msg.updTimeout'));
  } catch (e) {
    state.updating = false;
    addLog(t('msg.updFailLog', { err: e.message }));
    manual();
    showToast(t('msg.updFailToast', { err: e.message }), 'error', 'upd');
  }
}

export async function refreshUpdateStatus() {
  try {
    const u = await api('/api/update/status', {}, 5000);
    if (!u || !u.checked || !u.update_available || !u.latest) return;
    markUpdateAvailable(u);
    if (state.announcedUpdate === u.latest) return;
    state.announcedUpdate = u.latest;
    addLog(t('msg.updAvail', { latest: u.latest, current: u.current, url: u.release_url }));
    showToast(t('msg.updAvailToast', { latest: u.latest }), 'ok', 'upd');
  } catch {}
}

export function openWizard(triggerEl) {
  const isRes = state.installStatus && (state.installStatus.elevated_task_enabled || state.installStatus.resident_enabled);
  state.wizardInstallChoice = isRes
    ? 'resident_admin'
    : (state.appConfig && state.appConfig.setup_completed
      ? (state.appConfig.install_style === 'resident' ? 'resident_admin' : 'on_demand')
      : 'resident_admin');
  if (state.appConfig && state.appConfig.setup_completed && (state.appConfig.mode === 'full' || state.appConfig.mode === 'smart')) {
    state.wizardModeChoice = state.appConfig.mode;
  } else {
    state.wizardModeChoice = 'full';
  }
  showInlineError(els.wizardError, null, '');
  syncWizardChoicesUI();
  openModal(els.wizardOverlay, triggerEl);
}

export async function initApp() {
  try {
    [state.appConfig, state.installStatus] = await Promise.all([
      api('/api/config', {}, 10000),
      api('/api/install/status', {}, 10000),
    ]);
    setOfflineState(false);
    state.consecutiveStatusFails = 0;
    renderConfig();
    renderInstall();
    if (!state.appConfig.setup_completed && !state.activeModal) {
      openWizard(null);
    }
    void refreshNetInfo();
    void refreshUpdateStatus();
    void loadExitCountries();
    void loadServices();
    void syncConfigLanguage();
    await refreshStatus(true);
  } catch (err) {
    setOfflineState(true);
    addLog(t('msg.initErr', { err: err.message }));
  }
}

// syncConfigLanguage stores the panel language in the config, so tray notices use it too.
// It saves quietly and only when the two differ.
export async function syncConfigLanguage() {
  if (!state.appConfig || state.appConfig.language === getLang()) return;
  await commitConfig((cfg) => { cfg.language = getLang(); });
}

export { maskLanAddr };
