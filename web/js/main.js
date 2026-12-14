import { $, els, initElements, state } from './state.js';
import { maskLanAddr } from './helpers.js';
import { applyI18n, getLang, regionName, setLang, t } from './i18n.js';
import {
  activateTab,
  addLog,
  applyTheme,
  askConfirm,
  closeModal,
  finishConfirm,
  getFocusableElements,
  setToolsMenuOpen,
  showInlineError,
  showToast,
  switchView,
  updateLangButtonUI,
  updateMaskButtonUI,
} from './ui.js';
import { api, commitConfig, setRenderConfigHook } from './api.js';
import {
  buildServiceRows,
  showServiceNote,
  loadExitCountries,
  loadServices,
  renderConfig,
  renderExitCountry,
  renderInstall,
  renderNetInfo,
  renderProbeSummary,
  renderStatus,
  serviceDisplayName,
  setTraceHook,
  syncWizardChoicesUI,
} from './render.js';
import {
  addBypassApp,
  addCustomDomain,
  copyDiagnostics,
  initApp,
  markUpdateAvailable,
  maybeTrace,
  offerOneClickUpdate,
  openWizard,
  refreshStatus,
  refreshUpdateStatus,
  runProbe,
  runRescueAdd,
  runRescueTest,
  runSpeedTest,
  saveCustomServer,
  startPolling,
  syncConfigLanguage,
  togglePower,
  triggerAdminRelaunch,
  waitForAdminTakeover,
} from './actions.js';

initElements();
setRenderConfigHook(renderConfig);
setTraceHook(maybeTrace);

applyI18n();
applyTheme(document.documentElement.dataset.theme || 'dark', false);
updateMaskButtonUI();
updateLangButtonUI();
renderNetInfo();

window.addEventListener('error', (e) => {
  if (e && e.message) {
    addLog(t('msg.uiErr', { err: e.message }));
    showToast(t('msg.uiErr', { err: e.message }), 'error');
  }
});
window.addEventListener('unhandledrejection', (e) => {
  const reason = e && e.reason ? (e.reason.message || String(e.reason)) : 'Unknown error';
  addLog(t('msg.unhandledErr', { err: reason }));
  showToast(t('msg.unhandledErr', { err: reason }), 'error');
});

if (els.langToggleBtn) {
  els.langToggleBtn.addEventListener('click', () => {
    const next = getLang() === 'tr' ? 'en' : 'tr';
    setLang(next, true);
    applyI18n();
    updateLangButtonUI();
    updateMaskButtonUI();
    applyTheme(document.documentElement.dataset.theme || 'dark', false);
    renderNetInfo();
    renderProbeSummary();
    renderConfig();
    renderStatus();
    buildServiceRows();
    void loadExitCountries();
    void syncConfigLanguage();
  });
}

if (els.toolsMenuBtn && els.toolsMenu) {
  els.toolsMenuBtn.addEventListener('click', (e) => {
    e.stopPropagation();
    const isOpen = !els.toolsMenu.classList.contains('hidden');
    setToolsMenuOpen(!isOpen, false);
  });
  els.toolsMenu.addEventListener('keydown', (e) => {
    const items = Array.from(els.toolsMenu.querySelectorAll('.menu-item:not([disabled])'));
    const idx = items.indexOf(document.activeElement);
    if (e.key === 'Escape') {
      e.preventDefault();
      setToolsMenuOpen(false, true);
    } else if (e.key === 'ArrowDown') {
      e.preventDefault();
      items[(idx + 1) % items.length]?.focus();
    } else if (e.key === 'ArrowUp') {
      e.preventDefault();
      items[(idx - 1 + items.length) % items.length]?.focus();
    } else if (e.key === 'Home') {
      e.preventDefault();
      items[0]?.focus();
    } else if (e.key === 'End') {
      e.preventDefault();
      items[items.length - 1]?.focus();
    }
  });
  document.addEventListener('click', (e) => {
    if (els.toolsMenuWrap && !els.toolsMenuWrap.contains(e.target)) {
      if (!els.toolsMenu.classList.contains('hidden')) setToolsMenuOpen(false, false);
    }
  });
}

