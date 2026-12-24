import { els, state } from './state.js';
import { formatBytes, formatDuration, maskLanAddr } from './helpers.js';
import { createSVGIcon, showInlineError } from './ui.js';
import { api, commitConfig } from './api.js';
import { getLang, regionName, t } from './i18n.js';

let maybeTraceHook = () => {};
export function setTraceHook(fn) {
  maybeTraceHook = fn;
}

export function renderNetInfo() {
  if (state.maskSensitiveIP) {
    const ctry = state.lastNetInfo && state.lastNetInfo.country && state.lastNetInfo.country !== 'AUTO' ? ` · ${state.lastNetInfo.country}` : '';
    const hint = t('netinfo.hidden', { ctry });
    els.modemHint.textContent = hint;
    els.modemHint.title = hint;
    els.dnsInfo.textContent = t('netinfo.masked');
    els.dnsInfo.title = t('netinfo.masked');
    els.ipv6Info.textContent = state.lastNetInfo ? t(state.lastNetInfo.ipv6_active ? 'netinfo.active' : 'netinfo.off') : t('netinfo.hiddenShort');
    return;
  }
  if (!state.lastNetInfo) {
    els.modemHint.textContent = t('logs.scanning');
    els.dnsInfo.textContent = '—';
    els.ipv6Info.textContent = '—';
    return;
  }
  const ni = state.lastNetInfo;
  const ctry = ni.country && ni.country !== 'AUTO' ? ` · ${ni.country}` : '';
  const hint = (ni.modem_hint || t('netinfo.unknown')) + ctry;
  // While connected every lookup goes through sing-box's DoH, not the adapter's servers.
  const doh = { malware: '1.1.1.2', full: '1.1.1.3' }[state.appConfig && state.appConfig.dns_families] || '1.1.1.1';
  const dns = state.engineStatus && state.engineStatus.running ? t('netinfo.dohActive', { server: doh })
    : (ni.dns_servers && ni.dns_servers.length) ? ni.dns_servers.slice(0, 2).join(', ') : t('netinfo.auto');
  els.modemHint.textContent = hint;
  els.modemHint.title = hint;
  els.dnsInfo.textContent = dns;
  els.dnsInfo.title = dns;
  els.ipv6Info.textContent = t(ni.ipv6_active ? 'netinfo.active' : 'netinfo.off');
}

export function renderProbeSummary() {
  if (!state.lastProbeReport) return;
  const rep = state.lastProbeReport;
  const tr = rep.trace || {};
  if (tr.ip) {
    const viaTxt = t(rep.via_proxy ? 'probe.viaTunnel' : 'probe.viaDirect');
    const shownIP = state.maskSensitiveIP ? '•••.•••.•••.•••' : tr.ip;
    const exitStr = tr.via_tor ? `Tor · ${tr.loc}` : `${tr.colo || '—'} · ${tr.loc || '—'}`;
    if (els.coloBadge) els.coloBadge.textContent = tr.loc ? regionName(tr.loc) + (tr.via_tor ? ' · Tor' : '') : '—';
    if (els.nodeExitVal) els.nodeExitVal.textContent = exitStr;
    renderHealth();
    els.traceSummary.textContent = t('probe.traceLine', {
      ip: shownIP,
      loc: tr.loc || '?',
      colo: tr.colo || '?',
      via: viaTxt,
      ts: rep.timestamp,
    });
  } else {
    els.traceSummary.textContent = t('probe.traceFailed');
  }
}

