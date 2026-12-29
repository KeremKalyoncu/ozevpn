import assert from 'node:assert/strict';
import { createDecipheriv, createHash } from 'node:crypto';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import { scramble } from './cipher.ts';
import { copy } from './copy.ts';
import { distanceKm, facing, fibreFloorMs, nearestTurn, project } from './geo.ts';
import { bytes, inName, PLAIN, SEALED } from './packet.ts';
import { LATEST, REPO, parseRelease } from './release.ts';
import { llmsFullTxt, llmsTxt, sitemapXml, structuredData } from './seo.ts';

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

test('a city the globe faces is in the middle of the near side', () => {
  for (const place of [[50.11, 8.68], [35.68, 139.69], [40.71, -74.01]] as const) {
    const { phi, theta } = facing(place);
    const { x, y, z } = project(place, phi, theta);
    assert.ok(Math.abs(x) < 1e-9 && y > 0 && y < 0.4 && z > 0.9);
    assert.ok(project(place, phi + Math.PI, theta).z < 0);
  }
});

test('the sealed packet really is the plain one inside WireGuard', () => {
  const sealed = Buffer.from(SEALED, 'hex');
  assert.equal(sealed.length, 124);
  const message = sealed.subarray(28);
  assert.equal(message.readUInt32LE(0), 4);
  const key = createHash('sha256').update('ozevpn.tech packet inspector').digest();
  const nonce = Buffer.concat([Buffer.alloc(4), message.subarray(8, 16)]);
  const open = createDecipheriv('chacha20-poly1305', key, nonce, { authTagLength: 16 });
  open.setAuthTag(message.subarray(-16));
  const inner = Buffer.concat([open.update(message.subarray(16, -16)), open.final()]);
  assert.equal(inner.subarray(0, 57).toString('hex'), PLAIN);
  const name = Buffer.from(bytes(PLAIN).filter((_, i) => inName(i)).join(''), 'hex');
  assert.equal(name.toString('latin1').replace('\x03', '.'), 'example.org');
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

test('the static page head matches the Turkish copy', () => {
  const html = readFileSync(new URL('../../index.html', import.meta.url), 'utf8');
  assert.ok(html.includes(`<title>${copy.tr.title}</title>`));
  assert.equal(html.split(`content="${copy.tr.description}"`).length - 1, 3);
  assert.ok(html.includes(`<meta property="og:title" content="${copy.tr.title}" />`));
  assert.ok(html.includes(`<meta name="twitter:title" content="${copy.tr.title}" />`));
  assert.ok(html.includes('<meta property="og:image:width" content="1280" />'));
  assert.ok(html.includes('<meta property="og:image:height" content="640" />'));
  assert.ok(html.includes('<link rel="alternate" hreflang="tr" href="https://ozevpn.tech/" />'));
  assert.ok(html.includes('<link rel="alternate" hreflang="en" href="https://ozevpn.tech/en/" />'));
  assert.ok(html.includes('<link rel="alternate" hreflang="x-default" href="https://ozevpn.tech/" />'));
  assert.ok(html.includes('<link rel="alternate" type="text/markdown" href="https://ozevpn.tech/llms.txt"'));
});

test('structured data @graph is complete for both languages', () => {
  const blocked = /discord|roblox|wattpad/i;
  for (const lang of ['tr', 'en'] as const) {
    const schema = structuredData(lang);
    assert.equal(schema['@context'], 'https://schema.org');
    assert.equal(blocked.test(JSON.stringify(schema)), false);
    const graph = schema['@graph'] as Record<string, unknown>[];
    assert.ok(graph.some((node) => node['@type'] === 'WebSite'));
    assert.ok(graph.some((node) => node['@type'] === 'Person'));
    const app = graph.find((node) => Array.isArray(node['@type']) && node['@type'].includes('SoftwareApplication'));
    assert.ok(app);
    assert.equal(app.isAccessibleForFree, true);
    assert.equal((app.offers as { price: string }).price, '0');
    const faq = graph.find((node) => node['@type'] === 'FAQPage');
    assert.ok(faq);
    assert.equal((faq.mainEntity as unknown[]).length, copy[lang].faq.items.length);
  }
});

test('llms.txt, llms-full.txt, and sitemap.xml are valid and brand-neutral', () => {
  const blocked = /discord|roblox|wattpad/i;
  const concise = llmsTxt();
  const full = llmsFullTxt();
  const map = sitemapXml('2026-12-29');
  assert.ok(concise.startsWith('# OzeVPN\n\n> '));
  assert.ok(full.startsWith('# OzeVPN — Full Reference\n\n> '));
  for (const target of [
    'https://ozevpn.tech/',
    'https://ozevpn.tech/en/',
    'https://ozevpn.tech/llms-full.txt',
    'PRIVACY.md',
    'SECURITY.md',
    'THREAT-MODEL.md',
    'VERIFICATION.md',
  ]) {
    assert.ok(concise.includes(target), target);
  }
  assert.equal(blocked.test(concise), false);
  assert.equal(blocked.test(full), false);
  assert.ok(map.includes('<loc>https://ozevpn.tech/</loc>'));
  assert.ok(map.includes('<loc>https://ozevpn.tech/en/</loc>'));
  assert.ok(map.includes('hreflang="x-default"'));
});

test('site copy and head do not promote third-party blocked brands', () => {
  const html = readFileSync(new URL('../../index.html', import.meta.url), 'utf8');
  const blocked = /discord|roblox|wattpad/i;
  assert.equal(blocked.test(JSON.stringify(copy)), false);
  assert.equal(blocked.test(html), false);
});