if (els.themeToggleBtn) {
  els.themeToggleBtn.addEventListener('click', () => {
    const next = document.documentElement.dataset.theme === 'light' ? 'dark' : 'light';
    applyTheme(next, true);
    showToast(t(next === 'light' ? 'topbar.themeLightToast' : 'topbar.themeDarkToast'), 'info', 'theme');
  });
}
if (window.matchMedia) {
  window.matchMedia('(prefers-color-scheme: light)').addEventListener('change', (e) => {
    let saved = null;
    try { saved = localStorage.getItem('ozevpn_theme'); } catch {}
    if (!saved) applyTheme(e.matches ? 'light' : 'dark', false);
  });
}

if (els.maskIpBtn) {
  els.maskIpBtn.addEventListener('click', () => {
    state.maskSensitiveIP = !state.maskSensitiveIP;
    try { localStorage.setItem('ozevpn_mask_ip', state.maskSensitiveIP ? '1' : '0'); } catch {}
    updateMaskButtonUI();
    renderNetInfo();
    renderProbeSummary();
    renderStatus();
    showToast(t(state.maskSensitiveIP ? 'metrics.maskOnToast' : 'metrics.maskOffToast'), 'info', 'ip-mask');
  });
}

document.addEventListener('keydown', (e) => {
  if (state.activeModal) {
    if (e.key === 'Escape') {
      e.preventDefault();
      if (state.activeModal === els.confirmOverlay) finishConfirm(false);
      else if (state.activeModal === els.wizardOverlay) closeModal(els.wizardOverlay);
      return;
    }
    if (e.key === 'Tab') {
      const focusables = getFocusableElements(state.activeModal);
      if (focusables.length === 0) return;
      const first = focusables[0];
      const last = focusables[focusables.length - 1];
      if (e.shiftKey) {
        if (document.activeElement === first || !state.activeModal.contains(document.activeElement)) {
          e.preventDefault();
          last.focus();
        }
      } else if (document.activeElement === last || !state.activeModal.contains(document.activeElement)) {
        e.preventDefault();
        first.focus();
      }
    }
    return;
  }
  const tag = (document.activeElement && document.activeElement.tagName || '').toLowerCase();
  const isTyping = tag === 'input' || tag === 'textarea' || tag === 'select';
  if (e.altKey && !e.ctrlKey && !e.metaKey && e.key.toLowerCase() === 'c') {
    e.preventDefault();
    void togglePower();
  } else if (e.altKey && !e.ctrlKey && !e.metaKey && e.key.toLowerCase() === 't') {
    e.preventDefault();
    switchView('sites');
    void runProbe();
  } else if (!isTyping && !e.ctrlKey && !e.altKey && !e.metaKey && e.key === '/' && els.rescueInput) {
    e.preventDefault();
    switchView('sites');
    els.rescueInput.focus();
  }
});

els.wizardOverlay.addEventListener('click', (e) => {
  if (e.target === els.wizardOverlay) closeModal(els.wizardOverlay);
});
els.confirmCancelBtn.addEventListener('click', () => finishConfirm(false));
els.confirmOkBtn.addEventListener('click', () => finishConfirm(true));
els.confirmOverlay.addEventListener('click', (e) => {
  if (e.target === els.confirmOverlay) finishConfirm(false);
});

document.addEventListener('visibilitychange', () => {
  if (!document.hidden) void refreshStatus(true);
});