export function renderInstall() {
  if (!state.installStatus) return;
  const elev = !!state.installStatus.elevated_task_enabled;
  if (elev) {
    els.installBadge.textContent = t('badge.residentAuto');
    els.installBadge.classList.add('ok');
    els.residentTitle.textContent = t('net.residentAuto');
    els.residentSub.textContent = t('net.residentAutoSub');
    els.toggleResidentBtn.textContent = t('net.makeOnDemand');
  } else if (state.installStatus.resident_enabled) {
    els.installBadge.textContent = t('badge.resident');
    els.installBadge.classList.remove('ok');
    els.residentTitle.textContent = t('net.residentOn');
    els.residentSub.textContent = t('net.residentOnSub');
    els.toggleResidentBtn.textContent = t('net.makeOnDemand');
  } else {
    els.installBadge.textContent = t('badge.onDemand');
    els.installBadge.classList.remove('ok');
    els.residentTitle.textContent = t('net.residentOff');
    els.residentSub.textContent = t('net.residentOffSub');
    els.toggleResidentBtn.textContent = t('net.makeResident');
  }
  if (els.setupAdminTaskBtn && els.adminTaskTitle && els.adminTaskSub) {
    if (elev) {
      els.adminTaskTitle.textContent = t('quick.adminTaskTitleOn');
      els.adminTaskSub.textContent = t('quick.adminTaskDescOn');
      els.setupAdminTaskBtn.textContent = t('quick.adminBtnActive');
      els.setupAdminTaskBtn.className = 'btn secondary sm nowrap tun-active';
      els.setupAdminTaskBtn.disabled = true;
    } else {
      const isAdm = !!(state.engineStatus && state.engineStatus.is_admin);
      els.adminTaskTitle.textContent = t('quick.adminTaskTitle');
      els.adminTaskSub.textContent = t(isAdm ? 'quick.adminTaskDescAdmin' : 'quick.adminTaskDesc');
      els.setupAdminTaskBtn.textContent = t(isAdm ? 'quick.adminBtnCreate' : 'quick.adminBtnSetup');
      els.setupAdminTaskBtn.className = 'btn primary sm nowrap';
      els.setupAdminTaskBtn.disabled = false;
    }
  }
}

function dpiHealthRow(s) {
  const L = t('health.dpiLabel');
  switch (s.dpi_state) {
    case 'direct': return ['ok', L, t('health.dpiDirect')];
    case 'partial': return ['ok', L, t('health.dpiPartial', { sites: (s.dpi_tunneled || []).join(', ') })];
    case 'offline': return ['bad', L, t('health.dpiOffline')];
    default: return ['wait', L, t('health.dpiProbing')];
  }
}

export function scope() {
  const m = (state.appConfig && state.appConfig.mode) || 'full';
  const a = !!(state.engineStatus && state.engineStatus.is_admin);
  if (m === 'pac') return { badge: t('scope.pacBadge'), sub: t('scope.pacSub'), row: t('scope.pacRow') };
  if (m === 'dpi') return { badge: t('scope.dpiBadge'), sub: t('scope.dpiSub'), row: t('scope.dpiRow') };
  if (!a) return { badge: t('scope.proxyBadge'), sub: t('scope.proxySub'), row: t('scope.proxyRow') };
  if (m === 'smart') return { badge: t('scope.smartBadge'), sub: t('scope.smartSub'), row: t('scope.smartRow') };
  return { badge: t('scope.fullBadge'), sub: t('scope.fullSub'), row: t('scope.fullRow') };
}

