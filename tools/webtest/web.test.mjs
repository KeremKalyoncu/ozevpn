import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

import {
  cleanAppName,
  cleanClientDomain,
  formatBytes,
  formatDuration,
  maskLanAddr,
  scrubDiagnosticText,
} from '../../web/js/helpers.js';
import { TRANSLATIONS, getLang, setLang, t } from '../../web/js/i18n.js';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const webDir = path.resolve(__dirname, '../../web');

test('formatBytes formats B, KB, MB, GB accurately', () => {
  assert.equal(formatBytes(0), '0 B');
  assert.equal(formatBytes(512), '512 B');
  assert.equal(formatBytes(1536), '1.5 KB');
  assert.equal(formatBytes(5 * 1048576), '5.0 MB');
  assert.equal(formatBytes(2.5 * 1073741824), '2.50 GB');
});

test('formatDuration formats mm:ss and hh:mm:ss', () => {
  assert.equal(formatDuration(0), '00:00');
  assert.equal(formatDuration(65), '01:05');
  assert.equal(formatDuration(3661), '01:01:01');
  assert.equal(formatDuration(-5), '00:00');
});

test('maskLanAddr masks only when masked=true', () => {
  assert.equal(maskLanAddr('192.168.1.42:10808', false), '192.168.1.42:10808');
  assert.equal(maskLanAddr('192.168.1.42:10808', true), '192.168.•••.•••:10808');
});

test('cleanClientDomain sanitizes URLs and rejects IPs and invalid domains', () => {
  assert.equal(cleanClientDomain('https://www.Discord.com/channels'), 'discord.com');
  assert.equal(cleanClientDomain('*.Example.ORG:443'), 'example.org');
  assert.equal(cleanClientDomain('127.0.0.1'), '');
  assert.equal(cleanClientDomain('not a domain'), '');
  assert.equal(cleanClientDomain(''), '');
});

test('cleanAppName normalizes Windows executables and rejects unsafe inputs', () => {
  assert.equal(cleanAppName('obs64'), 'obs64.exe');
  assert.equal(cleanAppName('OBS64.EXE'), 'obs64.exe');
  assert.equal(cleanAppName('"C:\\Program Files\\Steam\\steam.exe"'), 'steam.exe');
  assert.equal(cleanAppName('../evil.exe'), '');
  assert.equal(cleanAppName('bad app.exe'), '');
  assert.equal(cleanAppName('semi;colon.exe'), '');
  assert.equal(cleanAppName(''), '');
});

test('scrubDiagnosticText redacts IP, MAC, and base64 keys', () => {
  const sample = 'peer 192.168.1.55 mac aa:bb:cc:dd:ee:ff key AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=';
  const out = scrubDiagnosticText(sample);
  assert.ok(!out.includes('192.168.1.55'));
  assert.ok(!out.includes('aa:bb:cc:dd:ee:ff'));
  assert.ok(!out.includes('AAAAA'));
  assert.ok(out.includes('[IP]'));
  assert.ok(out.includes('[MAC]'));
  assert.ok(out.includes('[KEY]'));
});

test('i18n dictionaries have 100% TR/EN key parity and non-empty strings', () => {
  const trKeys = Object.keys(TRANSLATIONS.tr).sort();
  const enKeys = Object.keys(TRANSLATIONS.en).sort();
  assert.deepEqual(trKeys, enKeys, 'TR and EN translation keys must match exactly');
  for (const k of trKeys) {
    assert.ok(typeof TRANSLATIONS.tr[k] === 'string' && TRANSLATIONS.tr[k].length > 0, `Empty TR key: ${k}`);
    assert.ok(typeof TRANSLATIONS.en[k] === 'string' && TRANSLATIONS.en[k].length > 0, `Empty EN key: ${k}`);
  }
  setLang('en', false);
  assert.equal(getLang(), 'en');
  assert.equal(t('domain.added', { val: 'test.com' }), 'Site added: test.com');
  setLang('tr', false);
  assert.equal(getLang(), 'tr');
  assert.equal(t('domain.added', { val: 'test.com' }), 'Site eklendi: test.com');
});

test('every data-i18n* attribute in index.html and t() call in JS modules exists in TR & EN', () => {
  const html = fs.readFileSync(path.join(webDir, 'index.html'), 'utf8');
  const htmlAttrRe = /data-i18n(?:-[a-z]+)?="([^"]+)"/g;
  const missing = [];
  for (const m of html.matchAll(htmlAttrRe)) {
    const key = m[1];
    if (!(key in TRANSLATIONS.tr) || !(key in TRANSLATIONS.en)) {
      missing.push(`index.html:${key}`);
    }
  }
  const jsFiles = fs.readdirSync(path.join(webDir, 'js')).filter((f) => f.endsWith('.js'));
  const tCallRe = /\bt\(\s*['"]([a-zA-Z0-9_.]+)['"]/g;
  for (const f of jsFiles) {
    const src = fs.readFileSync(path.join(webDir, 'js', f), 'utf8');
    for (const m of src.matchAll(tCallRe)) {
      const key = m[1];
      if (!(key in TRANSLATIONS.tr) || !(key in TRANSLATIONS.en)) {
        missing.push(`${f}:${key}`);
      }
    }
  }
  assert.deepEqual(missing, [], `Missing translation keys: ${missing.join(', ')}`);
});

test('CSP hygiene: no inline handlers or innerHTML in web assets', () => {
  const html = fs.readFileSync(path.join(webDir, 'index.html'), 'utf8');
  assert.ok(html.includes('<script type="module" src="/js/main.js"></script>'), 'index.html must load /js/main.js as ES module');
  assert.ok(!/\son[a-z]+\s*=/i.test(html), 'index.html must not contain inline on* event handlers');
  const quickApps = [...html.matchAll(/data-app="([^"]+)"/g)].map((m) => m[1]);
  assert.ok(quickApps.length >= 4, 'expected quick-add app buttons in index.html');
  for (const app of quickApps) {
    assert.equal(cleanAppName(app), app, `quick-add app ${app} must pass cleanAppName`);
  }
  const jsFiles = fs.readdirSync(path.join(webDir, 'js')).filter((f) => f.endsWith('.js'));
  for (const f of jsFiles) {
    const src = fs.readFileSync(path.join(webDir, 'js', f), 'utf8');
    assert.ok(!src.includes('innerHTML'), `${f} must never use innerHTML`);
    assert.ok(!src.includes('eval('), `${f} must never use eval(`);
  }
});
