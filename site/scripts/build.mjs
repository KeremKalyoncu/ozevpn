// Builds the page into ../docs and prerenders TR (/), EN (/en/), llms.txt,
// llms-full.txt, and sitemap.xml so crawlers and LLM clients read real content.
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath, pathToFileURL } from 'node:url';
import { build } from 'vite';

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..');
const docs = path.resolve(root, '../docs');
fs.rmSync(path.join(docs, 'app'), { recursive: true, force: true });

await build({ root, logLevel: 'warn' });
await build({
  root,
  logLevel: 'warn',
  build: { ssr: 'src/entry-server.tsx', outDir: '.ssr', emptyOutDir: true },
});

const { render, copy, structuredData, llmsTxt, llmsFullTxt, sitemapXml, SITE_URL, pageUrl } = await import(
  pathToFileURL(path.join(root, '.ssr/entry-server.js')).href
);

const replaceExact = (source, from, to) => {
  if (!source.includes(from)) throw new Error(`Expected head fragment missing: ${from}`);
  return source.replaceAll(from, to);
};

const buildPage = (template, lang) => {
  let html = template;
  if (lang === 'en') {
    const tr = copy.tr;
    const en = copy.en;
    html = replaceExact(html, '<html lang="tr">', '<html lang="en">');
    html = replaceExact(html, `<title>${tr.title}</title>`, `<title>${en.title}</title>`);
    html = replaceExact(html, `content="${tr.title}"`, `content="${en.title}"`);
    html = replaceExact(html, `content="${tr.description}"`, `content="${en.description}"`);
    html = replaceExact(html, `content="${tr.socialAlt}"`, `content="${en.socialAlt}"`);
    html = replaceExact(html, `<link rel="canonical" href="${SITE_URL}/" />`, `<link rel="canonical" href="${pageUrl('en')}" />`);
    html = replaceExact(html, `<meta property="og:url" content="${SITE_URL}/" />`, `<meta property="og:url" content="${pageUrl('en')}" />`);
    html = replaceExact(html, '<meta property="og:locale" content="tr_TR" />', '<meta property="og:locale" content="en_US" />');
    html = replaceExact(html, '<meta property="og:locale:alternate" content="en_US" />', '<meta property="og:locale:alternate" content="tr_TR" />');
  }
  const schema = JSON.stringify(structuredData(lang)).replaceAll('<', '\\u003c');
  return html
    .replace('<!--app-->', () => render(lang))
    .replace('<!--schema-->', () => `<script type="application/ld+json">${schema}</script>`);
};

const page = path.join(docs, 'index.html');
const template = fs.readFileSync(page, 'utf8');
if (!template.includes('<!--app-->') || !template.includes('<!--schema-->')) {
  throw new Error('index.html lost its placeholders');
}

fs.writeFileSync(page, buildPage(template, 'tr'));
fs.mkdirSync(path.join(docs, 'en'), { recursive: true });
fs.writeFileSync(path.join(docs, 'en/index.html'), buildPage(template, 'en'));
fs.writeFileSync(path.join(docs, 'llms.txt'), llmsTxt());
fs.writeFileSync(path.join(docs, 'llms-full.txt'), llmsFullTxt());
fs.writeFileSync(path.join(docs, 'sitemap.xml'), sitemapXml('2026-12-29'));
fs.rmSync(path.join(root, '.ssr'), { recursive: true, force: true });