export function renderStatus() {
  if (!state.engineStatus) return;
  renderNetInfo(); // the DNS row depends on whether the tunnel is up
  const es = state.engineStatus;
  const st = (es.state || 'Disconnected').toLowerCase();
  const isConn = st === 'connected';
  const isConnIng = st === 'connecting';
  const stateStr = isConn ? 'connected' : isConnIng ? 'connecting' : 'disconnected';
  els.powerBtn.className = 'power-btn ' + stateStr;
  els.powerBtn.setAttribute('aria-pressed', String(isConn));
  els.powerBtn.setAttribute('aria-label', t(isConn ? 'status.powerDisconnect' : isConnIng ? 'status.powerConnecting' : 'status.powerConnect'));
  els.brandDot.className = 'brand-mark ' + (isConn ? 'connected' : isConnIng ? 'connecting' : '');
  if (els.cockpitHero) els.cockpitHero.dataset.state = stateStr;
  if (els.routeSchematic) els.routeSchematic.dataset.state = stateStr;
  if (els.nodeDeviceVal) {
    els.nodeDeviceVal.textContent = es.kill_switch_active ? 'Kill Switch' : 'Windows';
  }
  const layerShort = es.is_admin ? 'ozevpn0 TUN' : 'Proxy :10808';
  if (els.protoBadge) {
    els.protoBadge.textContent = scope().badge;
    els.protoBadge.title = es.capture_layer || layerShort;
  }
  if (els.nodeLayerVal) {
    els.nodeLayerVal.textContent = layerShort;
  }
  if (els.nodeTunnelVal) {
    if (isConn) {
      if (es.warp_native_wg) els.nodeTunnelVal.textContent = 'WARP WG UDP';
      else if (es.active_profile === 'custom') els.nodeTunnelVal.textContent = t('tunnel.customServer');
      else if (es.tor_alive) els.nodeTunnelVal.textContent = 'Tor EU';
      else els.nodeTunnelVal.textContent = 'WARP Proxy';
    } else if (isConnIng) {
      els.nodeTunnelVal.textContent = t('tunnel.handshake');
    } else {
      els.nodeTunnelVal.textContent = t('tunnel.waiting');
    }
  }
  if (els.uptimeBadge) {
    if (isConn && es.uptime_sec > 0) {
      els.uptimeBadge.textContent = formatDuration(es.uptime_sec);
      els.uptimeBadge.classList.remove('hidden');
    } else {
      els.uptimeBadge.classList.add('hidden');
    }
  }
  if (els.liveTrafficVal) {
    if (isConn) {
      const tot = (es.total_down_bytes || 0) + (es.total_up_bytes || 0);
      els.liveTrafficVal.textContent = `↓ ${formatBytes(es.down_bps)}/s · ↑ ${formatBytes(es.up_bps)}/s · ${formatBytes(tot)}`;
    } else {
      els.liveTrafficVal.textContent = '—';
    }
  }
  if (els.lanShareBar && els.lanShareAddr) {
    const wantShare = !!(state.appConfig && state.appConfig.share_lan_proxy) || !!es.lan_share_active;
    els.lanShareBar.classList.toggle('hidden', !wantShare);
    if (wantShare) {
      const addr = es.lan_share_addr;
      els.lanShareAddr.textContent = (isConn && addr)
        ? t('net.lanProxyPrefix', { addr: maskLanAddr(addr, state.maskSensitiveIP) })
        : t('net.lanWait');
      if (els.copyLanBtn) els.copyLanBtn.disabled = !(isConn && addr);
    }
  }
  if (isConn) {
    els.statusText.textContent = t('status.connected');
    els.statusSub.textContent = scope().sub;
  } else if (isConnIng) {
    els.statusText.textContent = t('status.connecting');
    els.statusSub.textContent = t('status.connectingSub');
  } else {
    els.statusText.textContent = t('status.disconnected');
    els.statusSub.textContent = es.last_error
      ? t('status.errorPrefix', { err: es.last_error })
      : t('status.readySub');
  }
  if (els.relaunchAdminBtn) {
    // Hide the redundant elevation button once running in administrator TUN mode (v6.3+ default).
    els.relaunchAdminBtn.classList.toggle('hidden', !!es.is_admin);
    const labelSpan = els.relaunchAdminBtn.querySelector('.btn-label');
    if (es.is_admin) {
      if (labelSpan) labelSpan.textContent = t('topbar.adminOpen');
      els.relaunchAdminBtn.classList.add('tun-active');
      els.relaunchAdminBtn.disabled = true;
      els.relaunchAdminBtn.title = t('topbar.adminOpenTitle');
    } else {
      if (labelSpan) labelSpan.textContent = t('topbar.adminClosed');
      els.relaunchAdminBtn.classList.remove('tun-active');
      els.relaunchAdminBtn.disabled = false;
      els.relaunchAdminBtn.title = t('topbar.adminClosedTitle');
    }
  }
  renderInstall();
  if (isConn !== state.wasConnected) {
    state.lastProbeReport = null;
    if (els.coloBadge) els.coloBadge.textContent = '—';
    if (isConn) setTimeout(() => maybeTraceHook(true), 1500);
    state.wasConnected = isConn;
  }
  if (!!es.tor_alive !== state.torWasAlive) {
    state.torWasAlive = !!es.tor_alive;
    state.torSince = Date.now();
    state.lastProbeReport = null;
  }
  renderHealth();
}

