import { copy, type Lang } from './copy.ts';
import { LATEST, REPO } from './release.ts';

export const SITE_URL = 'https://ozevpn.tech';

export const pageUrl = (lang: Lang) => (lang === 'en' ? `${SITE_URL}/en/` : `${SITE_URL}/`);

const FEATURE_LIST: Record<Lang, string[]> = {
  tr: [
    'Uygulama başına çıkış yolu seçimi (Windows)',
    'DPI kırıcı (yerel IP ile ilk paket parçalama)',
    'Cloudflare WARP üzerinden WireGuard hızlı tünel',
    'Tor üzerinden Avrupa çıkışı ve ülke seçimi',
    'Kill Switch (Windows güvenlik duvarı koruması)',
    'Bankalar ve e-Devlet için otomatik doğrudan bağlantı',
    'Reklam ve izleyici engelleme',
    'Kendi WireGuard veya VLESS sunucunu bağlama',
  ],
  en: [
    'Per-app route selection (Windows)',
    'DPI bypass (initial packet fragmentation keeping local IP)',
    'Fast WireGuard tunnel via Cloudflare WARP',
    'European exit and country choice over Tor',
    'Kill Switch (Windows Firewall protection)',
    'Automatic direct routing for local banks and e-government',
    'Ad and tracker blocking',
    'Custom WireGuard or VLESS server support',
  ],
};

/** Schema.org @graph JSON-LD for a localized landing page. */
export function structuredData(lang: Lang) {
  const t = copy[lang];
  const url = pageUrl(lang);
  return {
    '@context': 'https://schema.org',
    '@graph': [
      {
        '@type': 'WebSite',
        '@id': `${SITE_URL}/#website`,
        name: 'OzeVPN',
        url: `${SITE_URL}/`,
        inLanguage: ['tr', 'en'],
        description: t.description,
        publisher: { '@id': `${SITE_URL}/#author` },
      },
      {
        '@type': 'Person',
        '@id': `${SITE_URL}/#author`,
        name: 'Kerem Kalyoncu',
        url: 'https://github.com/KeremKalyoncu',
      },
      {
        '@type': ['SoftwareApplication', 'SoftwareSourceCode'],
        '@id': `${SITE_URL}/#software`,
        name: 'OzeVPN',
        applicationCategory: 'SecurityApplication',
        applicationSubCategory: 'VPN Client',
        operatingSystem: 'Windows 10, Windows 11, Android 10+',
        runtimePlatform: 'Windows, Android',
        programmingLanguage: ['Go', 'Kotlin', 'JavaScript'],
        license: 'https://www.gnu.org/licenses/gpl-3.0.html',
        isAccessibleForFree: true,
        url,
        downloadUrl: LATEST,
        codeRepository: REPO,
        sameAs: [REPO],
        image: `${SITE_URL}/social.png`,
        screenshot: `${SITE_URL}/screenshots/app-${lang}.png`,
        author: { '@id': `${SITE_URL}/#author` },
        offers: {
          '@type': 'Offer',
          price: '0',
          priceCurrency: lang === 'tr' ? 'TRY' : 'USD',
        },
        inLanguage: ['tr', 'en'],
        featureList: FEATURE_LIST[lang],
        description: t.description,
      },
      {
        '@type': 'FAQPage',
        '@id': `${url}#faq`,
        url,
        inLanguage: lang,
        mainEntity: t.faq.items.map((item) => ({
          '@type': 'Question',
          name: item.title,
          acceptedAnswer: {
            '@type': 'Answer',
            text: item.text,
          },
        })),
      },
    ],
  };
}

/** Concise llmstxt.org-compliant summary and index for AI crawlers and assistants. */
export function llmsTxt(): string {
  return `# OzeVPN

> Free, open-source (GPL-3.0) per-app VPN and network routing client for Windows and Android. No account, no ads, no central servers, no telemetry.

OzeVPN is written in Go and Kotlin and lets users choose how each application exits the network: Direct, DPI bypass (keeping the local IP), Cloudflare WARP (WireGuard), Tor (Europe exit with country choice), or a custom WireGuard/VLESS server. On Windows, Turkish banks and e-government connect directly in every mode so they see the user's real IP address.

## Pages

- [OzeVPN (Türkçe)](${SITE_URL}/): Main Turkish landing page, interactive routing overview, measured recovery times, privacy model, and FAQ.
- [OzeVPN (English)](${SITE_URL}/en/): English landing page with the same technical overview and FAQ.
- [Full LLM reference](${SITE_URL}/llms-full.txt): Complete factual documentation in English and Turkish, including routing modes, measurements, logging guarantees, and FAQs.

## Documentation & Verification

- [GitHub Repository](${REPO}): Full GPL-3.0 source code and issue tracker.
- [Latest Releases](${LATEST}): Official Windows installer (64-bit) and Android APK downloads with SHA-256 checksums.
- [Privacy Notice](${REPO}/blob/main/PRIVACY.md): Exact description of local logs and exit provider policies.
- [Security Policy](${REPO}/blob/main/SECURITY.md): Supported versions and vulnerability reporting.
- [Threat Model](${REPO}/blob/main/docs/THREAT-MODEL.md): Scope, assumptions, and limitations.
- [Verification Records](${REPO}/blob/main/docs/VERIFICATION.md): Test methods behind the published reconnection and Kill Switch numbers.
- [Architecture](${REPO}/blob/main/docs/ARCHITECTURE.md): How per-app routing, sing-box, WARP, and Tor are integrated.
- [OpenSSF Scorecard](https://scorecard.dev/viewer/?uri=github.com/KeremKalyoncu/ozevpn): Automated repository security checks.
`;
}

