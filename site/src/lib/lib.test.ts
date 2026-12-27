import assert from 'node:assert/strict';
import test from 'node:test';
import { scramble } from './cipher.ts';
import { copy } from './copy.ts';
import { distanceKm, fibreFloorMs, nearestTurn } from './geo.ts';
import { LATEST, REPO, parseRelease } from './release.ts';

test('distance and fibre floor', () => {
  const km = distanceKm([41.01, 28.98], [50.11, 8.68]);
  assert.ok(km > 1840 && km < 1890, String(km));
  assert.equal(fibreFloorMs(2000), 20);
  assert.equal(distanceKm([10, 10], [10, 10]), 0);
});

test('the globe takes the short way round', () => {
  assert.ok(Math.abs(nearestTurn(0.1, 2 * Math.PI - 0.1) + 0.1) < 1e-9);
  assert.ok(Math.abs(nearestTurn(20, 1) - 20) <= Math.PI);
});

test('scramble keeps length and spaces and settles on the text', () => {
  assert.equal(scramble('Windows için indir', 1), 'Windows için indir');
  const start = scramble('Windows için indir', 0);
  assert.equal(start.length, 18);
  assert.equal(start[7], ' ');
  assert.notEqual(start, 'Windows için indir');
});

test('release links only point to the official repository', () => {
  assert.equal(parseRelease(null), null);
  assert.equal(parseRelease({ message: 'rate limited' }), null);
  const release = parseRelease({
    tag_name: 'v1.2.3',
    published_at: '2026-01-01T00:00:00Z',
    assets: [
      { name: 'OzeVPN.exe', size: 5, digest: 'sha256:ab', browser_download_url: `${REPO}/releases/download/v1.2.3/OzeVPN.exe` },
      { name: 'OzeVPN-Android-arm64.apk', size: 5, browser_download_url: 'https://example.com/evil.apk' },
    ],
  });
  assert.equal(release?.windows, `${REPO}/releases/download/v1.2.3/OzeVPN.exe`);
  assert.equal(release?.android, LATEST);
  assert.deepEqual(release?.files.map((file) => file.hashed), [true, false]);
});

test('both languages have the same shape and no empty text', () => {
  const walk = (a: unknown, b: unknown, at: string): void => {
    assert.equal(typeof a, typeof b, at);
    if (typeof a === 'string') return assert.ok(a.trim() && String(b).trim(), at);
    if (typeof a !== 'object' || !a || !b) return;
    assert.deepEqual(Object.keys(a), Object.keys(b), at);
    for (const [key, value] of Object.entries(a)) walk(value, (b as Record<string, unknown>)[key], `${at}.${key}`);
  };
  walk(copy.tr, copy.en, 'copy');
});