export function renderHealth() {
  if (!els.healthList || !state.engineStatus) return;
  const s = state.engineStatus;
  const st = (s.state || '').toLowerCase();
  const on = st === 'connected';
  const cc = (state.appConfig && state.appConfig.tor_exit_country) || '';
  const rep = state.lastProbeReport;
  const tr = rep && rep.trace;
  const rows = [
    on ? ['ok', t('health.connLabel'), t('health.connOn')]
      : st === 'connecting' ? ['wait', t('health.connLabel'), t('health.connWait')]
      : s.last_error ? ['bad', t('health.connLabel'), t('health.connErr', { err: s.last_error })]
      : ['off', t('health.connLabel'), t('health.connOff')],
  ];
  if (on) {
    const L = t('health.locLabel');
    if (state.appConfig && state.appConfig.mode === 'pac') {
      rows.push(['off', L, t('health.locPac')]);
    } else if (state.appConfig && state.appConfig.mode === 'dpi') {
      rows.push(['off', L, t('health.locDpi')]);
      rows.push(dpiHealthRow(s));
    } else if (state.appConfig && state.appConfig.disable_startup_net_probe) {
      rows.push(['off', L, t('health.locProbeOff')]);
    } else if (cc && !s.tor_alive) {
      rows.push(['wait', L, t('health.locTorWait', { country: regionName(cc) })]);
    } else if (!tr || !tr.loc) {
      rows.push(['wait', L, t('health.locMeasuring')]);
      maybeTraceHook(false);
    } else {
      const where = regionName(tr.loc) + (tr.via_tor ? ' (Tor)' : '');
      const match = !cc || (tr.via_tor && tr.loc.toLowerCase() === cc);
      if (!tr.via_tor && tr.warp === 'off' && (state.appConfig && state.appConfig.engine_profile) !== 'custom') {
        rows.push(['bad', L, t('health.locLeak', { where })]);
      } else if (match) {
        rows.push(['ok', L, cc ? t('health.locMatchCountry', { where }) : t('health.locHidden', { where })]);
      } else if (state.traceAt < state.torSince + 15000) {
        rows.push(['wait', L, t('health.locCheckingCountry')]);
        maybeTraceHook(false);
      } else {
        rows.push(['bad', L, t('health.locMismatch', { where, country: regionName(cc) })]);
      }
    }
  }
  const ksOn = !!(state.appConfig && state.appConfig.kill_switch);
  rows.push(
    s.kill_switch_active ? ['ok', 'Kill Switch', t('health.ksOn')]
      : ksOn && on ? ['bad', 'Kill Switch', t('health.ksNeedAdmin')]
      : ksOn ? ['off', 'Kill Switch', t('health.ksReady')]
      : ['off', 'Kill Switch', t('health.ksOff')]
  );
  rows.push([on && s.is_admin && state.appConfig && state.appConfig.mode !== 'pac' ? 'ok' : 'off', t('health.scopeLabel'), scope().row]);
  els.healthList.replaceChildren(...rows.map(([l, k, v]) => {
    const li = document.createElement('li');
    li.dataset.l = l;
    const b = document.createElement('b');
    b.textContent = k;
    li.append(b, v);
    return li;
  }));
  const bad = rows.find((r) => r[0] === 'bad');
  const [lvl, txt] = !on
    ? (st === 'connecting' ? ['wait', t('health.verdictConnecting')] : bad ? ['bad', t('health.verdictFailed')] : ['off', t('health.verdictOff')])
    : bad ? ['bad', t('health.verdictWarn', { item: bad[1] })]
    : rows.some((r) => r[0] === 'wait') ? ['wait', t('health.verdictWait')]
    : ['ok', t('health.verdictOk')];
  els.healthVerdict.dataset.l = lvl;
  els.healthVerdict.textContent = txt;
}

export function renderExitCountry() {
  const sel = els.exitCountrySelect;
  if (!sel || !state.appConfig) return;
  const cc = state.appConfig.tor_exit_country || '';
  const custom = state.appConfig.engine_profile === 'custom';
  if ([...sel.options].some((o) => o.value === cc)) sel.value = cc;
  sel.disabled = custom;
  els.exitCountryHint.textContent = custom
    ? t('exit.hintCustom')
    : cc ? t('exit.hintCountry', { country: regionName(cc) }) : t('exit.hintDefault');
  renderHealth();
}

export async function loadExitCountries() {
  try {
    const r = await api('/api/tor/countries', {}, 5000);
    const sel = els.exitCountrySelect;
    sel.replaceChildren(new Option(t('exit.auto'), ''));
    const group = (label, list) => {
      if (!list.length) return;
      const g = document.createElement('optgroup');
      g.label = label;
      list.forEach((c) => g.append(new Option(`${regionName(c.code)}  ${'●'.repeat(c.speed)}${'○'.repeat(3 - c.speed)}`, c.code)));
      sel.append(g);
    };
    const locale = getLang() === 'en' ? 'en' : 'tr';
    const byName = (a, b) => regionName(a.code).localeCompare(regionName(b.code), locale);
    group(t('exit.groupFast'), r.countries.filter((c) => c.suggested).sort(byName));
    group(t('exit.groupSlow'), r.countries.filter((c) => !c.suggested).sort(byName));
    renderExitCountry();
  } catch {}
}

