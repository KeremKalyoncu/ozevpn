const $ = (id) => document.getElementById(id);
let appConfig = null;
let engineStatus = null;
let installStatus = null;
let lastNetInfo = null;
let lastProbeReport = null;
let busy = false;
let consecutiveStatusFails = 0;
let statusSeq = 0;
let statusInFlight = false;
let pollTimer = null;
let maskSensitiveIP = false;
let relaunchingAdmin = false;
let appShuttingDown = false;
let wizardInstallChoice = 'resident_admin';
let wizardModeChoice = 'full';
let activeModal = null;
let lastFocusedBeforeModal = null;
let confirmResolve = null;
try {
maskSensitiveIP = localStorage.getItem('ozevpn_mask_ip') === '1';
} catch {}
const els = {
appShell: $('appShell'),
offlineBanner: $('offlineBanner'),
offlineBannerText: $('offlineBannerText'),
retryConnBtn: $('retryConnBtn'),
themeToggleBtn: $('themeToggleBtn'),
themeIcon: $('themeIcon'),
maskIpBtn: $('maskIpBtn'),
maskIpIcon: $('maskIpIcon'),
maskIpLabel: $('maskIpLabel'),
advancedSettings: $('advancedSettings'),
toolsMenuWrap: $('toolsMenuWrap'),
toolsMenuBtn: $('toolsMenuBtn'),
toolsMenu: $('toolsMenu'),
toastStack: $('toastStack'),
wizardOverlay: $('wizardOverlay'),
wizardInstallChoices: $('wizardInstallChoices'),
wizardModeChoices: $('wizardModeChoices'),
wizardError: $('wizardError'),
wizardSkipBtn: $('wizardSkipBtn'),
wizardFinishBtn: $('wizardFinishBtn'),
confirmOverlay: $('confirmOverlay'),
confirmTitle: $('confirmTitle'),
confirmDesc: $('confirmDesc'),
confirmCancelBtn: $('confirmCancelBtn'),
confirmOkBtn: $('confirmOkBtn'),
openWizardBtn: $('openWizardBtn'),
copyDiagBtn: $('copyDiagBtn'),
checkUpdateBtn: $('checkUpdateBtn'),
checkUpdateLabel: $('checkUpdateLabel'),
autoUpdateToggle: $('autoUpdateToggle'),
quitAppBtn: $('quitAppBtn'),
newIpBtn: $('newIpBtn'),
relaunchAdminBtn: $('relaunchAdminBtn'),
emergencyResetBtn: $('emergencyResetBtn'),
adBlockToggle: $('adBlockToggle'),
killSwitchToggle: $('killSwitchToggle'),
shareLanToggle: $('shareLanToggle'),
lanShareBar: $('lanShareBar'),
lanShareAddr: $('lanShareAddr'),
copyLanBtn: $('copyLanBtn'),
liveTrafficVal: $('liveTrafficVal'),
blockLanToggle: $('blockLanToggle'),
disableNetProbeToggle: $('disableNetProbeToggle'),
torBridgeToggle: $('torBridgeToggle'),
clearServerBtn: $('clearServerBtn'),
speedBtn: $('speedBtn'),
speedStrip: $('speedStrip'),
speedMbps: $('speedMbps'),
speedPing: $('speedPing'),
speedJitter: $('speedJitter'),
speedPath: $('speedPath'),
rescueInput: $('rescueInput'),
rescueTestBtn: $('rescueTestBtn'),
rescueAddBtn: $('rescueAddBtn'),
rescueResult: $('rescueResult'),
brandDot: $('brandDot'),
cockpitHero: $('cockpitHero'),
installBadge: $('installBadge'),
protoBadge: $('protoBadge'),
coloBadge: $('coloBadge'),
healthVerdict: $('healthVerdict'),
healthList: $('healthList'),
exitCountrySelect: $('exitCountrySelect'),
exitCountryHint: $('exitCountryHint'),
routeSchematic: $('routeSchematic'),
nodeDeviceVal: $('nodeDeviceVal'),
nodeLayerVal: $('nodeLayerVal'),
nodeTunnelVal: $('nodeTunnelVal'),
nodeExitVal: $('nodeExitVal'),
uptimeBadge: $('uptimeBadge'),
powerBtn: $('powerBtn'),
statusText: $('statusText'),
statusSub: $('statusSub'),
modeGrid: $('modeGrid'),
modeHintText: $('modeHintText'),
adminTaskTitle: $('adminTaskTitle'),
adminTaskSub: $('adminTaskSub'),
setupAdminTaskBtn: $('setupAdminTaskBtn'),
quickTestJumpBtn: $('quickTestJumpBtn'),
logCopyDiagBtn: $('logCopyDiagBtn'),
logCheckUpdateBtn: $('logCheckUpdateBtn'),
engineProfileSelect: $('engineProfileSelect'),
protocolSelect: $('protocolSelect'),
customServerBox: $('customServerBox'),
customServerInput: $('customServerInput'),
customServerErr: $('customServerErr'),
saveServerBtn: $('saveServerBtn'),
residentTitle: $('residentTitle'),
residentSub: $('residentSub'),
toggleResidentBtn: $('toggleResidentBtn'),
logBox: $('logBox'),
modemHint: $('modemHint'),
dnsInfo: $('dnsInfo'),
ipv6Info: $('ipv6Info'),
probeBtn: $('probeBtn'),
probeGrid: $('probeGrid'),
traceSummary: $('traceSummary'),
bypassPresets: $('bypassPresets'),
tunnelPresets: $('tunnelPresets'),
customBypassInput: $('customBypassInput'),
bypassErr: $('bypassErr'),
addBypassBtn: $('addBypassBtn'),
customBypassChips: $('customBypassChips'),
customTunnelInput: $('customTunnelInput'),
tunnelErr: $('tunnelErr'),
addTunnelBtn: $('addTunnelBtn'),
customTunnelChips: $('customTunnelChips'),
};
function setUseIcon(svgEl, iconId) {
if (!svgEl) return;
const useEl = svgEl.querySelector('use');
if (useEl) useEl.setAttribute('href', '#' + iconId);
}
function createSVGIcon(iconId, cls = 'ico') {
const ns = 'http://www.w3.org/2000/svg';
const svg = document.createElementNS(ns, 'svg');
svg.setAttribute('class', cls);
svg.setAttribute('aria-hidden', 'true');
const use = document.createElementNS(ns, 'use');
use.setAttribute('href', '#' + iconId);
svg.appendChild(use);
return svg;
}
function nowStamp() {
try {
return new Date().toLocaleTimeString('tr-TR', { hour12: false });
} catch {
return '';
}
}
function formatDuration(sec) {
const s = Math.max(0, Math.floor(Number(sec) || 0));
const h = Math.floor(s / 3600);
const m = Math.floor((s % 3600) / 60);
const rem = s % 60;
const pad = (n) => String(n).padStart(2, '0');
return h > 0 ? `${pad(h)}:${pad(m)}:${pad(rem)}` : `${pad(m)}:${pad(rem)}`;
}
function addLog(msg) {
if (!els.logBox) return;
const div = document.createElement('div');
div.className = 'log-line';
const text = String(msg || '');
div.textContent = /^\[\d{2}:\d{2}:\d{2}\]/.test(text) ? text : `[${nowStamp()}] ${text}`;
els.logBox.appendChild(div);
while (els.logBox.children.length > 200) {
els.logBox.removeChild(els.logBox.firstChild);
}
els.logBox.scrollTop = els.logBox.scrollHeight;
}
const activeToasts = new Map();
function showToast(msg, kind = 'info', dedupeKey = '') {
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
closeBtn.setAttribute('aria-label', 'Bildirimi kapat');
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
window.addEventListener('error', (e) => {
if (e && e.message) {
addLog('Beklenmeyen arayüz hatası: ' + e.message);
showToast('Beklenmeyen arayüz hatası: ' + e.message, 'error');
}
});
window.addEventListener('unhandledrejection', (e) => {
const reason = e && e.reason ? (e.reason.message || String(e.reason)) : 'Bilinmeyen hata';
addLog('Beklenmeyen işlem hatası: ' + reason);
showToast('İşlem hatası: ' + reason, 'error');
});
function showInlineError(el, inputEl, msg) {
if (el) {
el.textContent = msg || '';
el.classList.toggle('hidden', !msg);
}
if (inputEl) {
if (msg) inputEl.setAttribute('aria-invalid', 'true');
else inputEl.removeAttribute('aria-invalid');
}
}
function setToolsMenuOpen(open, restoreFocus = false) {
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
function applyTheme(theme, persist) {
const t = theme === 'light' ? 'light' : 'dark';
document.documentElement.dataset.theme = t;
if (persist) {
try { localStorage.setItem('ozevpn_theme', t); } catch {}
}
if (els.themeToggleBtn) {
const isLight = t === 'light';
setUseIcon(els.themeIcon, isLight ? 'ico-moon' : 'ico-sun');
els.themeToggleBtn.title = isLight ? 'Koyu temaya geç' : 'Açık temaya geç';
els.themeToggleBtn.setAttribute('aria-label', isLight ? 'Koyu temaya geç' : 'Açık temaya geç');
els.themeToggleBtn.setAttribute('aria-pressed', String(isLight));
}
}
applyTheme(document.documentElement.dataset.theme || 'dark', false);
if (els.themeToggleBtn) {
els.themeToggleBtn.addEventListener('click', () => {
const next = document.documentElement.dataset.theme === 'light' ? 'dark' : 'light';
applyTheme(next, true);
showToast(next === 'light' ? 'Açık tema etkinleştirildi.' : 'Koyu tema etkinleştirildi.', 'info', 'theme');
});
}
if (window.matchMedia) {
window.matchMedia('(prefers-color-scheme: light)').addEventListener('change', (e) => {
let saved = null;
try { saved = localStorage.getItem('ozevpn_theme'); } catch {}
if (!saved) applyTheme(e.matches ? 'light' : 'dark', false);
});
}
function updateMaskButtonUI() {
if (!els.maskIpBtn) return;
if (els.maskIpLabel) els.maskIpLabel.textContent = maskSensitiveIP ? 'IP Gizli' : 'IP Gizle';
setUseIcon(els.maskIpIcon, maskSensitiveIP ? 'ico-eye-off' : 'ico-eye');
els.maskIpBtn.setAttribute('aria-pressed', String(maskSensitiveIP));
}
function renderNetInfo() {
if (maskSensitiveIP) {
const ctry = lastNetInfo && lastNetInfo.country && lastNetInfo.country !== 'AUTO' ? ` · ${lastNetInfo.country}` : '';
const hint = `Yerel Ağ Gizli${ctry}`;
els.modemHint.textContent = hint;
els.modemHint.title = hint;
els.dnsInfo.textContent = 'Maskeli';
els.dnsInfo.title = 'Maskeli';
els.ipv6Info.textContent = lastNetInfo ? (lastNetInfo.ipv6_active ? 'Aktif' : 'Kapalı') : 'Gizli';
return;
}
if (!lastNetInfo) {
els.modemHint.textContent = 'Taranıyor...';
els.dnsInfo.textContent = '—';
els.ipv6Info.textContent = '—';
return;
}
const ni = lastNetInfo;
const ctry = ni.country && ni.country !== 'AUTO' ? ` · ${ni.country}` : '';
const hint = (ni.modem_hint || 'Tespit edilemedi') + ctry;
const dns = (ni.dns_servers && ni.dns_servers.length) ? ni.dns_servers.slice(0, 2).join(', ') : 'Otomatik';
els.modemHint.textContent = hint;
els.modemHint.title = hint;
els.dnsInfo.textContent = dns;
els.dnsInfo.title = dns;
els.ipv6Info.textContent = ni.ipv6_active ? 'Aktif' : 'Kapalı';
}
function renderProbeSummary() {
if (!lastProbeReport) return;
const rep = lastProbeReport;
const t = rep.trace || {};
if (t.ip) {
const viaTxt = rep.via_proxy ? 'OzeVPN Tüneli' : 'Direkt Hat';
const shownIP = maskSensitiveIP ? '•••.•••.•••.•••' : t.ip;
const exitStr = t.via_tor ? `Tor · ${t.loc}` : `${t.colo || '—'} · ${t.loc || '—'}`;
if (els.coloBadge) els.coloBadge.textContent = t.loc ? regionName(t.loc) + (t.via_tor ? ' · Tor' : '') : '—';
if (els.nodeExitVal) els.nodeExitVal.textContent = exitStr;
renderHealth();
els.traceSummary.textContent = `IP: ${shownIP} · Bölge: ${t.loc || '?'} · Sunucu: ${t.colo || '?'} · ${viaTxt} (${rep.timestamp})`;
} else {
els.traceSummary.textContent = 'Trace bilgisi alınamadı.';
}
}
updateMaskButtonUI();
renderNetInfo();
if (els.maskIpBtn) {
els.maskIpBtn.addEventListener('click', () => {
maskSensitiveIP = !maskSensitiveIP;
try { localStorage.setItem('ozevpn_mask_ip', maskSensitiveIP ? '1' : '0'); } catch {}
updateMaskButtonUI();
renderNetInfo();
renderProbeSummary();
showToast(maskSensitiveIP ? 'IP ve modem bilgileri maskelendi.' : 'IP maskeleme kapatıldı.', 'info', 'ip-mask');
});
}
function setAppInert(isInert) {
if (els.appShell && 'inert' in els.appShell) {
els.appShell.inert = isInert;
}
}
function getFocusableElements(container) {
return Array.from(container.querySelectorAll(
'button:not([disabled]), [href], input:not([disabled]), select:not([disabled]), textarea:not([disabled]), [tabindex]:not([tabindex="-1"])'
)).filter(el => el.offsetParent !== null && !el.closest('.hidden'));
}
function openModal(overlayEl, triggerEl) {
setToolsMenuOpen(false, false);
const candidate = triggerEl || document.activeElement;
if (candidate && candidate !== document.body && !candidate.classList?.contains('skip-link') && els.appShell?.contains(candidate)) {
lastFocusedBeforeModal = candidate;
} else {
lastFocusedBeforeModal = els.powerBtn;
}
activeModal = overlayEl;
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
function closeModal(overlayEl) {
overlayEl.classList.add('hidden');
if (activeModal === overlayEl) activeModal = null;
const anyOpen = !els.wizardOverlay.classList.contains('hidden') || !els.confirmOverlay.classList.contains('hidden');
if (!anyOpen) setAppInert(false);
const target = (lastFocusedBeforeModal && !lastFocusedBeforeModal.classList?.contains('skip-link') && lastFocusedBeforeModal.offsetParent !== null)
? lastFocusedBeforeModal
: els.powerBtn;
if (target && typeof target.focus === 'function') {
target.focus({ preventScroll: true });
}
lastFocusedBeforeModal = null;
}
document.addEventListener('keydown', (e) => {
if (activeModal) {
if (e.key === 'Escape') {
e.preventDefault();
if (activeModal === els.confirmOverlay) finishConfirm(false);
else if (activeModal === els.wizardOverlay) closeModal(els.wizardOverlay);
return;
}
if (e.key === 'Tab') {
const focusables = getFocusableElements(activeModal);
if (focusables.length === 0) return;
const first = focusables[0];
const last = focusables[focusables.length - 1];
if (e.shiftKey) {
if (document.activeElement === first || !activeModal.contains(document.activeElement)) {
e.preventDefault();
last.focus();
}
} else {
if (document.activeElement === last || !activeModal.contains(document.activeElement)) {
e.preventDefault();
first.focus();
}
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
function askConfirm(title, desc, okLabel, triggerEl) {
return new Promise((resolve) => {
confirmResolve = resolve;
els.confirmTitle.textContent = title;
els.confirmDesc.textContent = desc;
els.confirmOkBtn.textContent = okLabel || 'Onayla';
openModal(els.confirmOverlay, triggerEl);
});
}
function finishConfirm(answer) {
const r = confirmResolve;
confirmResolve = null;
closeModal(els.confirmOverlay);
if (r) r(answer);
}
els.confirmCancelBtn.addEventListener('click', () => finishConfirm(false));
els.confirmOkBtn.addEventListener('click', () => finishConfirm(true));
els.confirmOverlay.addEventListener('click', (e) => {
if (e.target === els.confirmOverlay) finishConfirm(false);
});
function getSessionToken() {
const m = document.querySelector('meta[name="ozevpn-token"]');
return m ? (m.getAttribute('content') || '').trim() : '';
}
async function api(path, opts = {}, timeoutMs = 15000) {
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
data = { error: res.ok ? '' : 'Sunucu beklenmeyen bir yanıt döndürdü.' };
}
}
if (!res.ok) {
if (res.status === 429) {
throw new Error(data.error || 'Çok fazla eşzamanlı istek; birkaç saniye bekleyip tekrar dene.');
}
throw new Error(data.error || `İstek başarısız (HTTP ${res.status})`);
}
return data;
} catch (err) {
if (err && err.name === 'AbortError') {
throw new Error('İstek zaman aşımına uğradı; tekrar dene.');
}
throw err;
} finally {
clearTimeout(timer);
}
}
function setOfflineState(isOffline) {
if (!els.offlineBanner) return;
els.offlineBanner.classList.toggle('hidden', !isOffline);
if (isOffline) {
els.statusText.textContent = 'Servis Yanıt Vermiyor';
els.statusSub.textContent = 'OzeVPN arka plan sunucusuyla bağlantı kesildi.';
}
}
async function saveConfig() {
appConfig = await api('/api/config', {
method: 'POST',
body: JSON.stringify(appConfig),
});
}
async function commitConfig(mutator, logMsg, hotReload = false) {
if (!appConfig) return false;
const snapshot = JSON.parse(JSON.stringify(appConfig));
try {
mutator(appConfig);
renderConfig();
await saveConfig();
renderConfig();
if (logMsg) addLog(logMsg);
if (hotReload && engineStatus && engineStatus.running) {
try {
const r = await api('/api/reload', { method: 'POST' }, 15000);
const msg = r.message || 'Kurallar anında yenilendi.';
addLog(msg);
showToast(msg, 'ok', 'hot-reload');
} catch (rErr) {
addLog('Canlı kural yenileme uyarısı: ' + rErr.message);
showToast('Kural yenileme uyarısı: ' + rErr.message, 'error');
}
} else if (logMsg) {
showToast(logMsg, 'ok', 'config-save');
}
return true;
} catch (err) {
appConfig = snapshot;
renderConfig();
addLog('Ayar kaydedilemedi: ' + err.message);
showToast('Ayar kaydedilemedi: ' + err.message, 'error');
return false;
}
}
function renderInstall() {
if (!installStatus) return;
const elev = !!installStatus.elevated_task_enabled;
if (elev) {
els.installBadge.textContent = 'Otomatik başlar';
els.installBadge.classList.add('ok');
els.residentTitle.textContent = 'Açılışta otomatik başlar: Açık';
els.residentSub.textContent = 'Windows her açıldığında onay sormadan tüm sistem modunda başlar ve bağlanır.';
els.toggleResidentBtn.textContent = 'Aç/Kapa Yap';
} else if (installStatus.resident_enabled) {
els.installBadge.textContent = 'Yerleşik';
els.installBadge.classList.remove('ok');
els.residentTitle.textContent = 'Yerleşik Başlangıç: Aktif';
els.residentSub.textContent = 'Windows her açıldığında sessizce başlar ve bağlanır.';
els.toggleResidentBtn.textContent = 'Aç/Kapa Yap';
} else {
els.installBadge.textContent = 'Aç/Kapa';
els.installBadge.classList.remove('ok');
els.residentTitle.textContent = 'Yerleşik Başlangıç: Kapalı';
els.residentSub.textContent = 'Aç/Kapa modunda — sadece sen açınca çalışır.';
els.toggleResidentBtn.textContent = 'Yerleşik Yap';
}
if (els.setupAdminTaskBtn && els.adminTaskTitle && els.adminTaskSub) {
if (elev) {
els.adminTaskTitle.textContent = 'Açılışta otomatik başlat: Açık';
els.adminTaskSub.textContent = 'Windows her açılışta onay sormadan tüm sistem modunda başlar ve bağlanır.';
els.setupAdminTaskBtn.textContent = 'Aktif';
els.setupAdminTaskBtn.className = 'btn secondary sm nowrap tun-active';
els.setupAdminTaskBtn.disabled = true;
} else {
const isAdm = !!(engineStatus && engineStatus.is_admin);
els.adminTaskTitle.textContent = 'Açılışta otomatik başlat';
els.adminTaskSub.textContent = isAdm
? 'Şu an Yönetici modundasın — tek tıkla her açılışta otomatik (UAC\'siz) başlasın.'
: 'Bir kez yönetici onayı ver; sonra her açılışta sormadan tüm sistem modunda başlar.';
els.setupAdminTaskBtn.textContent = isAdm ? 'Görevi Kur' : '1 Kez Kur';
els.setupAdminTaskBtn.className = 'btn primary sm nowrap';
els.setupAdminTaskBtn.disabled = false;
}
}
}
function formatBytes(n) {
const b = Number(n) || 0;
if (b < 1024) return `${b} B`;
if (b < 1048576) return `${(b / 1024).toFixed(1)} KB`;
if (b < 1073741824) return `${(b / 1048576).toFixed(1)} MB`;
return `${(b / 1073741824).toFixed(2)} GB`;
}
function maskLanAddr(addr) {
if (!addr || !maskSensitiveIP) return addr;
return addr.replace(/^(\d+\.\d+)\.\d+\.\d+/, '$1.•••.•••');
}
function renderStatus() {
if (!engineStatus) return;
const st = (engineStatus.state || 'Disconnected').toLowerCase();
const isConn = st === 'connected';
const isConnIng = st === 'connecting';
const stateStr = isConn ? 'connected' : isConnIng ? 'connecting' : 'disconnected';
els.powerBtn.className = 'power-btn ' + stateStr;
els.powerBtn.setAttribute('aria-pressed', String(isConn));
els.powerBtn.setAttribute('aria-label', isConn ? 'Bağlantıyı Kes' : isConnIng ? 'Bağlanıyor' : 'Bağlan');
els.brandDot.className = 'brand-mark ' + (isConn ? 'connected' : isConnIng ? 'connecting' : '');
if (els.cockpitHero) els.cockpitHero.dataset.state = stateStr;
if (els.routeSchematic) els.routeSchematic.dataset.state = stateStr;
if (els.nodeDeviceVal) {
els.nodeDeviceVal.textContent = engineStatus.kill_switch_active ? 'Kill Switch' : 'Windows';
}
const layerShort = engineStatus.is_admin ? 'ozevpn0 TUN' : 'Proxy :10808';
if (els.protoBadge) {
els.protoBadge.textContent = scope().badge;
els.protoBadge.title = engineStatus.capture_layer || layerShort;
}
if (els.nodeLayerVal) {
els.nodeLayerVal.textContent = layerShort;
}
if (els.nodeTunnelVal) {
if (isConn) {
if (engineStatus.warp_native_wg) els.nodeTunnelVal.textContent = 'WARP WG UDP';
else if (engineStatus.active_profile === 'custom') els.nodeTunnelVal.textContent = 'Özel Sunucu';
else if (engineStatus.tor_alive) els.nodeTunnelVal.textContent = 'Tor EU';
else els.nodeTunnelVal.textContent = 'WARP Proxy';
} else if (isConnIng) {
els.nodeTunnelVal.textContent = 'El Sıkışma...';
} else {
els.nodeTunnelVal.textContent = 'Beklemede';
}
}
if (els.uptimeBadge) {
if (isConn && engineStatus.uptime_sec > 0) {
els.uptimeBadge.textContent = formatDuration(engineStatus.uptime_sec);
els.uptimeBadge.classList.remove('hidden');
} else {
els.uptimeBadge.classList.add('hidden');
}
}
if (els.liveTrafficVal) {
if (isConn) {
const tot = (engineStatus.total_down_bytes || 0) + (engineStatus.total_up_bytes || 0);
els.liveTrafficVal.textContent = `↓ ${formatBytes(engineStatus.down_bps)}/s · ↑ ${formatBytes(engineStatus.up_bps)}/s · ${formatBytes(tot)}`;
} else {
els.liveTrafficVal.textContent = '—';
}
}
if (els.lanShareBar && els.lanShareAddr) {
const wantShare = !!(appConfig && appConfig.share_lan_proxy) || !!engineStatus.lan_share_active;
els.lanShareBar.classList.toggle('hidden', !wantShare);
if (wantShare) {
const addr = engineStatus.lan_share_addr;
els.lanShareAddr.textContent = (isConn && addr)
? `Wi-Fi Proxy: ${maskLanAddr(addr)}`
: 'Bağlanınca telefon/TV proxy adresi burada görünür';
if (els.copyLanBtn) els.copyLanBtn.disabled = !(isConn && addr);
}
}
if (isConn) {
els.statusText.textContent = 'Bağlı';
els.statusSub.textContent = scope().sub;
} else if (isConnIng) {
els.statusText.textContent = 'Bağlanıyor...';
els.statusSub.textContent = 'Güvenli bağlantı kuruluyor...';
} else {
els.statusText.textContent = 'Bağlı Değil';
els.statusSub.textContent = engineStatus.last_error
? `Hata: ${engineStatus.last_error}`
: 'Hazır — Tek tıkla engelsiz ve düşük pingli bağlantıya geç';
}
if (els.relaunchAdminBtn) {
const labelSpan = els.relaunchAdminBtn.querySelector('.btn-label');
if (engineStatus.is_admin) {
if (labelSpan) labelSpan.textContent = 'Tüm sistem açık';
els.relaunchAdminBtn.classList.add('tun-active');
els.relaunchAdminBtn.disabled = true;
els.relaunchAdminBtn.title = 'Tüm sistem modu açık: tüm uygulamalar ve oyunlar tünelden geçiyor';
} else {
if (labelSpan) labelSpan.textContent = 'Tüm sisteme aç';
els.relaunchAdminBtn.classList.remove('tun-active');
els.relaunchAdminBtn.disabled = false;
els.relaunchAdminBtn.title = 'Roblox masaüstü ve oyun UDP trafiği için Yönetici (TUN) modunda aç';
}
}
renderInstall();
if (isConn !== wasConnected) {
// Measure what sites see right after (re)connecting, also when the tray or autostart connected.
lastProbeReport = null;
if (els.coloBadge) els.coloBadge.textContent = '—';
if (isConn) setTimeout(() => maybeTrace(true), 1500);
wasConnected = isConn;
}
if (!!engineStatus.tor_alive !== torWasAlive) {
// The web exit changed (country picked or cleared): the last measurement is stale.
torWasAlive = !!engineStatus.tor_alive;
torSince = Date.now();
lastProbeReport = null;
}
renderHealth();
}
let wasConnected = false, torWasAlive = false, torSince = 0, traceAt = 0;
function maybeTrace(force) {
if (!force && Date.now() - traceAt < 30000) return;
traceAt = Date.now();
void refreshExitTrace();
}
// One plain-language summary: a verdict line plus Bağlantı / Konum / Kill Switch / Kapsam rows.
// What the tunnel covers, by mode and admin rights (hero sub-line, Kapsam badge and row).
function scope() {
const m = (appConfig && appConfig.mode) || 'full', a = !!(engineStatus && engineStatus.is_admin);
if (m === 'pac') return { badge: 'Seçili siteler', sub: 'Seçtiğin siteler şifreli tünelden geçiyor', row: 'Yalnızca seçtiğin siteler tünelden geçer; diğerleri normal internetten' };
if (!a) return { badge: 'Tarayıcı', sub: 'Tarayıcı trafiğin şifreli tünelden geçiyor', row: 'Yalnızca tarayıcı ve proxy kullanan uygulamalar (oyunlar için yönetici modu)' };
if (m === 'smart') return { badge: 'Tüm sistem', sub: 'Trafiğin şifreli tünelden geçiyor (TR siteleri direkt)', row: 'Tüm uygulamalar tünelden geçer; e-Devlet ve TR bankalar direkt' };
return { badge: 'Tüm sistem', sub: 'Tüm trafiğin şifreli tünelden geçiyor', row: 'Tüm uygulamalar ve oyunlar tünelden geçer' };
}
function renderHealth() {
if (!els.healthList || !engineStatus) return;
const s = engineStatus, st = (s.state || '').toLowerCase(), on = st === 'connected';
const cc = (appConfig && appConfig.tor_exit_country) || '';
const rep = lastProbeReport, t = rep && rep.trace;
const rows = [on ? ['ok', 'Bağlantı', 'Açık — trafiğin şifreli tünelden geçiyor']
: st === 'connecting' ? ['wait', 'Bağlantı', 'Kuruluyor...']
: s.last_error ? ['bad', 'Bağlantı', 'Kurulamadı: ' + s.last_error]
: ['off', 'Bağlantı', 'Kapalı — internetin normal, koruma yok']];
if (on) {
const L = 'Sitelerin gördüğü konum';
if (appConfig && appConfig.mode === 'pac') rows.push(['off', L, "Seçtiğin siteler gerçek IP'ni görmez; diğer siteler görür"]);
else if (appConfig && appConfig.disable_startup_net_probe) rows.push(['off', L, 'Otomatik ölçüm kapalı (Siteler & Test sekmesinden ölçebilirsin)']);
else if (cc && !s.tor_alive) rows.push(['wait', L, `${regionName(cc)} çıkışı hazırlanıyor (Tor, 1 dakikaya kadar sürebilir)`]);
else if (!t || !t.loc) { rows.push(['wait', L, 'Ölçülüyor...']); maybeTrace(false); }
else {
const where = regionName(t.loc) + (t.via_tor ? ' (Tor)' : '');
const match = !cc || (t.via_tor && t.loc.toLowerCase() === cc);
// Neither Tor nor WARP and no own server: the measurement left without the tunnel.
if (!t.via_tor && t.warp === 'off' && (appConfig && appConfig.engine_profile) !== 'custom') rows.push(['bad', L, `${where} — gerçek IP'n görünüyor, tünel devrede değil`]);
else if (match) rows.push(['ok', L, cc ? `${where} — seçtiğin ülke, doğrulandı` : `${where} — gerçek IP'n gizli`]);
else if (traceAt < torSince + 15000) { rows.push(['wait', L, 'Seçtiğin ülke kontrol ediliyor...']); maybeTrace(false); }
else rows.push(['bad', L, `${where} — seçtiğin ${regionName(cc)} değil; web hızlı tünelden çıkıyor`]);
}
}
const ksOn = !!(appConfig && appConfig.kill_switch);
rows.push(s.kill_switch_active ? ['ok', 'Kill Switch', 'Açık — tünel koparsa internet kesilir, IP sızmaz']
: ksOn && on ? ['bad', 'Kill Switch', 'Açık ama devrede değil — yönetici modu gerekiyor']
: ksOn ? ['off', 'Kill Switch', 'Bağlanınca devreye girer']
: ['off', 'Kill Switch', 'Kapalı — tünel koparsa trafik korumasız sürer']);
rows.push([on && s.is_admin && appConfig && appConfig.mode !== 'pac' ? 'ok' : 'off', 'Kapsam', scope().row]);
els.healthList.replaceChildren(...rows.map(([l, k, v]) => {
const li = document.createElement('li');
li.dataset.l = l;
const b = document.createElement('b');
b.textContent = k;
li.append(b, v);
return li;
}));
const bad = rows.find((r) => r[0] === 'bad');
const [lvl, txt] = !on ? (st === 'connecting' ? ['wait', 'Bağlanıyor...'] : bad ? ['bad', 'Bağlanılamadı — ayrıntı aşağıda']
: ['off', 'Koruma kapalı. Bağlanmak için vaşağa bas.'])
: bad ? ['bad', `Bağlısın ama dikkat: ${bad[1]}`]
: rows.some((r) => r[0] === 'wait') ? ['wait', 'Bağlısın, kontroller sürüyor...']
: ['ok', 'Her şey yolunda — korunuyorsun'];
els.healthVerdict.dataset.l = lvl;
els.healthVerdict.textContent = txt;
}
const MODE_HINTS = {
full: 'Tüm engelli siteler ve servisler ek ayar yapmadan şifreli tünelden açılır.',
smart: 'e-Devlet, TR bankalar ve oyun indirmeleri direkt hatta kalır; kalanı tünelden akar.',
pac: 'Yalnızca Siteler & Test sekmesinde seçtiğin alan adları tünele girer.',
};
const regionName = (() => {
try { const d = new Intl.DisplayNames(['tr'], { type: 'region' }); return (c) => d.of(c.toUpperCase()); } catch { return (c) => c.toUpperCase(); }
})();
function renderExitCountry() {
const sel = els.exitCountrySelect;
if (!sel || !appConfig) return;
const cc = appConfig.tor_exit_country || '';
const custom = appConfig.engine_profile === 'custom';
if ([...sel.options].some((o) => o.value === cc)) sel.value = cc;
sel.disabled = custom;
els.exitCountryHint.textContent = custom ? 'Özel sunucu kullanılırken çıkış konumu sunucunun ülkesidir.'
: cc ? `Web siteleri: ${regionName(cc)} (Tor, daha yavaş). Oyun, Discord ve UDP: hızlı tünel.`
: 'Web sitelerinin seni hangi ülkeden göreceği. Otomatik en hızlısı.';
renderHealth();
}
async function loadExitCountries() {
try {
const r = await api('/api/tor/countries', {}, 5000);
const sel = els.exitCountrySelect;
sel.replaceChildren(new Option('Otomatik (Önerilen)', ''));
const group = (label, list) => {
if (!list.length) return;
const g = document.createElement('optgroup');
g.label = label;
list.forEach((c) => g.append(new Option(`${regionName(c.code)}  ${'●'.repeat(c.speed)}${'○'.repeat(3 - c.speed)}`, c.code)));
sel.append(g);
};
const byName = (a, b) => regionName(a.code).localeCompare(regionName(b.code), 'tr');
group('Hızlı', r.countries.filter((c) => c.suggested).sort(byName));
group('Diğer (daha yavaş)', r.countries.filter((c) => !c.suggested).sort(byName));
renderExitCountry();
} catch {}
}
function renderConfig() {
if (!appConfig) return;
renderExitCountry();
document.querySelectorAll('.mode-row').forEach(btn => {
const isAct = btn.dataset.mode === appConfig.mode;
btn.classList.toggle('active', isAct);
btn.setAttribute('aria-pressed', String(isAct));
});
if (els.modeHintText) {
els.modeHintText.textContent = MODE_HINTS[appConfig.mode] || MODE_HINTS.full;
}
els.engineProfileSelect.value = appConfig.engine_profile || 'hybrid_eu';
els.protocolSelect.value = appConfig.protocol || 'Auto';
els.customServerInput.placeholder = appConfig.custom_server_set
? 'Kayıtlı özel sunucu aktif (değiştirmek için yenisini yapıştır)'
: 'vless:// veya WireGuard .conf yapıştır';
els.customServerBox.classList.toggle('hidden', els.engineProfileSelect.value !== 'custom');
if (els.adBlockToggle) els.adBlockToggle.checked = !!appConfig.ad_block_speed;
if (els.killSwitchToggle) els.killSwitchToggle.checked = !!appConfig.kill_switch;
if (els.shareLanToggle) els.shareLanToggle.checked = !!appConfig.share_lan_proxy;
if (els.blockLanToggle) els.blockLanToggle.checked = !!appConfig.block_lan;
if (els.disableNetProbeToggle) els.disableNetProbeToggle.checked = !!appConfig.disable_startup_net_probe;
if (els.autoUpdateToggle) els.autoUpdateToggle.checked = !appConfig.disable_update_check;
if (els.clearServerBtn) els.clearServerBtn.classList.toggle('hidden', !appConfig.custom_server_set);
if (els.torBridgeToggle) els.torBridgeToggle.checked = !!appConfig.tor_bridge;
if (els.advancedSettings && (appConfig.engine_profile === 'custom' || appConfig.tor_bridge)) {
els.advancedSettings.open = true;
}
renderPresets(els.bypassPresets, appConfig.bypass_presets);
renderPresets(els.tunnelPresets, appConfig.tunnel_presets);
renderChips(els.customBypassChips, appConfig.custom_bypass || [], 'bypass');
renderChips(els.customTunnelChips, appConfig.custom_tunnel || [], 'tunnel');
}
function renderPresets(container, list) {
container.replaceChildren();
(list || []).forEach(p => {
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
const target = (cfg.bypass_presets || []).concat(cfg.tunnel_presets || []).find(item => item.id === p.id);
if (target) target.enabled = nextVal;
}, `Liste güncellendi: ${p.name}`, true);
cb.disabled = false;
});
row.append(info, cb);
container.appendChild(row);
});
}
function renderChips(container, domains, kind) {
container.replaceChildren();
domains.forEach(d => {
const chip = document.createElement('span');
chip.className = 'chip mono';
const textSpan = document.createElement('span');
textSpan.className = 'chip-text';
textSpan.textContent = d;
const btn = document.createElement('button');
btn.type = 'button';
btn.title = `${d} sil`;
btn.setAttribute('aria-label', `${d} sitesini listeden sil`);
btn.appendChild(createSVGIcon('ico-x', 'ico ico-xs'));
btn.addEventListener('click', async () => {
btn.disabled = true;
showInlineError(kind === 'bypass' ? els.bypassErr : els.tunnelErr, kind === 'bypass' ? els.customBypassInput : els.customTunnelInput, '');
await commitConfig((cfg) => {
if (kind === 'bypass') cfg.custom_bypass = (cfg.custom_bypass || []).filter(x => x !== d);
else cfg.custom_tunnel = (cfg.custom_tunnel || []).filter(x => x !== d);
}, `Site silindi: ${d}`, true);
});
chip.append(textSpan, btn);
container.appendChild(chip);
});
}
function syncWizardChoicesUI() {
els.wizardInstallChoices.querySelectorAll('.wizard-choice').forEach(b => {
const active = b.dataset.install === wizardInstallChoice;
b.classList.toggle('active', active);
b.setAttribute('aria-pressed', String(active));
});
els.wizardModeChoices.querySelectorAll('.wizard-choice').forEach(b => {
const active = b.dataset.mode === wizardModeChoice;
b.classList.toggle('active', active);
b.setAttribute('aria-pressed', String(active));
});
}
function openWizard(triggerEl) {
wizardInstallChoice = (installStatus && (installStatus.elevated_task_enabled || installStatus.resident_enabled))
? 'resident_admin'
: (appConfig && appConfig.setup_completed ? (appConfig.install_style === 'resident' ? 'resident_admin' : 'on_demand') : 'resident_admin');
if (appConfig && appConfig.setup_completed && (appConfig.mode === 'full' || appConfig.mode === 'smart')) {
wizardModeChoice = appConfig.mode;
} else {
wizardModeChoice = 'full';
}
showInlineError(els.wizardError, null, '');
syncWizardChoicesUI();
openModal(els.wizardOverlay, triggerEl);
}
async function refreshStatus(force) {
if (appShuttingDown || relaunchingAdmin || (busy && !force)) return;
if (statusInFlight && !force) return;
statusInFlight = true;
const seq = ++statusSeq;
try {
const fresh = await api('/api/status', {}, 6000);
if (seq !== statusSeq || appShuttingDown || relaunchingAdmin) return;
engineStatus = fresh;
if (consecutiveStatusFails > 0) {
consecutiveStatusFails = 0;
setOfflineState(false);
addLog('Arka plan servisiyle bağlantı yeniden kuruldu.');
showToast('Arka plan servisiyle bağlantı yeniden kuruldu.', 'ok', 'online');
}
renderStatus();
} catch (err) {
if (seq !== statusSeq || appShuttingDown || relaunchingAdmin) return;
consecutiveStatusFails++;
if (consecutiveStatusFails === 1) addLog('Durum alınamadı: ' + err.message);
if (consecutiveStatusFails >= 2) setOfflineState(true);
} finally {
statusInFlight = false;
}
}
function startPolling() {
if (pollTimer) clearInterval(pollTimer);
pollTimer = setInterval(() => {
if (!document.hidden) void refreshStatus(false);
}, 5000);
}
document.addEventListener('visibilitychange', () => {
if (!document.hidden) void refreshStatus(true);
});
async function refreshNetInfo() {
try {
lastNetInfo = await api('/api/netinfo', {}, 10000);
renderNetInfo();
} catch {
if (!maskSensitiveIP) {
els.modemHint.textContent = 'Alınamadı';
els.modemHint.title = 'Ağ bilgisi alınamadı';
}
}
}
async function refreshExitTrace() {
if (appConfig && appConfig.disable_startup_net_probe) return;
try {
const t = await api('/api/trace', {}, 9000);
if (t && t.ip) {
lastProbeReport = { timestamp: nowStamp(), via_proxy: !!(engineStatus && engineStatus.running), trace: t };
renderProbeSummary();
}
} catch {}
}
async function togglePower() {
if (busy) return;
busy = true;
els.powerBtn.disabled = true;
let connectedNow = false;
try {
const isRunning = engineStatus && engineStatus.running;
if (isRunning) {
addLog('OzeVPN motoru durduruluyor...');
await api('/api/disconnect', { method: 'POST' }, 20000);
if (els.coloBadge) els.coloBadge.textContent = '—';
if (els.nodeExitVal) els.nodeExitVal.textContent = '—';
addLog('Bağlantı kesildi, sistem normal hatta döndü.');
showToast('Bağlantı kesildi — normal internete dönüldü.', 'info', 'power');
} else {
els.powerBtn.className = 'power-btn connecting';
if (els.cockpitHero) els.cockpitHero.dataset.state = 'connecting';
if (els.routeSchematic) els.routeSchematic.dataset.state = 'connecting';
els.statusText.textContent = 'Bağlanıyor...';
els.statusSub.textContent = 'Anadolu Vaşağı en hızlı WARP sunucusunu seçiyor...';
addLog('OzeVPN v6.2 (sing-box Hibrit Motor) başlatılıyor...');
const res = await api('/api/connect', { method: 'POST' }, 60000);
(res.logs || []).forEach(addLog);
connectedNow = true;
showToast('OzeVPN bağlandı — şifreli tünel aktif.', 'ok', 'power');
}
} catch (err) {
addLog('Hata: ' + err.message);
showToast('Bağlantı hatası: ' + err.message, 'error', 'power-err');
} finally {
busy = false;
els.powerBtn.disabled = false;
await refreshStatus(true);
if (connectedNow) void refreshExitTrace();
}
}
async function runProbe() {
els.probeBtn.disabled = true;
const origLabel = els.probeBtn.querySelector('span');
if (origLabel) origLabel.textContent = 'Ölçülüyor...';
els.probeGrid.replaceChildren();
const loading = document.createElement('div');
loading.className = 'probe-empty';
loading.textContent = 'Discord, Roblox, Pastebin, Google ve e-Devlet ölçülüyor...';
els.probeGrid.appendChild(loading);
try {
const rep = await api('/api/probe', {}, 25000);
lastProbeReport = rep;
renderProbeSummary();
els.probeGrid.replaceChildren();
let okCount = 0;
(rep.targets || []).forEach(item => {
if (item.reachable) okCount++;
const card = document.createElement('div');
card.className = 'probe-item ' + (item.reachable ? 'ok' : 'fail');
const top = document.createElement('div');
top.className = 'probe-top';
const nameSpan = document.createElement('span');
nameSpan.textContent = item.name || '';
const msSpan = document.createElement('span');
msSpan.className = 'probe-ms mono';
msSpan.textContent = item.reachable ? `${item.latency_ms} ms` : 'Engelli';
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
errDiv.textContent = item.reachable ? `HTTP ${item.status_code}` : (item.error || 'Ulaşılamadı');
card.append(top, bar, errDiv);
els.probeGrid.appendChild(card);
});
showToast(`Erişim testi tamamlandı: ${okCount}/${(rep.targets || []).length} hedef erişilebilir.`, okCount > 0 ? 'ok' : 'error', 'probe');
} catch (err) {
els.probeGrid.replaceChildren();
const errBox = document.createElement('div');
errBox.className = 'probe-empty';
errBox.textContent = 'Test hatası: ' + err.message;
els.probeGrid.appendChild(errBox);
showToast('Erişim testi başarısız: ' + err.message, 'error', 'probe');
} finally {
els.probeBtn.disabled = false;
if (origLabel) origLabel.textContent = 'Test Et';
}
}
els.wizardInstallChoices.addEventListener('click', (e) => {
const btn = e.target.closest('.wizard-choice');
if (!btn) return;
wizardInstallChoice = btn.dataset.install;
syncWizardChoicesUI();
});
els.wizardModeChoices.addEventListener('click', (e) => {
const btn = e.target.closest('.wizard-choice');
if (!btn) return;
wizardModeChoice = btn.dataset.mode;
syncWizardChoicesUI();
});
els.wizardSkipBtn.addEventListener('click', async () => {
closeModal(els.wizardOverlay);
if (appConfig && !appConfig.setup_completed) {
await commitConfig((cfg) => { cfg.setup_completed = true; });
}
});
els.wizardFinishBtn.addEventListener('click', async () => {
els.wizardFinishBtn.disabled = true;
els.wizardSkipBtn.disabled = true;
const wantAdmin = wizardInstallChoice === 'resident_admin';
els.wizardFinishBtn.textContent = wantAdmin ? 'Yönetici İzni İsteniyor...' : 'Kuruluyor ve Bağlanılıyor...';
showInlineError(els.wizardError, null, '');
try {
const res = await api('/api/install/setup', {
method: 'POST',
body: JSON.stringify({
install_style: wantAdmin ? 'resident' : wizardInstallChoice,
require_admin: wantAdmin,
mode: wizardModeChoice,
engine_profile: 'hybrid_eu',
connect_now: true,
}),
}, 60000);
appConfig = res.config;
installStatus = res.install;
renderConfig();
renderInstall();
(res.logs || []).forEach(addLog);
closeModal(els.wizardOverlay);
if (res.relaunching_admin) {
await waitForAdminTakeover('Açılışta otomatik başlatma kuruldu, bağlanılıyor!');
} else {
await refreshStatus(true);
showToast('Kurulum tamamlandı ve OzeVPN başlatıldı.', 'ok', 'wizard');
}
} catch (err) {
showInlineError(els.wizardError, null, 'Kurulum hatası: ' + err.message);
addLog('Kurulum hatası: ' + err.message);
} finally {
els.wizardFinishBtn.disabled = false;
els.wizardSkipBtn.disabled = false;
els.wizardFinishBtn.textContent = 'Kurulumu Tamamla ve Başlat';
}
});
els.openWizardBtn.addEventListener('click', () => openWizard(els.toolsMenuBtn));
if (els.retryConnBtn) {
els.retryConnBtn.addEventListener('click', async () => {
els.retryConnBtn.disabled = true;
els.retryConnBtn.textContent = 'Deneniyor...';
try {
await initApp();
} finally {
els.retryConnBtn.disabled = false;
els.retryConnBtn.textContent = 'Yeniden Dene';
}
});
}
if (els.quitAppBtn) {
els.quitAppBtn.addEventListener('click', async () => {
setToolsMenuOpen(false, false);
const running = !!(engineStatus && engineStatus.running);
const desc = running
? 'Aktif OzeVPN tüneli kesilecek, Windows proxy normale döndürülecek ve arka plan uygulaması tamamen kapanacak.'
: 'OzeVPN arka plan uygulaması kapatılacak. Tekrar açmak için masaüstü kısayolunu kullanabilirsin.';
const ok = await askConfirm('OzeVPN Kapatılsın mı?', desc, 'Evet, Kapat', els.toolsMenuBtn);
if (!ok) return;
els.quitAppBtn.disabled = true;
appShuttingDown = true;
if (pollTimer) clearInterval(pollTimer);
try {
addLog('OzeVPN kapatılıyor...');
await api('/api/shutdown', { method: 'POST' }, 8000);
els.statusText.textContent = 'OzeVPN Kapatıldı';
els.statusSub.textContent = 'Arka plan servisi güvenli şekilde durduruldu. Bu pencereyi kapatabilirsin.';
els.powerBtn.disabled = true;
window.close();
} catch (err) {
appShuttingDown = false;
startPolling();
addLog('Kapatma hatası: ' + err.message);
showToast('Kapatma hatası: ' + err.message, 'error');
els.quitAppBtn.disabled = false;
}
});
}
els.toggleResidentBtn.addEventListener('click', async () => {
const targetStyle = (installStatus && installStatus.resident_enabled) ? 'on_demand' : 'resident';
els.toggleResidentBtn.disabled = true;
const prevTxt = els.toggleResidentBtn.textContent;
els.toggleResidentBtn.textContent = 'Kaydediliyor...';
try {
const res = await api('/api/install/setup', {
method: 'POST',
body: JSON.stringify({
install_style: targetStyle,
mode: appConfig ? appConfig.mode : 'full',
connect_now: false,
}),
}, 20000);
appConfig = res.config;
installStatus = res.install;
renderInstall();
const msg = targetStyle === 'resident' ? 'Yerleşik Mod etkinleştirildi.' : 'Aç/Kapa Moduna geçildi.';
addLog(msg);
showToast(msg, 'ok', 'resident');
} catch (err) {
els.toggleResidentBtn.textContent = prevTxt;
addLog('Kurulum değişikliği hatası: ' + err.message);
showToast('Kurulum değişikliği hatası: ' + err.message, 'error');
} finally {
els.toggleResidentBtn.disabled = false;
}
});
els.powerBtn.addEventListener('click', togglePower);
els.probeBtn.addEventListener('click', runProbe);
els.modeGrid.addEventListener('click', async (e) => {
const row = e.target.closest('.mode-row');
if (!row || !appConfig) return;
const nextMode = row.dataset.mode;
const names = { full: 'Tüm Dünya Engelsiz', smart: 'Hibrit + TR Hız Koruması', pac: 'Sadece Seçili Siteler (PAC)' };
await commitConfig((cfg) => { cfg.mode = nextMode; }, `Mod seçildi: ${names[nextMode] || nextMode}`, true);
});
els.engineProfileSelect.addEventListener('change', async () => {
const nextProfile = els.engineProfileSelect.value;
await commitConfig((cfg) => { cfg.engine_profile = nextProfile; }, `Motor profili seçildi: ${nextProfile}`);
});
els.protocolSelect.addEventListener('change', async () => {
const nextProto = els.protocolSelect.value;
await commitConfig((cfg) => { cfg.protocol = nextProto; }, `WARP protokolü seçildi: ${nextProto}`);
});
async function saveCustomServer() {
const val = els.customServerInput.value.trim();
if (!val) {
showInlineError(els.customServerErr, els.customServerInput, 'Kaydetmek için geçerli bir sunucu bağlantısı veya WireGuard yapılandırması yapıştır.');
return;
}
showInlineError(els.customServerErr, els.customServerInput, '');
els.saveServerBtn.disabled = true;
els.saveServerBtn.textContent = 'Kaydediliyor...';
try {
const ok = await commitConfig((cfg) => { cfg.custom_server = val; }, 'Özel sunucu bağlantısı şifreli kaydedildi.');
if (ok) els.customServerInput.value = '';
else showInlineError(els.customServerErr, els.customServerInput, 'Özel sunucu kaydedilemedi; bağlantıyı kontrol et.');
} finally {
els.saveServerBtn.disabled = false;
els.saveServerBtn.textContent = 'Kaydet';
}
}
els.saveServerBtn.addEventListener('click', saveCustomServer);
els.customServerInput.addEventListener('keydown', (e) => { if (e.key === 'Enter') void saveCustomServer(); });
if (els.adBlockToggle) {
els.adBlockToggle.addEventListener('change', async () => {
const nextVal = els.adBlockToggle.checked;
els.adBlockToggle.disabled = true;
await commitConfig((cfg) => { cfg.ad_block_speed = nextVal; }, `Reklam Kalkanı: ${nextVal ? 'Açık' : 'Kapalı'}`, true);
els.adBlockToggle.disabled = false;
});
}
if (els.torBridgeToggle) {
els.torBridgeToggle.addEventListener('change', async () => {
const nextVal = els.torBridgeToggle.checked;
els.torBridgeToggle.disabled = true;
await commitConfig((cfg) => { cfg.tor_bridge = nextVal; }, `Tor Snowflake Köprü: ${nextVal ? 'Açık (yeniden bağlanınca aktif)' : 'Kapalı'}`);
els.torBridgeToggle.disabled = false;
});
}
if (els.killSwitchToggle) {
els.killSwitchToggle.addEventListener('change', async () => {
const nextVal = els.killSwitchToggle.checked;
els.killSwitchToggle.disabled = true;
await commitConfig((cfg) => { cfg.kill_switch = nextVal; }, `Kill Switch: ${nextVal ? 'Açık (tüm sistem modunda çalışır)' : 'Kapalı'}`);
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
}, `Ev Ağı Paylaşımı (LAN Proxy): ${nextVal ? 'Açık' : 'Kapalı'}`, true);
els.shareLanToggle.disabled = false;
renderStatus();
});
}
if (els.copyLanBtn) {
els.copyLanBtn.addEventListener('click', async () => {
const addr = engineStatus && engineStatus.lan_share_addr;
if (!addr) return;
try {
await navigator.clipboard.writeText(addr);
showToast(`Proxy adresi kopyalandı: ${maskLanAddr(addr)}`, 'ok', 'lan-copy');
} catch {
showToast('Kopyalanamadı — adresi elle seçebilirsin.', 'info', 'lan-copy');
}
});
}
if (els.copyDiagBtn) {
els.copyDiagBtn.addEventListener('click', async () => {
setToolsMenuOpen(false, false);
let hz = {};
try { hz = await api('/api/healthz', {}, 4000); } catch {}
const scrub = (s) => String(s || '')
.replace(/\b(?:\d{1,3}\.){3}\d{1,3}\b/g, '[IP]')
.replace(/(?:[0-9a-f]{2}[:-]){5}[0-9a-f]{2}/gi, '[MAC]')
.replace(/[A-Za-z0-9+/]{38,}={0,2}/g, '[KEY]');
const rawLogs = (els.logBox ? els.logBox.textContent : '').trim().split('\n').slice(-15).map(scrub).join('\n');
const st = engineStatus || {};
const cfg = appConfig || {};
const report = [
'```text',
`OzeVPN Diagnostic · commit=${hz.build_commit || 'dev'} date=${hz.build_date || 'unknown'}`,
`State=${st.state || 'unknown'} AdminTUN=${!!st.is_admin} NativeWG=${!!st.warp_native_wg} SingBox=${!!st.singbox_alive} Tor=${!!st.tor_alive}`,
`Profile=${cfg.engine_profile || '-'} Mode=${cfg.mode || '-'} AdBlock=${!!cfg.ad_block_speed} KillSwitch=${!!cfg.kill_switch} LANShare=${!!st.lan_share_active}`,
'--- Last Logs (Redacted) ---',
rawLogs || '(empty)',
'```'
].join('\n');
try {
await navigator.clipboard.writeText(report);
showToast('Maskeli tanılama raporu panoya kopyalandı.', 'ok', 'diag');
} catch {
showToast('Panoya kopyalanamadı.', 'error', 'diag');
}
});
}
if (els.checkUpdateBtn) {
els.checkUpdateBtn.addEventListener('click', async () => {
setToolsMenuOpen(false, false);
showToast('GitHub sürümü kontrol ediliyor...', 'info', 'upd');
try {
const u = await api('/api/update/check', {}, 8000);
if (u.update_available) {
markUpdateAvailable(u);
addLog(`Yeni sürüm mevcut: ${u.latest} (mevcut: ${u.current}) — ${u.release_url}`);
await offerOneClickUpdate(u);
} else {
addLog(`OzeVPN güncel (${u.current}).`);
showToast(`Güncelsin (${u.current})`, 'ok', 'upd');
}
} catch (e) {
showToast('Sürüm kontrolü başarısız: ' + e.message, 'error', 'upd');
}
});
}
if (els.blockLanToggle) {
els.blockLanToggle.addEventListener('change', async () => {
const nextVal = els.blockLanToggle.checked;
els.blockLanToggle.disabled = true;
await commitConfig((cfg) => { cfg.block_lan = nextVal; }, `Yerel Ağ İzolasyonu: ${nextVal ? 'Açık' : 'Kapalı'}`, true);
els.blockLanToggle.disabled = false;
});
}
if (els.autoUpdateToggle) {
els.autoUpdateToggle.addEventListener('change', async () => {
const enabled = els.autoUpdateToggle.checked;
els.autoUpdateToggle.disabled = true;
await commitConfig((cfg) => { cfg.disable_update_check = !enabled; }, `Otomatik güncelleme kontrolü: ${enabled ? 'Açık' : 'Kapalı'}`);
els.autoUpdateToggle.disabled = false;
});
}
if (els.disableNetProbeToggle) {
els.disableNetProbeToggle.addEventListener('change', async () => {
const nextVal = els.disableNetProbeToggle.checked;
els.disableNetProbeToggle.disabled = true;
await commitConfig((cfg) => { cfg.disable_startup_net_probe = nextVal; }, `Harici başlangıç sorgusu: ${nextVal ? 'Kapalı' : 'Açık'}`);
els.disableNetProbeToggle.disabled = false;
});
}
if (els.clearServerBtn) {
els.clearServerBtn.addEventListener('click', async () => {
els.clearServerBtn.disabled = true;
try {
appConfig = await api('/api/config', {
method: 'POST',
body: JSON.stringify({ ...appConfig, custom_server: '', clear_custom_server: true }),
});
renderConfig();
addLog('Kayıtlı özel sunucu anahtarı güvenli biçimde silindi.');
showToast('Kayıtlı özel sunucu anahtarı silindi.', 'info');
} catch (err) {
addLog('Özel sunucu silinemedi: ' + err.message);
showToast('Özel sunucu silinemedi: ' + err.message, 'error');
} finally {
els.clearServerBtn.disabled = false;
}
});
}
if (els.newIpBtn) {
els.newIpBtn.addEventListener('click', async () => {
setToolsMenuOpen(false, false);
if (!engineStatus || !engineStatus.running) {
const msg = 'Yeni Avrupa IP almak için önce güç düğmesine basıp bağlan.';
addLog(msg);
showToast(msg, 'info', 'new-ip');
return;
}
els.newIpBtn.disabled = true;
showToast('Yeni Avrupa Tor IP alınıyor...', 'info', 'new-ip');
try {
const r = await api('/api/new-identity', { method: 'POST' }, 35000);
const msg = r.message || 'Yeni Avrupa IP alındı.';
addLog(msg);
showToast(msg, 'ok', 'new-ip');
} catch (err) {
addLog('IP yenileme hatası: ' + err.message);
showToast('IP yenileme hatası: ' + err.message, 'error', 'new-ip');
} finally {
els.newIpBtn.disabled = false;
}
});
}
if (els.speedBtn) {
els.speedBtn.addEventListener('click', async () => {
els.speedBtn.disabled = true;
const sp = els.speedBtn.querySelector('span');
if (sp) sp.textContent = 'Ölçülüyor...';
try {
const s = await api('/api/speedtest', {}, 30000);
if (s.error) {
els.traceSummary.textContent = 'Hız testi hatası: ' + s.error;
showToast('Hız testi hatası: ' + s.error, 'error', 'speed');
} else {
const mode = s.via_proxy ? 'OzeVPN Tüneli' : 'Direkt Hat';
const ts = nowStamp();
if (els.speedStrip) {
els.speedStrip.classList.remove('hidden');
els.speedMbps.textContent = `${s.download_mbps} Mbps`;
els.speedPing.textContent = `${s.ping_ms} ms`;
els.speedJitter.textContent = `${s.jitter_ms} ms`;
els.speedPath.textContent = mode;
}
els.traceSummary.textContent = `Hız (${mode}): ${s.download_mbps} Mbps · Ping: ${s.ping_ms} ms · Jitter: ${s.jitter_ms} ms (${ts})`;
addLog(`Hız testi (${mode}): ${s.download_mbps} Mbps | Ping ${s.ping_ms} ms | Jitter ${s.jitter_ms} ms`);
showToast(`Hız: ${s.download_mbps} Mbps · Ping: ${s.ping_ms} ms`, 'ok', 'speed');
}
} catch (err) {
els.traceSummary.textContent = 'Hız testi hatası: ' + err.message;
addLog('Hız testi hatası: ' + err.message);
showToast('Hız testi hatası: ' + err.message, 'error', 'speed');
} finally {
els.speedBtn.disabled = false;
if (sp) sp.textContent = 'Hız Ölç';
}
});
}
async function runRescueTest() {
const dom = els.rescueInput.value.trim();
if (!dom) {
els.rescueInput.setAttribute('aria-invalid', 'true');
els.rescueResult.textContent = 'Kontrol etmek istediğin bir site adresi yaz (örn: wattpad.com).';
els.rescueInput.focus();
return;
}
els.rescueInput.removeAttribute('aria-invalid');
els.rescueTestBtn.disabled = true;
els.rescueAddBtn.disabled = true;
els.rescueTestBtn.textContent = 'Test ediliyor...';
els.rescueResult.textContent = 'Direkt, Tünel ve Avrupa Tor yolları test ediliyor...';
try {
const r = await api('/api/rescue', { method: 'POST', body: JSON.stringify({ domain: dom, add_to_eu: false }) }, 25000);
const parts = (r.paths || []).map(p => `${p.path}: ${p.reachable ? 'OK ' + p.latency_ms + ' ms' : 'Engelli (' + (p.error || 'Hata') + ')'}`);
els.rescueResult.textContent = `${r.domain} → ${parts.join(' | ')} (Öneri: ${r.recommended})`;
} catch (err) {
els.rescueResult.textContent = 'Test hatası: ' + err.message;
} finally {
els.rescueTestBtn.disabled = false;
els.rescueAddBtn.disabled = false;
els.rescueTestBtn.textContent = 'Kontrol Et';
}
}
async function runRescueAdd() {
const dom = els.rescueInput.value.trim();
if (!dom) {
els.rescueInput.setAttribute('aria-invalid', 'true');
els.rescueResult.textContent = 'Avrupa çıkışına almak istediğin site adresini yaz (örn: wattpad.com).';
els.rescueInput.focus();
return;
}
els.rescueInput.removeAttribute('aria-invalid');
els.rescueTestBtn.disabled = true;
els.rescueAddBtn.disabled = true;
els.rescueAddBtn.textContent = 'Ekleniyor...';
try {
const r = await api('/api/rescue', { method: 'POST', body: JSON.stringify({ domain: dom, add_to_eu: true }) }, 25000);
appConfig = r.config;
renderConfig();
els.rescueInput.value = '';
els.rescueResult.textContent = `${r.domain} Avrupa çıkışına eklendi — ${r.message}`;
addLog(`${r.domain} Avrupa çıkışına alındı (${r.message})`);
showToast(`${r.domain} Avrupa çıkışına eklendi.`, 'ok', 'rescue');
} catch (err) {
els.rescueResult.textContent = 'Hata: ' + err.message;
showToast('Site eklenemedi: ' + err.message, 'error');
} finally {
els.rescueTestBtn.disabled = false;
els.rescueAddBtn.disabled = false;
els.rescueAddBtn.textContent = "Avrupa'ya Al";
}
}
if (els.rescueTestBtn) els.rescueTestBtn.addEventListener('click', runRescueTest);
if (els.rescueAddBtn) els.rescueAddBtn.addEventListener('click', runRescueAdd);
if (els.rescueInput) {
els.rescueInput.addEventListener('keydown', (e) => { if (e.key === 'Enter') void runRescueTest(); });
}
if (els.emergencyResetBtn) {
els.emergencyResetBtn.addEventListener('click', async () => {
setToolsMenuOpen(false, false);
const ok = await askConfirm(
'Windows Proxy Sıfırlansın mı?',
'Aktif OzeVPN tünelleri durdurulacak ve Windows sistem proxy ayarları tamamen temizlenerek normal internete dönülecek.',
'Evet, Sıfırla',
els.toolsMenuBtn
);
if (!ok) return;
els.emergencyResetBtn.disabled = true;
try {
const r = await api('/api/emergency-reset', { method: 'POST' }, 15000);
const msg = r.message || 'Proxy sıfırlandı.';
addLog(msg);
showToast(msg, 'ok', 'reset');
await refreshStatus(true);
} catch (err) {
addLog('Sıfırlama hatası: ' + err.message);
showToast('Sıfırlama hatası: ' + err.message, 'error');
} finally {
els.emergencyResetBtn.disabled = false;
}
});
}
async function waitForAdminTakeover(successToast) {
relaunchingAdmin = true;
setOfflineState(false);
els.statusSub.textContent = 'Tüm sistem moduna geçiliyor, lütfen bekle...';
let switched = false;
for (let i = 0; i < 32; i++) {
await new Promise(r => setTimeout(r, 500));
try {
const st = await api('/api/status', {}, 2500);
if (st && st.is_admin) {
engineStatus = st;
switched = true;
break;
}
} catch {}
}
relaunchingAdmin = false;
consecutiveStatusFails = 0;
setOfflineState(false);
try { installStatus = await api('/api/install/status', {}, 5000); } catch {}
if (switched) {
renderStatus();
renderInstall();
const msg = successToast || 'Tüm sistem modu açık!';
addLog(msg);
showToast(msg, 'ok', 'admin-tun');
} else {
await refreshStatus(true);
renderInstall();
addLog('Yönetici geçişi tamamlandı ancak durum doğrulanamadı — sayfayı yenileyebilirsin.');
}
}
async function triggerAdminRelaunch(installTask) {
if (relaunchingAdmin) return;
relaunchingAdmin = true;
if (els.relaunchAdminBtn) els.relaunchAdminBtn.disabled = true;
if (els.setupAdminTaskBtn) els.setupAdminTaskBtn.disabled = true;
const lbl = els.relaunchAdminBtn ? els.relaunchAdminBtn.querySelector('.btn-label') : null;
if (lbl) lbl.textContent = 'UAC Bekleniyor...';
setOfflineState(false);
addLog('Yönetici izni isteniyor — Windows penceresinde "Evet"e bas...');
try {
await api('/api/relaunch-admin', {
method: 'POST',
body: JSON.stringify({ install_task: !!installTask, autoconnect: false }),
}, 60000);
if (lbl) lbl.textContent = 'TUN Geçiliyor...';
addLog('Yönetici onayı alındı — yeni TUN servisinin portu devralması bekleniyor...');
await waitForAdminTakeover(installTask
? 'Açılışta otomatik başlatma kuruldu!'
: 'Tüm sistem modu hazır!');
} catch (err) {
relaunchingAdmin = false;
addLog('Yönetici başlatma iptal edildi: ' + err.message);
showToast('Yönetici geçişi iptal edildi.', 'info');
renderStatus();
}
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
if (engineStatus && engineStatus.is_admin) {
els.setupAdminTaskBtn.disabled = true;
els.setupAdminTaskBtn.textContent = 'Kuruluyor...';
try {
const res = await api('/api/install/setup', {
method: 'POST',
body: JSON.stringify({
install_style: 'resident',
require_admin: true,
mode: appConfig ? appConfig.mode : 'full',
connect_now: false,
}),
}, 20000);
appConfig = res.config;
installStatus = res.install;
renderInstall();
(res.logs || []).forEach(addLog);
showToast('Açılışta otomatik başlatma açıldı!', 'ok', 'admin-task');
} catch (err) {
addLog('Açılışta otomatik başlatma kurulamadı: ' + err.message);
showToast('Görev kurulamadı: ' + err.message, 'error');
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
if (!lastProbeReport) void runProbe();
});
}
if (els.logCopyDiagBtn && els.copyDiagBtn) {
els.logCopyDiagBtn.addEventListener('click', () => els.copyDiagBtn.click());
}
if (els.logCheckUpdateBtn && els.checkUpdateBtn) {
els.logCheckUpdateBtn.addEventListener('click', () => els.checkUpdateBtn.click());
}
const navTabButtons = Array.from(document.querySelectorAll('.nav-tab[role="tab"]'));
function switchView(viewName, moveFocus = false, persist = true) {
const btn = navTabButtons.find(b => b.dataset.view === viewName) || navTabButtons[0];
if (!btn) return;
navTabButtons.forEach(b => {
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
function activateTab(btn, moveFocus, persist = true) {
tabButtons.forEach(b => {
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
const found = savedTab && tabButtons.find(b => b.dataset.tab === savedTab);
if (found) activateTab(found, false, false);
} catch {}
function cleanClientDomain(raw) {
let d = String(raw || '').trim().toLowerCase();
d = d.replace(/^https?:\/\//, '').split('/')[0].split(':')[0].replace(/^\*\./, '').replace(/^www\./, '').trim();
if (!d || d.length > 253) return '';
if (!/^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?(\.[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?)+$/.test(d)) return '';
if (/^\d+\.\d+\.\d+\.\d+$/.test(d)) return '';
return d;
}
async function addCustomDomain(kind) {
const isBypass = kind === 'bypass';
const input = isBypass ? els.customBypassInput : els.customTunnelInput;
const errEl = isBypass ? els.bypassErr : els.tunnelErr;
const btn = isBypass ? els.addBypassBtn : els.addTunnelBtn;
const rawVal = input.value.trim();
if (!rawVal) {
showInlineError(errEl, input, 'Eklemek için bir site adresi gir (örn: ornek.com).');
input.focus();
return;
}
const val = cleanClientDomain(rawVal);
if (!val) {
showInlineError(errEl, input, 'Geçerli bir alan adı gir (örn: ornek.com — boşluk veya IP adresi kabul edilmez).');
input.focus();
return;
}
const existing = isBypass ? (appConfig && appConfig.custom_bypass || []) : (appConfig && appConfig.custom_tunnel || []);
if (existing.includes(val)) {
showInlineError(errEl, input, `${val} zaten bu listede kayıtlı.`);
input.focus();
return;
}
showInlineError(errEl, input, '');
btn.disabled = true;
btn.textContent = 'Ekleniyor...';
try {
const ok = await commitConfig((cfg) => {
if (isBypass) cfg.custom_bypass = [...(cfg.custom_bypass || []), val];
else cfg.custom_tunnel = [...(cfg.custom_tunnel || []), val];
}, `Site eklendi: ${val}`, true);
if (ok) input.value = '';
else showInlineError(errEl, input, 'Site kaydedilemedi; geçerli bir alan adı girdiğinden emin ol.');
} finally {
btn.disabled = false;
btn.textContent = 'Ekle';
}
}
els.addBypassBtn.addEventListener('click', () => addCustomDomain('bypass'));
els.addTunnelBtn.addEventListener('click', () => addCustomDomain('tunnel'));
els.customBypassInput.addEventListener('keydown', e => { if (e.key === 'Enter') void addCustomDomain('bypass'); });
els.customTunnelInput.addEventListener('keydown', e => { if (e.key === 'Enter') void addCustomDomain('tunnel'); });
els.customBypassInput.addEventListener('input', () => showInlineError(els.bypassErr, els.customBypassInput, ''));
els.customTunnelInput.addEventListener('input', () => showInlineError(els.tunnelErr, els.customTunnelInput, ''));
els.customServerInput.addEventListener('input', () => showInlineError(els.customServerErr, els.customServerInput, ''));
if (els.rescueInput) {
els.rescueInput.addEventListener('input', () => els.rescueInput.removeAttribute('aria-invalid'));
}
if (els.exitCountrySelect) {
els.exitCountrySelect.addEventListener('change', async () => {
const sel = els.exitCountrySelect;
const cc = sel.value;
const prev = appConfig.tor_exit_country || '';
if (cc && !prev && !await askConfirm(`${regionName(cc)} çıkışı açılsın mı?`, 'Web siteleri seni bu ülkeden görür (Tor üzerinden). Sayfalar yavaşlar; Netflix gibi servisler çalışmayabilir, captcha çıkabilir. Oyun, Discord ve UDP hızlı tünelde kalır.', 'Aç', sel)) {
sel.value = prev;
return;
}
sel.disabled = true;
if (!await commitConfig((c) => { c.tor_exit_country = cc; }, `Çıkış konumu: ${cc ? regionName(cc) : 'Otomatik'}`, true)) sel.value = prev;
sel.disabled = false;
renderExitCountry();
});
}
let updating = false;
async function offerOneClickUpdate(u) {
const manual = () => addLog(`Elle kurulum (PowerShell): ${u.install_cmd}`);
if (updating) return;
if (!await askConfirm(`OzeVPN ${u.latest} kurulsun mu?`, 'İmza ve SHA-256 doğrulanır, OzeVPN yeniden başlar; bağlantı kendiliğinden kurulur, Kill Switch geçişte açık kalır. Sorunda önceki sürüme dönülür.', 'Güncelle', els.checkUpdateBtn)) return manual();
updating = true;
showToast(`${u.latest} indiriliyor...`, 'info', 'upd');
try {
const r = await api('/api/update/apply', { method: 'POST' }, 600000);
addLog(r.message);
for (const end = Date.now() + 120000; Date.now() < end;) {
await new Promise((ok) => setTimeout(ok, 1500));
try { if ((await (await fetch('/api/healthz')).json()).version === r.version) return location.reload(); } catch {}
}
throw new Error('yeni sürüm yanıt vermedi (önceki sürüme dönülmüş olabilir)');
} catch (e) {
updating = false;
addLog(`Güncelleme başarısız: ${e.message}`);
manual();
showToast(`Güncelleme başarısız: ${e.message}`, 'error', 'upd');
}
}
let announcedUpdate = '';
function markUpdateAvailable(u) {
if (els.checkUpdateLabel) els.checkUpdateLabel.textContent = `Yeni sürüm: ${u.latest}`;
}
async function refreshUpdateStatus() {
try {
const u = await api('/api/update/status', {}, 5000);
if (!u || !u.checked || !u.update_available || !u.latest) return;
markUpdateAvailable(u);
if (announcedUpdate === u.latest) return;
announcedUpdate = u.latest;
addLog(`Yeni sürüm mevcut: ${u.latest} (mevcut: ${u.current}) — ${u.release_url}`);
showToast(`OzeVPN ${u.latest} yayımlandı — Araçlar → "Yeni sürüm" ile tek tıkla güncelle`, 'ok', 'upd');
} catch {}
}
async function initApp() {
try {
[appConfig, installStatus] = await Promise.all([
api('/api/config', {}, 10000),
api('/api/install/status', {}, 10000),
]);
setOfflineState(false);
consecutiveStatusFails = 0;
renderConfig();
renderInstall();
if (!appConfig.setup_completed && !activeModal) {
openWizard(null);
}
void refreshNetInfo();
void refreshUpdateStatus();
void loadExitCountries();
await refreshStatus(true);
} catch (err) {
setOfflineState(true);
addLog('Başlatma hatası: ' + err.message);
}
}
void initApp();
startPolling();
// The backend checks GitHub at most daily; this only reads its cached result (no network).
setInterval(() => { void refreshUpdateStatus(); }, 10 * 60 * 1000);