els.wizardInstallChoices.addEventListener('click', (e) => {
  const btn = e.target.closest('.wizard-choice');
  if (!btn) return;
  state.wizardInstallChoice = btn.dataset.install;
  syncWizardChoicesUI();
});
els.wizardModeChoices.addEventListener('click', (e) => {
  const btn = e.target.closest('.wizard-choice');
  if (!btn) return;
  state.wizardModeChoice = btn.dataset.mode;
  syncWizardChoicesUI();
});
els.wizardSkipBtn.addEventListener('click', async () => {
  closeModal(els.wizardOverlay);
  if (state.appConfig && !state.appConfig.setup_completed) {
    await commitConfig((cfg) => { cfg.setup_completed = true; });
  }
});
els.wizardFinishBtn.addEventListener('click', async () => {
  els.wizardFinishBtn.disabled = true;
  els.wizardSkipBtn.disabled = true;
  const wantAdmin = state.wizardInstallChoice === 'resident_admin';
  els.wizardFinishBtn.textContent = t('wizard.finishing');
  showInlineError(els.wizardError, null, '');
  try {
    const res = await api('/api/install/setup', {
      method: 'POST',
      body: JSON.stringify({
        install_style: wantAdmin ? 'resident' : state.wizardInstallChoice,
        require_admin: wantAdmin,
        mode: state.wizardModeChoice,
        engine_profile: 'hybrid_eu',
        connect_now: true,
      }),
    }, 60000);
    state.appConfig = res.config;
    state.installStatus = res.install;
    renderConfig();
    renderInstall();
    (res.logs || []).forEach(addLog);
    closeModal(els.wizardOverlay);
    if (res.relaunching_admin) {
      await waitForAdminTakeover(t('msg.wizardAutoDone'));
    } else {
      await refreshStatus(true);
      showToast(t('msg.wizardDone'), 'ok', 'wizard');
    }
  } catch (err) {
    showInlineError(els.wizardError, null, t('msg.wizardErr', { err: err.message }));
    addLog(t('msg.wizardErr', { err: err.message }));
  } finally {
    els.wizardFinishBtn.disabled = false;
    els.wizardSkipBtn.disabled = false;
    els.wizardFinishBtn.textContent = t('wizard.finish');
  }
});
els.openWizardBtn.addEventListener('click', () => openWizard(els.toolsMenuBtn));

if (els.retryConnBtn) {
  els.retryConnBtn.addEventListener('click', async () => {
    els.retryConnBtn.disabled = true;
    els.retryConnBtn.textContent = t('offline.retrying');
    try {
      await initApp();
    } finally {
      els.retryConnBtn.disabled = false;
      els.retryConnBtn.textContent = t('offline.retry');
    }
  });
}

if (els.quitAppBtn) {
  els.quitAppBtn.addEventListener('click', async () => {
    setToolsMenuOpen(false, false);
    const running = !!(state.engineStatus && state.engineStatus.running);
    const desc = t(running ? 'msg.quitConfirmDescRunning' : 'msg.quitConfirmDescIdle');
    const ok = await askConfirm(t('msg.quitConfirmTitle'), desc, t('msg.quitConfirmOk'), els.toolsMenuBtn);
    if (!ok) return;
    els.quitAppBtn.disabled = true;
    state.appShuttingDown = true;
    if (state.pollTimer) clearInterval(state.pollTimer);
    try {
      addLog(t('msg.quitting'));
      await api('/api/shutdown', { method: 'POST' }, 8000);
      els.statusText.textContent = t('status.closedTitle');
      els.statusSub.textContent = t('status.closedSub');
      els.powerBtn.disabled = true;
      window.close();
    } catch (err) {
      state.appShuttingDown = false;
      startPolling();
      addLog(t('msg.quitErr', { err: err.message }));
      showToast(t('msg.quitErr', { err: err.message }), 'error');
      els.quitAppBtn.disabled = false;
    }
  });
}

els.toggleResidentBtn.addEventListener('click', async () => {
  const targetStyle = (state.installStatus && state.installStatus.resident_enabled) ? 'on_demand' : 'resident';
  els.toggleResidentBtn.disabled = true;
  const prevTxt = els.toggleResidentBtn.textContent;
  els.toggleResidentBtn.textContent = t('net.saving');
  try {
    const res = await api('/api/install/setup', {
      method: 'POST',
      body: JSON.stringify({
        install_style: targetStyle,
        mode: state.appConfig ? state.appConfig.mode : 'full',
        connect_now: false,
      }),
    }, 20000);
    state.appConfig = res.config;
    state.installStatus = res.install;
    renderInstall();
    const msg = t(targetStyle === 'resident' ? 'msg.residentEnabled' : 'msg.residentDisabled');
    addLog(msg);
    showToast(msg, 'ok', 'resident');
  } catch (err) {
    els.toggleResidentBtn.textContent = prevTxt;
    addLog(t('msg.installErr', { err: err.message }));
    showToast(t('msg.installErr', { err: err.message }), 'error');
  } finally {
    els.toggleResidentBtn.disabled = false;
  }
});