export async function loadServices() {
  try {
    const r = await api('/api/services', {}, 5000);
    state.services = r.services || [];
    state.servicesError = false;
  } catch {
    state.servicesError = true;
  }
  buildServiceRows();
  void refreshRunningServices();
}

const svcName = (svc) => {
  const key = `svc.name.${svc.id}`;
  const v = t(key);
  return v === key ? svc.name : v;
};

const SUMMARY_ROUTES = ['direct', 'dpi', 'tunnel', 'europe', ''];

// buildServiceRows creates one tile with a labelled select per service. Tiles are rebuilt only
// when the catalog or the language changes, so a select keeps focus while its value is saved.
export function buildServiceRows() {
  const list = els.serviceRoutesList;
  if (!list) return;
  const failed = !state.services && state.servicesError;
  els.serviceRoutesRetry.classList.toggle('hidden', !failed);
  if (!state.services) {
    els.serviceRoutesStatus.textContent = t(failed ? 'svc.error' : 'svc.loading');
    list.replaceChildren();
    syncServiceRows();
    return;
  }
  els.serviceRoutesStatus.textContent = t(state.services.length ? 'svc.hint' : 'svc.empty');
  if (els.serviceRouteNote) els.serviceRouteNote.textContent = '';
  list.replaceChildren(...state.services.map((svc) => {
    const tile = document.createElement('div');
    tile.className = 'svc-tile';
    tile.dataset.tile = svc.id;
    const head = document.createElement('div');
    head.className = 'svc-tile-head';
    const label = document.createElement('label');
    label.className = 'svc-name';
    label.htmlFor = `svc-${svc.id}`;
    label.textContent = svcName(svc);
    const live = document.createElement('span');
    live.className = 'svc-live hidden';
    live.title = t('svc.open');
    const liveText = document.createElement('span');
    liveText.className = 'sr-only';
    liveText.textContent = ` (${t('svc.open')})`;
    live.append(liveText);
    // The marks live inside the label, so a screen reader announces them with the select.
    label.append(live);
    // Turkey is the only country profile for now; other codes wait for country profiles.
    if ((svc.blocked_in || []).includes('TR')) {
      const badge = document.createElement('span');
      badge.className = 'svc-badge';
      badge.textContent = t('svc.blockedTR');
      label.append(' ', badge);
    }
    head.append(label);
    const sel = document.createElement('select');
    sel.id = `svc-${svc.id}`;
    sel.dataset.svc = svc.id;
    sel.setAttribute('aria-describedby', 'serviceRouteNote');
    sel.append(new Option(t('svc.route.auto'), ''));
    (svc.routes || []).forEach((r) => {
      const text = t(`svc.route.${r}`);
      sel.append(new Option(r === svc.suggested ? `${text} ${t('svc.suggestedTag')}` : text, r));
    });
    tile.append(head, sel);
    return tile;
  }));
  syncServiceRows();
}

// syncServiceRows mirrors the config into the tiles: each select's value and route colour, the
// summary of where services leave, and which open apps take which route.
export function syncServiceRows() {
  const routes = (state.appConfig && state.appConfig.service_routes) || {};
  const services = state.services || [];
  const counts = { direct: 0, dpi: 0, tunnel: 0, europe: 0, '': 0 };
  if (els.serviceRoutesList) {
    els.serviceRoutesList.querySelectorAll('select[data-svc]').forEach((sel) => {
      const route = routes[sel.dataset.svc] || '';
      sel.value = route;
      const tile = sel.closest('.svc-tile');
      tile.dataset.route = route || 'auto';
      tile.querySelector('.svc-live').classList.toggle('hidden', !state.runningServices.includes(sel.dataset.svc));
    });
  }
  services.forEach((svc) => { counts[routes[svc.id] || ''] += 1; });

  if (els.serviceRouteSummary) {
    els.serviceRouteSummary.classList.toggle('hidden', !services.length);
    els.serviceRouteSummary.replaceChildren(...SUMMARY_ROUTES.map((r) => {
      const li = document.createElement('li');
      const dot = document.createElement('span');
      dot.className = 'svc-dot';
      dot.dataset.route = r || 'auto';
      const n = document.createElement('b');
      n.textContent = String(counts[r]);
      li.append(dot, `${t(`svc.short.${r || 'auto'}`)} `, n);
      return li;
    }));
  }

  if (els.serviceLiveLine) {
    const open = services.filter((svc) => state.runningServices.includes(svc.id))
      .map((svc) => `${svcName(svc)} → ${t(`svc.short.${routes[svc.id] || 'auto'}`)}`);
    els.serviceLiveLine.classList.toggle('hidden', !open.length);
    els.serviceLiveLine.textContent = open.length ? t('svc.liveNow', { list: open.join(' · ') }) : '';
  }
}

