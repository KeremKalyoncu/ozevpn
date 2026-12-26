import test from 'node:test';
import assert from 'node:assert/strict';
import { TEXT, t } from '../../web/app/i18n.js';
import { withRoute, withRoutes, panelApps, suggestion, stateKind, canUse, duration, LANES } from '../../web/app/logic.js';

const services = [
  { id: 'discord', routes: ['direct', 'dpi', 'tunnel'], suggested: 'dpi' },
  { id: 'roblox', routes: ['direct', 'tunnel'], suggested: 'tunnel' },
];

test('Turkish and English have the same keys, including every lane', () => {
  assert.deepEqual(Object.keys(TEXT.tr).sort(), Object.keys(TEXT.en).sort());
  for (const lane of LANES) assert.ok(TEXT.tr[lane] && TEXT.tr[lane + 'Sub'], lane);
  assert.equal(t('en', 'via', { country: 'Germany' }), 'Via Germany');
});

test('withRoute changes one choice and keeps the rest of the configuration', () => {
  const config = { mode: 'full', kill_switch: true, service_routes: { roblox: 'tunnel' } };
  const next = withRoute(config, 'discord', 'dpi');
  assert.deepEqual(next, { mode: 'full', kill_switch: true, service_routes: { roblox: 'tunnel', discord: 'dpi' } });
  assert.deepEqual(withRoute(next, 'discord', 'auto'), config);
  assert.deepEqual(config.service_routes, { roblox: 'tunnel' });
});

test('saved panel apps survive a catalog change', () => {
  assert.deepEqual(panelApps(null, services), ['discord', 'roblox']);
  assert.deepEqual(panelApps([], services), []);
  assert.deepEqual(panelApps(['gone', 'roblox'], services), ['roblox']);
});

test('suggestions only for automatic apps that were not dismissed', () => {
  const apps = ['discord', 'roblox'];
  assert.equal(suggestion(services, apps, {}, []).id, 'discord');
  assert.equal(suggestion(services, apps, { discord: 'direct' }, []).id, 'roblox');
  assert.equal(suggestion(services, apps, {}, ['discord', 'roblox']), null);
});

test('lanes, states and time', () => {
  assert.equal(canUse(services[1], 'dpi'), false);
  assert.equal(canUse(services[1], 'auto'), true);
  assert.equal(stateKind({ state: 'Connected' }), 'on');
  assert.equal(stateKind({ state: 'Connecting' }), 'wait');
  assert.equal(stateKind({ state: 'Disconnected', last_error: 'x' }), 'err');
  assert.equal(stateKind({ state: 'SomethingNew' }), 'off');
  assert.deepEqual(duration(45000), { h: 12, m: 30 });
});

test('nothing is written when no route actually changes', () => {
  const config = { service_routes: { roblox: 'tunnel' } };
  assert.equal(withRoutes(config, { roblox: 'tunnel', discord: 'auto' }), null);
  assert.deepEqual(withRoutes(config, { roblox: 'auto' }), { service_routes: {} });
});