els.powerBtn.addEventListener('click', togglePower);
els.probeBtn.addEventListener('click', runProbe);
els.modeGrid.addEventListener('click', async (e) => {
  const row = e.target.closest('.mode-row');
  if (!row || !state.appConfig) return;
  const nextMode = row.dataset.mode;
  const names = {
    full: t('mode.nameFull'),
    smart: t('mode.nameSmart'),
    pac: t('mode.namePac'),
    dpi: t('mode.nameDpi'),
  };
  await commitConfig((cfg) => { cfg.mode = nextMode; }, t('mode.logSelected', { name: names[nextMode] || nextMode }), true);
});
els.engineProfileSelect.addEventListener('change', async () => {
  const nextProfile = els.engineProfileSelect.value;
  await commitConfig((cfg) => { cfg.engine_profile = nextProfile; }, t('msg.profileChanged', { val: nextProfile }));
});
els.protocolSelect.addEventListener('change', async () => {
  const nextProto = els.protocolSelect.value;
  await commitConfig((cfg) => { cfg.protocol = nextProto; }, t('msg.protoChanged', { val: nextProto }));
});
if (els.wgMtuSelect) {
  els.wgMtuSelect.addEventListener('change', async () => {
    const nextMTU = Number(els.wgMtuSelect.value) || 0;
    await commitConfig((cfg) => { cfg.wg_mtu = nextMTU; }, t('msg.mtuChanged', { val: nextMTU || 1280 }), true);
  });
}
els.dnsFamiliesSelect.addEventListener('change', async () => {
  const fam = els.dnsFamiliesSelect.value;
  await commitConfig((cfg) => { cfg.dns_families = fam; }, t('msg.dnsChanged', { val: els.dnsFamiliesSelect.selectedOptions[0].textContent }), true);
});
els.serviceRoutesList.addEventListener('change', async (e) => {
  const sel = e.target.closest('select[data-svc]');
  if (!sel) return;
  const id = sel.dataset.svc;
  const route = sel.value;
  const msg = t('msg.svcChanged', { name: serviceDisplayName(id), route: sel.selectedOptions[0].textContent });
  await commitConfig((cfg) => {
    const next = { ...(cfg.service_routes || {}) };
    if (route) next[id] = route;
    else delete next[id];
    cfg.service_routes = next;
  }, msg, true);
  showServiceNote(id);
});
els.serviceRoutesList.addEventListener('focusin', (e) => {
  const sel = e.target.closest('select[data-svc]');
  if (sel) showServiceNote(sel.dataset.svc);
});
els.appNotifyToggle.addEventListener('change', async () => {
  const enabled = els.appNotifyToggle.checked;
  els.appNotifyToggle.disabled = true;
  await commitConfig((cfg) => { cfg.disable_app_notify = !enabled; }, t('msg.appNotifyToggled', { state: t(enabled ? 'state.on' : 'state.off') }));
  els.appNotifyToggle.disabled = false;
});
els.serviceRoutesRetry.addEventListener('click', () => {
  state.servicesError = false;
  buildServiceRows();
  void loadServices();
});
els.saveServerBtn.addEventListener('click', saveCustomServer);
els.customServerInput.addEventListener('keydown', (e) => { if (e.key === 'Enter') void saveCustomServer(); });