// showServiceNote explains the route chosen for one service in the shared note under the tiles.
export function showServiceNote(id) {
  if (!els.serviceRouteNote) return;
  const svc = (state.services || []).find((s) => s.id === id);
  const route = (state.appConfig && state.appConfig.service_routes && state.appConfig.service_routes[id]) || '';
  const note = id === 'browsers' && route === 'direct' ? 'browsersDirect' : route || 'auto';
  els.serviceRouteNote.textContent = svc ? `${svcName(svc)}: ${t(`svc.note.${note}`)}` : '';
}

export async function refreshRunningServices() {
  if (!state.services || !state.services.length) return;
  try {
    const r = await api('/api/services/running', {}, 5000);
    const next = Array.isArray(r.running) ? r.running : [];
    if (next.join() === state.runningServices.join()) return;
    state.runningServices = next;
  } catch {
    if (!state.runningServices.length) return;
    state.runningServices = []; // unknown is shown as "not open", never as stale "open"
  }
  syncServiceRows();
}

export function serviceDisplayName(id) {
  const svc = (state.services || []).find((s) => s.id === id);
  return svc ? svcName(svc) : id;
}

export function renderConfig() {
  if (!state.appConfig) return;
  const cfg = state.appConfig;
  renderExitCountry();
  syncServiceRows();
  document.querySelectorAll('.mode-row').forEach((btn) => {
    const isAct = btn.dataset.mode === cfg.mode;
    btn.classList.toggle('active', isAct);
    btn.setAttribute('aria-pressed', String(isAct));
  });
  if (els.modeHintText) {
    const hintKey = { smart: 'mode.hintSmart', pac: 'mode.hintPac', dpi: 'mode.hintDpi' }[cfg.mode] || 'mode.hintFull';
    els.modeHintText.textContent = t(hintKey);
  }
  els.engineProfileSelect.value = cfg.engine_profile || 'hybrid_eu';
  els.protocolSelect.value = cfg.protocol || 'Auto';
  if (els.wgMtuSelect) els.wgMtuSelect.value = String(cfg.wg_mtu || 0);
  els.dnsFamiliesSelect.value = cfg.dns_families || 'off';
  els.customServerInput.placeholder = t(cfg.custom_server_set ? 'net.customSavedPlaceholder' : 'net.customPlaceholder');
  els.customServerBox.classList.toggle('hidden', els.engineProfileSelect.value !== 'custom');
  if (els.adBlockToggle) els.adBlockToggle.checked = !!cfg.ad_block_speed;
  if (els.killSwitchToggle) els.killSwitchToggle.checked = !!cfg.kill_switch;
  if (els.shareLanToggle) els.shareLanToggle.checked = !!cfg.share_lan_proxy;
  if (els.blockLanToggle) els.blockLanToggle.checked = !!cfg.block_lan;
  if (els.disableNetProbeToggle) els.disableNetProbeToggle.checked = !!cfg.disable_startup_net_probe;
  if (els.autoUpdateToggle) els.autoUpdateToggle.checked = !cfg.disable_update_check;
  els.appNotifyToggle.checked = !cfg.disable_app_notify;
  if (els.clearServerBtn) els.clearServerBtn.classList.toggle('hidden', !cfg.custom_server_set);
  if (els.torBridgeToggle) els.torBridgeToggle.checked = !!cfg.tor_bridge;
  if (els.advancedSettings && (cfg.engine_profile === 'custom' || cfg.tor_bridge)) {
    els.advancedSettings.open = true;
  }
  renderPresets(els.bypassPresets, cfg.bypass_presets);
  renderPresets(els.tunnelPresets, cfg.tunnel_presets);
  renderChips(els.customBypassChips, cfg.custom_bypass || [], 'bypass');
  renderChips(els.customTunnelChips, cfg.custom_tunnel || [], 'tunnel');
  renderBypassApps(els.customBypassAppChips, cfg.custom_bypass_apps || []);
}

