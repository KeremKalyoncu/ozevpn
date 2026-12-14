export const $ = (id) => document.getElementById(id);

export const state = {
  appConfig: null,
  engineStatus: null,
  installStatus: null,
  lastNetInfo: null,
  lastProbeReport: null,
  busy: false,
  consecutiveStatusFails: 0,
  statusSeq: 0,
  statusInFlight: false,
  pollTimer: null,
  maskSensitiveIP: false,
  relaunchingAdmin: false,
  appShuttingDown: false,
  wizardInstallChoice: 'resident_admin',
  wizardModeChoice: 'full',
  activeModal: null,
  lastFocusedBeforeModal: null,
  confirmResolve: null,
  wasConnected: false,
  torWasAlive: false,
  torSince: 0,
  traceAt: 0,
  updating: false,
  announcedUpdate: '',
  services: null, // service catalog from /api/services; null until loaded
  servicesError: false,
  runningServices: [], // ids of catalog apps open now, from /api/services/running
};

try {
  state.maskSensitiveIP = localStorage.getItem('ozevpn_mask_ip') === '1';
} catch {}

export const els = {};

export function initElements() {
  const ids = [
    'appShell', 'offlineBanner', 'offlineBannerText', 'retryConnBtn',
    'themeToggleBtn', 'themeIcon', 'langToggleBtn', 'langLabel',
    'maskIpBtn', 'maskIpIcon', 'maskIpLabel',
    'advancedSettings', 'toolsMenuWrap', 'toolsMenuBtn', 'toolsMenu', 'toastStack',
    'wizardOverlay', 'wizardInstallChoices', 'wizardModeChoices', 'wizardError', 'wizardSkipBtn', 'wizardFinishBtn',
    'confirmOverlay', 'confirmTitle', 'confirmDesc', 'confirmCancelBtn', 'confirmOkBtn',
    'openWizardBtn', 'copyDiagBtn', 'checkUpdateBtn', 'checkUpdateLabel', 'autoUpdateToggle',
    'quitAppBtn', 'newIpBtn', 'relaunchAdminBtn', 'emergencyResetBtn',
    'adBlockToggle', 'killSwitchToggle', 'shareLanToggle', 'lanShareBar', 'lanShareAddr', 'copyLanBtn',
    'liveTrafficVal', 'blockLanToggle', 'disableNetProbeToggle', 'torBridgeToggle', 'clearServerBtn',
    'speedBtn', 'speedStrip', 'speedMbps', 'speedPing', 'speedJitter', 'speedPath',
    'rescueInput', 'rescueTestBtn', 'rescueAddBtn', 'rescueResult',
    'brandDot', 'cockpitHero', 'installBadge', 'protoBadge', 'coloBadge',
    'healthVerdict', 'healthList', 'exitCountrySelect', 'exitCountryHint',
    'routeSchematic', 'nodeDeviceVal', 'nodeLayerVal', 'nodeTunnelVal', 'nodeExitVal',
    'uptimeBadge', 'powerBtn', 'statusText', 'statusSub', 'modeGrid', 'modeHintText',
    'adminTaskTitle', 'adminTaskSub', 'setupAdminTaskBtn', 'quickTestJumpBtn',
    'logCopyDiagBtn', 'logCheckUpdateBtn',
    'engineProfileSelect', 'protocolSelect', 'wgMtuSelect', 'dnsFamiliesSelect', 'serviceRoutesList', 'serviceRoutesStatus', 'serviceRoutesRetry', 'serviceRouteSummary', 'serviceLiveLine', 'serviceRouteNote', 'appNotifyToggle',
    'customServerBox', 'customServerInput', 'customServerErr', 'saveServerBtn',
    'residentTitle', 'residentSub', 'toggleResidentBtn',
    'logBox', 'modemHint', 'dnsInfo', 'ipv6Info', 'probeBtn', 'probeGrid', 'traceSummary',
    'bypassPresets', 'tunnelPresets',
    'customBypassInput', 'bypassErr', 'addBypassBtn', 'customBypassChips',
    'customTunnelInput', 'tunnelErr', 'addTunnelBtn', 'customTunnelChips',
    'customBypassAppInput', 'bypassAppErr', 'addBypassAppBtn', 'customBypassAppChips',
  ];
  for (const id of ids) {
    els[id] = $(id);
  }
}