if (els.adBlockToggle) {
  els.adBlockToggle.addEventListener('change', async () => {
    const nextVal = els.adBlockToggle.checked;
    els.adBlockToggle.disabled = true;
    await commitConfig((cfg) => { cfg.ad_block_speed = nextVal; }, t('msg.adblockToggled', { state: t(nextVal ? 'state.on' : 'state.off') }), true);
    els.adBlockToggle.disabled = false;
  });
}
if (els.torBridgeToggle) {
  els.torBridgeToggle.addEventListener('change', async () => {
    const nextVal = els.torBridgeToggle.checked;
    els.torBridgeToggle.disabled = true;
    await commitConfig((cfg) => { cfg.tor_bridge = nextVal; }, t('msg.torBridgeToggled', { state: t(nextVal ? 'state.bridgeOn' : 'state.off') }));
    els.torBridgeToggle.disabled = false;
  });
}
if (els.killSwitchToggle) {
  els.killSwitchToggle.addEventListener('change', async () => {
    const nextVal = els.killSwitchToggle.checked;
    els.killSwitchToggle.disabled = true;
    await commitConfig((cfg) => { cfg.kill_switch = nextVal; }, t('msg.ksToggled', { state: t(nextVal ? 'state.ksOn' : 'state.off') }));
    els.killSwitchToggle.disabled = false;
  });
}
if (els.shareLanToggle) {
  els.shareLanToggle.addEventListener('change', async () => {
    const nextVal = els.shareLanToggle.checked;
    els.shareLanToggle.disabled = true;
    await commitConfig((cfg) => {
      cfg.share_lan_proxy = nextVal;
      if (nextVal) cfg.block_lan = false;
    }, t('msg.shareLanToggled', { state: t(nextVal ? 'state.on' : 'state.off') }), true);
    els.shareLanToggle.disabled = false;
    renderStatus();
  });
}
if (els.copyLanBtn) {
  els.copyLanBtn.addEventListener('click', async () => {
    const addr = state.engineStatus && state.engineStatus.lan_share_addr;
    if (!addr) return;
    try {
      await navigator.clipboard.writeText(addr);
      showToast(t('msg.lanCopied', { addr: maskLanAddr(addr, state.maskSensitiveIP) }), 'ok', 'lan-copy');
    } catch {
      showToast(t('msg.lanCopyFail'), 'info', 'lan-copy');
    }
  });
}
if (els.copyDiagBtn) els.copyDiagBtn.addEventListener('click', copyDiagnostics);
if (els.checkUpdateBtn) {
  els.checkUpdateBtn.addEventListener('click', async () => {
    setToolsMenuOpen(false, false);
    showToast(t('msg.updChecking'), 'info', 'upd');
    try {
      const u = await api('/api/update/check', {}, 8000);
      if (u.update_available) {
        markUpdateAvailable(u);
        addLog(t('msg.updAvail', { latest: u.latest, current: u.current, url: u.release_url }));
        await offerOneClickUpdate(u);
      } else {
        addLog(t('msg.updCurrentLog', { current: u.current }));
        showToast(t('msg.updCurrentToast', { current: u.current }), 'ok', 'upd');
      }
    } catch (e) {
      showToast(t('msg.updCheckFail', { err: e.message }), 'error', 'upd');
    }
  });
}
if (els.blockLanToggle) {
  els.blockLanToggle.addEventListener('change', async () => {
    const nextVal = els.blockLanToggle.checked;
    els.blockLanToggle.disabled = true;
    await commitConfig((cfg) => { cfg.block_lan = nextVal; }, t('msg.blockLanToggled', { state: t(nextVal ? 'state.on' : 'state.off') }), true);
    els.blockLanToggle.disabled = false;
  });
}
if (els.autoUpdateToggle) {
  els.autoUpdateToggle.addEventListener('change', async () => {
    const enabled = els.autoUpdateToggle.checked;
    els.autoUpdateToggle.disabled = true;
    await commitConfig((cfg) => { cfg.disable_update_check = !enabled; }, t('msg.autoUpdateToggled', { state: t(enabled ? 'state.on' : 'state.off') }));
    els.autoUpdateToggle.disabled = false;
  });
}
if (els.disableNetProbeToggle) {
  els.disableNetProbeToggle.addEventListener('change', async () => {
    const nextVal = els.disableNetProbeToggle.checked;
    els.disableNetProbeToggle.disabled = true;
    await commitConfig((cfg) => { cfg.disable_startup_net_probe = nextVal; }, t('msg.netProbeToggled', { state: t(nextVal ? 'state.off' : 'state.on') }));
    els.disableNetProbeToggle.disabled = false;
  });
}
if (els.clearServerBtn) {
  els.clearServerBtn.addEventListener('click', async () => {
    els.clearServerBtn.disabled = true;
    try {
      state.appConfig = await api('/api/config', {
        method: 'POST',
        body: JSON.stringify({ ...state.appConfig, custom_server: '', clear_custom_server: true }),
      });
      renderConfig();
      addLog(t('msg.customCleared'));
      showToast(t('msg.customClearedToast'), 'info');
    } catch (err) {
      addLog(t('msg.customClearErr', { err: err.message }));
      showToast(t('msg.customClearErr', { err: err.message }), 'error');
    } finally {
      els.clearServerBtn.disabled = false;
    }
  });
}
if (els.newIpBtn) {
  els.newIpBtn.addEventListener('click', async () => {
    setToolsMenuOpen(false, false);
    if (!state.engineStatus || !state.engineStatus.running) {
      const msg = t('msg.newIpNeedConn');
      addLog(msg);
      showToast(msg, 'info', 'new-ip');
      return;
    }
    els.newIpBtn.disabled = true;
    showToast(t('msg.newIpWorking'), 'info', 'new-ip');
    try {
      const r = await api('/api/new-identity', { method: 'POST' }, 35000);
      const msg = r.message || t('msg.newIpDone');
      addLog(msg);
      showToast(msg, 'ok', 'new-ip');
    } catch (err) {
      addLog(t('msg.newIpErr', { err: err.message }));
      showToast(t('msg.newIpErr', { err: err.message }), 'error', 'new-ip');
    } finally {
      els.newIpBtn.disabled = false;
    }
  });
}
if (els.speedBtn) els.speedBtn.addEventListener('click', runSpeedTest);
if (els.rescueTestBtn) els.rescueTestBtn.addEventListener('click', runRescueTest);
if (els.rescueAddBtn) els.rescueAddBtn.addEventListener('click', runRescueAdd);
if (els.rescueInput) {
  els.rescueInput.addEventListener('keydown', (e) => { if (e.key === 'Enter') void runRescueTest(); });
  els.rescueInput.addEventListener('input', () => els.rescueInput.removeAttribute('aria-invalid'));
}
if (els.emergencyResetBtn) {
  els.emergencyResetBtn.addEventListener('click', async () => {
    setToolsMenuOpen(false, false);
    const ok = await askConfirm(t('msg.resetConfirmTitle'), t('msg.resetConfirmDesc'), t('msg.resetConfirmOk'), els.toolsMenuBtn);
    if (!ok) return;
    els.emergencyResetBtn.disabled = true;
    try {
      const r = await api('/api/emergency-reset', { method: 'POST' }, 15000);
      const msg = r.message || t('msg.resetOk');
      addLog(msg);
      showToast(msg, 'ok', 'reset');
      await refreshStatus(true);
    } catch (err) {
      addLog(t('msg.resetErr', { err: err.message }));
      showToast(t('msg.resetErr', { err: err.message }), 'error');
    } finally {
      els.emergencyResetBtn.disabled = false;
    }
  });
}
if (els.relaunchAdminBtn) {
  els.relaunchAdminBtn.addEventListener('click', () => {
    if (els.relaunchAdminBtn.disabled) return;
    void triggerAdminRelaunch(false);
  });
}
if (els.setupAdminTaskBtn) {
  els.setupAdminTaskBtn.addEventListener('click', async () => {
    if (els.setupAdminTaskBtn.disabled) return;
    if (state.engineStatus && state.engineStatus.is_admin) {
      els.setupAdminTaskBtn.disabled = true;
      els.setupAdminTaskBtn.textContent = t('quick.adminBtnInstalling');
      try {
        const res = await api('/api/install/setup', {
          method: 'POST',
          body: JSON.stringify({
            install_style: 'resident',
            require_admin: true,
            mode: state.appConfig ? state.appConfig.mode : 'full',
            connect_now: false,
          }),
        }, 20000);
        state.appConfig = res.config;
        state.installStatus = res.install;
        renderInstall();
        (res.logs || []).forEach(addLog);
        showToast(t('msg.adminAutoEnabled'), 'ok', 'admin-task');
      } catch (err) {
        addLog(t('msg.adminTaskFail', { err: err.message }));
        showToast(t('msg.adminTaskFailToast', { err: err.message }), 'error');
        renderInstall();
      }
    } else {
      void triggerAdminRelaunch(true);
    }
  });
}
if (els.quickTestJumpBtn) {
  els.quickTestJumpBtn.addEventListener('click', () => {
    switchView('sites');
    if (!state.lastProbeReport) void runProbe();
  });
}
if (els.logCopyDiagBtn && els.copyDiagBtn) {
  els.logCopyDiagBtn.addEventListener('click', () => els.copyDiagBtn.click());
}
if (els.logCheckUpdateBtn && els.checkUpdateBtn) {
  els.logCheckUpdateBtn.addEventListener('click', () => els.checkUpdateBtn.click());
}