export function renderPresets(container, list) {
  container.replaceChildren();
  (list || []).forEach((p) => {
    const row = document.createElement('label');
    row.className = 'switch-row';
    const info = document.createElement('span');
    info.className = 'switch-copy';
    const title = document.createElement('span');
    title.className = 'switch-title';
    title.textContent = `${p.name} (${(p.domains || []).length})`;
    const desc = document.createElement('span');
    desc.className = 'switch-desc';
    desc.textContent = p.description || '';
    info.append(title, desc);
    const cb = document.createElement('input');
    cb.type = 'checkbox';
    cb.className = 'switch-input';
    cb.setAttribute('role', 'switch');
    cb.checked = !!p.enabled;
    cb.addEventListener('change', async () => {
      const nextVal = cb.checked;
      cb.disabled = true;
      await commitConfig((cfg) => {
        const target = (cfg.bypass_presets || []).concat(cfg.tunnel_presets || []).find((item) => item.id === p.id);
        if (target) target.enabled = nextVal;
      }, t('msg.presetUpdated', { name: p.name }), true);
      cb.disabled = false;
    });
    row.append(info, cb);
    container.appendChild(row);
  });
}

export function renderChips(container, domains, kind) {
  if (!container) return;
  container.replaceChildren();
  domains.forEach((d) => {
    const chip = document.createElement('span');
    chip.className = 'chip mono';
    const textSpan = document.createElement('span');
    textSpan.className = 'chip-text';
    textSpan.textContent = d;
    const btn = document.createElement('button');
    btn.type = 'button';
    btn.title = t('chip.deleteTitle', { val: d });
    btn.setAttribute('aria-label', t('chip.deleteAria', { val: d }));
    btn.appendChild(createSVGIcon('ico-x', 'ico ico-xs'));
    btn.addEventListener('click', async () => {
      btn.disabled = true;
      showInlineError(kind === 'bypass' ? els.bypassErr : els.tunnelErr, kind === 'bypass' ? els.customBypassInput : els.customTunnelInput, '');
      await commitConfig((cfg) => {
        if (kind === 'bypass') cfg.custom_bypass = (cfg.custom_bypass || []).filter((x) => x !== d);
        else cfg.custom_tunnel = (cfg.custom_tunnel || []).filter((x) => x !== d);
      }, t('domain.removed', { val: d }), true);
    });
    chip.append(textSpan, btn);
    container.appendChild(chip);
  });
}

export function renderBypassApps(container, apps) {
  if (!container) return;
  container.replaceChildren();
  apps.forEach((appName) => {
    const chip = document.createElement('span');
    chip.className = 'chip mono';
    const textSpan = document.createElement('span');
    textSpan.className = 'chip-text';
    textSpan.textContent = appName;
    const btn = document.createElement('button');
    btn.type = 'button';
    btn.title = t('chip.deleteTitle', { val: appName });
    btn.setAttribute('aria-label', t('chip.deleteAria', { val: appName }));
    btn.appendChild(createSVGIcon('ico-x', 'ico ico-xs'));
    btn.addEventListener('click', async () => {
      btn.disabled = true;
      showInlineError(els.bypassAppErr, els.customBypassAppInput, '');
      await commitConfig((cfg) => {
        cfg.custom_bypass_apps = (cfg.custom_bypass_apps || []).filter((x) => x !== appName);
      }, t('sites.appRemoved', { val: appName }), true);
    });
    chip.append(textSpan, btn);
    container.appendChild(chip);
  });
}

export function syncWizardChoicesUI() {
  els.wizardInstallChoices.querySelectorAll('.wizard-choice').forEach((b) => {
    const active = b.dataset.install === state.wizardInstallChoice;
    b.classList.toggle('active', active);
    b.setAttribute('aria-pressed', String(active));
  });
  els.wizardModeChoices.querySelectorAll('.wizard-choice').forEach((b) => {
    const active = b.dataset.mode === state.wizardModeChoice;
    b.classList.toggle('active', active);
    b.setAttribute('aria-pressed', String(active));
  });
}
