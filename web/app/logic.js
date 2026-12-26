// Pure rules of the main screen, shared with the tests. No DOM here.
export const LANES = ['auto', 'direct', 'dpi', 'tunnel', 'europe'];
export const DEFAULT_APPS = ['discord', 'roblox', 'browsers'];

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
