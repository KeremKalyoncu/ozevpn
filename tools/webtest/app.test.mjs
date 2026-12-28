import test from 'node:test';
import assert from 'node:assert/strict';
import { TEXT, t } from '../../web/app/i18n.js';
import { warn } from '../../web/app/ui.js';
import { withRoute, withRoutes, panelApps, suggestion, stateKind, canUse, duration, LANES, cleanDomain, fold, cleanApp, diagnosticReport, formatBytes, maskAddress, measuredRoute, diagnosis } from '../../web/app/logic.js';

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

test('site and app names are cleaned like the core does, anything else is refused', () => {
  assert.equal(cleanDomain(' HTTPS://www.Example.com:443/a?b '), 'example.com');
  assert.equal(cleanDomain('*.roblox.com'), 'roblox.com');
  for (const bad of ['', 'localhost', '10.0.0.1', 'a b.com', '<img>.com', 'x'.repeat(260) + '.com']) assert.equal(cleanDomain(bad), '', bad);
  assert.equal(cleanApp('"C:\\Games\\Steam.exe"'), 'steam.exe');
  assert.equal(cleanApp('obs64'), 'obs64.exe');
  for (const bad of ['', '..', 'a b.exe', 'a/..', '$(x).exe']) assert.equal(cleanApp(bad), '', bad);
});

test('a diagnostic report carries no address, key or unknown field', () => {
  const report = diagnosticReport(
    { build_commit: 'abc', build_date: 'd' },
    { state: 'Connected', is_admin: true, lan_share_addr: '192.168.1.5:10808' },
    { mode: 'full', custom_server: 'vless://secret' },
    ['ip 203.0.113.9 mac aa:bb:cc:dd:ee:ff key ' + 'A'.repeat(43) + '=']);
  assert.doesNotMatch(report, /203\.0\.113\.9|192\.168|aa:bb|secret|AAAAAAAAAA/);
  assert.match(report, /commit=abc/);
  assert.match(report, /Mode=full/);
});

test('byte counts and masked addresses', () => {
  assert.equal(formatBytes(0), '0 B');
  assert.equal(formatBytes(1536), '1.5 KB');
  assert.equal(formatBytes(5 * 1048576), '5.0 MB');
  assert.equal(maskAddress('192.168.1.5:10808'), '192.168.•••.•••:10808');
});

test('the measured suggestion is the cheapest reachable route the app supports', () => {
  const report = { recommended: 'direct', paths: [{ path: 'direct', reachable: true }, { path: 'dpi', reachable: true }, { path: 'tunnel', reachable: true }] };
  assert.equal(measuredRoute(report, ['direct', 'dpi', 'tunnel']), 'direct');
  assert.equal(measuredRoute(report, ['tunnel']), 'tunnel');
  assert.equal(measuredRoute({ recommended: 'none', paths: [{ path: 'direct', reachable: false }] }, ['direct']), null);
});

test('diagnosis names the first broken piece', () => {
  const ok = { singbox_ready: true };
  assert.equal(diagnosis(null, null).advice, 'core');
  assert.equal(diagnosis({ singbox_ready: false }, [{ reachable: true }]).advice, 'engine');
  assert.equal(diagnosis(ok, [{ reachable: false }]).advice, 'internet');
  assert.equal(diagnosis(ok, [{ reachable: false }, { reachable: true }]).advice, 'tunnel');
});

test('search folds the Turkish and English forms of i together', () => {
  for (const [typed, name] of [['inst', 'Instagram'], ['İNST', 'instagram'], ['wattp', 'Wattpad'], ['tarayıcı', 'Web tarayıcıları']]) {
    assert.ok(fold(name).includes(fold(typed)), typed);
  }
});

test('an error with line breaks stays one line in the console', (ctx) => {
  const log = ctx.mock.method(console, 'warn', () => {});
  warn('status', new Error('bad answer\r\nupdate ok\nmore'));
  assert.deepEqual(log.mock.calls[0].arguments, ['status', 'bad answer update ok more']);
});