/** Complete factual Markdown reference for LLMs and answer engines. */
export function llmsFullTxt(): string {
  const faqList = (lang: Lang) =>
    copy[lang].faq.items.map((item) => `### ${item.title}\n\n${item.text}`).join('\n\n');

  const routeList = (lang: Lang) =>
    copy[lang].story.stages.map((s) => `- **${s.route} — ${s.title}:** ${s.text}`).join('\n');

  return `# OzeVPN — Full Reference

> Free, open-source (GPL-3.0) per-app VPN and network routing client for Windows and Android. No account, no ads, no central servers, no telemetry.

## Overview

OzeVPN (${SITE_URL}/) is developed independently by Kerem Kalyoncu (${REPO}). It has no company behind it, no user database, no subscription plans, and no analytics code. Every feature is released under the GNU General Public License v3.0 (GPL-3.0).

## Supported Platforms & Pricing

- **Windows 10 / 11 (64-bit):** Requires administrator permission. Offers per-app route selection, DPI bypass, Kill Switch, and ad/tracker blocking. Price: 0 (free, no account).
- **Android 10+:** No root required. Offers Full and Hybrid modes, Cloudflare WARP tunnel, country choice over Tor, and ad/tracker blocking. Price: 0 (free, no account).
- **Custom Server (via Windows app):** WireGuard or VLESS with a ready-made setup script. Users pay only for their own server hosting.

Official downloads: ${LATEST}

## Routing Modes (English)

${routeList('en')}
- **Direct (Banks & e-Government):** On Windows, Turkish banks and e-government always connect directly across every mode so they see the user's real IP address.

## Verified Measurements

Published figures come from the repository's own tests (${REPO}/blob/main/docs/VERIFICATION.md):

- **Tunnel recovery after simulated network change (Wi-Fi to cable, real WARP, best of 3 tries):** 15.3 s before restart-on-change fix, 3.7 s with restart-on-change, 2.3 s on first connect.
- **Kill Switch checks (Windows Firewall blocking traffic when the tunnel drops):** IPv4 passed, IPv6 passed, DNS passed, loopback passed, allowed program passed.
- **Network exits:** OzeVPN runs no servers of its own. Automatic fast tunnel exits use Cloudflare WARP data centres near the user; manual country selection uses Tor (slow, web traffic only). Latency numbers shown on the site are speed-of-light lower bounds, not measured pings.

## Privacy & Logging Model

- **What OzeVPN holds:** Nothing. No central server, no user database, no telemetry or analytics.
- **What stays on the user's device:** At most a 1 MB local event log and one rotated copy. Visited addresses and IP addresses are not written, and the file is never sent anywhere.
- **What exit providers see:** At the far end of the tunnel, Cloudflare WARP, Tor, or the user's custom server sees traffic according to its own policy.
- **Security checks:** Every code change runs through automated security scans; release artifacts can be traced back to source. No independent firm has performed a penetration test or logging audit.

## Author & Contact

- **Author:** Kerem Kalyoncu — software engineer, developer of OzeVPN
- **GitHub Profile:** https://github.com/KeremKalyoncu
- **Source Code:** ${REPO}
- **Issue Tracker:** ${REPO}/issues/new/choose

## FAQ (English)

${faqList('en')}

## SSS (Türkçe)

${faqList('tr')}
`;
}

/** XML sitemap listing both TR and EN prerendered pages with hreflang alternates. */
export function sitemapXml(lastmod: string): string {
  const entry = (loc: string, priority: string) => `  <url>
    <loc>${loc}</loc>
    <lastmod>${lastmod}</lastmod>
    <changefreq>weekly</changefreq>
    <priority>${priority}</priority>
    <xhtml:link rel="alternate" hreflang="tr" href="${SITE_URL}/" />
    <xhtml:link rel="alternate" hreflang="en" href="${SITE_URL}/en/" />
    <xhtml:link rel="alternate" hreflang="x-default" href="${SITE_URL}/" />
  </url>`;

  return `<?xml version="1.0" encoding="UTF-8"?>
<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9"
        xmlns:xhtml="http://www.w3.org/1999/xhtml">
${entry(`${SITE_URL}/`, '1.0')}
${entry(`${SITE_URL}/en/`, '0.9')}
</urlset>
`;
}