const navTabButtons = Array.from(document.querySelectorAll('.nav-tab[role="tab"]'));
navTabButtons.forEach((btn, idx) => {
  btn.addEventListener('click', () => switchView(btn.dataset.view, false));
  btn.addEventListener('keydown', (e) => {
    let nextIdx = null;
    if (e.key === 'ArrowRight') nextIdx = (idx + 1) % navTabButtons.length;
    else if (e.key === 'ArrowLeft') nextIdx = (idx - 1 + navTabButtons.length) % navTabButtons.length;
    else if (e.key === 'Home') nextIdx = 0;
    else if (e.key === 'End') nextIdx = navTabButtons.length - 1;
    if (nextIdx !== null) {
      e.preventDefault();
      switchView(navTabButtons[nextIdx].dataset.view, true);
    }
  });
});
try {
  const savedView = sessionStorage.getItem('ozevpn_active_view');
  if (savedView) switchView(savedView, false, false);
} catch {}

const tabButtons = Array.from(document.querySelectorAll('.tab[role="tab"]'));
tabButtons.forEach((btn, idx) => {
  btn.addEventListener('click', () => activateTab(btn, false));
  btn.addEventListener('keydown', (e) => {
    let nextIdx = null;
    if (e.key === 'ArrowRight') nextIdx = (idx + 1) % tabButtons.length;
    else if (e.key === 'ArrowLeft') nextIdx = (idx - 1 + tabButtons.length) % tabButtons.length;
    else if (e.key === 'Home') nextIdx = 0;
    else if (e.key === 'End') nextIdx = tabButtons.length - 1;
    if (nextIdx !== null) {
      e.preventDefault();
      activateTab(tabButtons[nextIdx], true);
    }
  });
});
try {
  const savedTab = sessionStorage.getItem('ozevpn_active_tab');
  const found = savedTab && tabButtons.find((b) => b.dataset.tab === savedTab);
  if (found) activateTab(found, false, false);
} catch {}

