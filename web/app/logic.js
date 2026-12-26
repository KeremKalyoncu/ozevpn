// Pure rules of the main screen, shared with the tests. No DOM here.
export const LANES = ['auto', 'direct', 'dpi', 'tunnel', 'europe'];
export const DEFAULT_APPS = ['discord', 'roblox', 'browsers'];

// Search ignores case; İ, I and ı all match i, so "instagram" finds "Instagram" in Turkish too.
export const fold = (text) => String(text).replace(/[İIı]/g, 'i').toLowerCase();

export const laneOf = (routes, id) => routes?.[id] || 'auto';

// The core replaces the whole configuration on POST, so only the one choice may change.
export function withRoute(config, id, route) {
  const routes = { ...(config.service_routes || {}) };
  if (route === 'auto') delete routes[id];
  else routes[id] = route;
  return { ...config, service_routes: routes };
}

// null when nothing would change: writing and reloading restarts the tunnel for no reason.
export function withRoutes(config, batch) {
  let next = config;
  for (const [id, route] of Object.entries(batch)) {
    if (laneOf(next.service_routes, id) !== route) next = withRoute(next, id, route);
  }
  return next === config ? null : next;
}

// Saved apps that the catalog no longer has are dropped; nothing saved means the defaults.
export function panelApps(saved, services) {
  const known = new Set(services.map((s) => s.id));
  const wanted = Array.isArray(saved) ? saved : DEFAULT_APPS;
  return wanted.filter((id) => known.has(id));
}

export const canUse = (service, lane) => lane === 'auto' || service.routes.includes(lane);

export function suggestion(services, apps, routes, dismissed) {
  return services.find((s) => apps.includes(s.id) && !dismissed.includes(s.id)
    && s.suggested && s.routes.includes(s.suggested) && laneOf(routes, s.id) === 'auto') || null;
}

// Unknown states from a newer core count as disconnected rather than breaking the screen.
export function stateKind(status) {
  const state = String(status?.state || '').toLowerCase();
  if (state === 'connected') return 'on';
  if (state === 'connecting') return 'wait';
  return status?.last_error ? 'err' : 'off';
}

export function duration(seconds) {
  const s = Math.max(0, Math.floor(seconds || 0));
  return { h: Math.floor(s / 3600), m: Math.floor((s % 3600) / 60) };
}

// The same rules as the core's CleanDomain: a public host name, or nothing.
export function cleanDomain(raw) {
  const d = String(raw || '').trim().toLowerCase()
    .replace(/^https?:\/\//, '').split(/[/?#]/)[0].split(':')[0].replace(/^\*\./, '').replace(/^www\./, '');
  if (d.length > 253 || /^\d+\.\d+\.\d+\.\d+$/.test(d)) return '';
  return /^([a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?\.)+[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$/.test(d) ? d : '';
}

// A program file name; a pasted path or quotes are cut off.
export function cleanApp(raw) {
  let s = String(raw || '').trim().replace(/^["']+|["']+$/g, '');
  if (!s || s.includes('..')) return '';
  s = s.slice(Math.max(s.lastIndexOf('/'), s.lastIndexOf('\\')) + 1).trim().toLowerCase();
  if (!s) return '';
  if (!s.endsWith('.exe')) s += '.exe';
  return /^[a-z0-9][a-z0-9._-]{0,122}\.exe$/.test(s) ? s : '';
}

export function scrub(text) {
  return String(text || '')
    .replace(/(?:[0-9a-f]{2}[:-]){5}[0-9a-f]{2}/gi, '[MAC]')
    .replace(/\b(?:\d{1,3}\.){3}\d{1,3}\b/g, '[IP]')
    .replace(/[A-Za-z0-9+/]{38,}={0,2}/g, '[KEY]');
}

// What a user pastes into a bug report: only listed fields, and the log with addresses removed.
export function diagnosticReport(health, status, config, lines) {
  return [
    '```text',
    `OzeVPN Diagnostic · commit=${health?.build_commit || 'dev'} date=${health?.build_date || 'unknown'}`,
    `State=${status?.state || 'unknown'} AdminTUN=${!!status?.is_admin} NativeWG=${!!status?.warp_native_wg} SingBox=${!!status?.singbox_alive} Tor=${!!status?.tor_alive}`,
    `Profile=${config?.engine_profile || '-'} Mode=${config?.mode || '-'} AdBlock=${!!config?.ad_block_speed} KillSwitch=${!!config?.kill_switch} LANShare=${!!status?.lan_share_active}`,
    '--- Last Logs (Redacted) ---',
    lines.slice(-15).map(scrub).join('\n') || '(empty)',
    '```',
  ].join('\n');
}

export function formatBytes(n, lang = 'en') {
  const b = Number(n) || 0;
  const unit = (value, digits) => value.toLocaleString(lang, { minimumFractionDigits: digits, maximumFractionDigits: digits });
  if (b < 1024) return `${b} B`;
  if (b < 1048576) return `${unit(b / 1024, 1)} KB`;
  if (b < 1073741824) return `${unit(b / 1048576, 1)} MB`;
  return `${unit(b / 1073741824, 2)} GB`;
}

export const maskAddress = (addr) => String(addr || '').replace(/^(\d+\.\d+)\.\d+\.\d+/, '$1.•••.•••');

// Cheapest first: no tunnel, then the DPI bypass that keeps the Turkish IP, then the tunnels.
const PATH_ORDER = ['direct', 'dpi', 'tunnel', 'europe'];

// The route to offer for an app after its site was measured: the core's recommendation when the
// app supports it, else the next cheapest path that answered. null when none did.
export function measuredRoute(report, routes) {
  const usable = (path) => routes.includes(path) && report.paths.some((p) => p.path === path && p.reachable);
  if (usable(report.recommended)) return report.recommended;
  return PATH_ORDER.find(usable) || null;
}

// What the "could not connect" screen can say from the core's answers; first failure wins.
export function diagnosis(status, targets) {
  const reachable = targets?.some((t) => t.reachable);
  const checks = [
    ['core', !!status],
    ['engine', !!status?.singbox_ready],
    ['internet', targets ? reachable : null],
  ];
  const broken = checks.find(([, ok]) => ok === false)?.[0];
  return { checks, advice: broken || 'tunnel' };
}