els.addBypassBtn.addEventListener('click', () => addCustomDomain('bypass'));
els.addTunnelBtn.addEventListener('click', () => addCustomDomain('tunnel'));
els.customBypassInput.addEventListener('keydown', (e) => { if (e.key === 'Enter') void addCustomDomain('bypass'); });
els.customTunnelInput.addEventListener('keydown', (e) => { if (e.key === 'Enter') void addCustomDomain('tunnel'); });
els.customBypassInput.addEventListener('input', () => showInlineError(els.bypassErr, els.customBypassInput, ''));
els.customTunnelInput.addEventListener('input', () => showInlineError(els.tunnelErr, els.customTunnelInput, ''));
els.customServerInput.addEventListener('input', () => showInlineError(els.customServerErr, els.customServerInput, ''));

if (els.addBypassAppBtn) els.addBypassAppBtn.addEventListener('click', addBypassApp);
if (els.customBypassAppInput) {
  els.customBypassAppInput.addEventListener('keydown', (e) => { if (e.key === 'Enter') void addBypassApp(); });
  els.customBypassAppInput.addEventListener('input', () => showInlineError(els.bypassAppErr, els.customBypassAppInput, ''));
}
const quickBypassApps = $('quickBypassApps');
if (quickBypassApps && els.customBypassAppInput) {
  quickBypassApps.addEventListener('click', (e) => {
    const btn = e.target.closest('button[data-app]');
    if (!btn) return;
    els.customBypassAppInput.value = btn.dataset.app || '';
    void addBypassApp();
  });
}

if (els.exitCountrySelect) {
  els.exitCountrySelect.addEventListener('change', async () => {
    const sel = els.exitCountrySelect;
    const cc = sel.value;
    const prev = state.appConfig.tor_exit_country || '';
    if (cc && !prev && !await askConfirm(
      t('exit.confirmTitle', { country: regionName(cc) }),
      t('exit.confirmDesc'),
      t('exit.confirmOk'),
      sel
    )) {
      sel.value = prev;
      return;
    }
    sel.disabled = true;
    if (!await commitConfig((c) => { c.tor_exit_country = cc; }, t('exit.logChanged', { where: cc ? regionName(cc) : t('exit.auto') }), true)) {
      sel.value = prev;
    }
    sel.disabled = false;
    renderExitCountry();
  });
}

void initApp();
startPolling();
setInterval(() => { void refreshUpdateStatus(); }, 10 * 60 * 1000);
