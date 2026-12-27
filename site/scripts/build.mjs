// Builds the page into ../docs and prerenders it, so the text is there for
// search engines and for visitors without JavaScript.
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

const { render, faqSchema } = await import(pathToFileURL(path.join(root, '.ssr/entry-server.js')).href);
const page = path.join(docs, 'index.html');
const html = fs.readFileSync(page, 'utf8');
if (!html.includes('<!--app-->') || !html.includes('<!--faq-->')) throw new Error('index.html lost its placeholders');
const schema = JSON.stringify(faqSchema()).replaceAll('<', '\\u003c');
fs.writeFileSync(page, html
  .replace('<!--app-->', () => render())
  .replace('<!--faq-->', () => `<script type="application/ld+json">${schema}</script>`));
fs.rmSync(path.join(root, '.ssr'), { recursive: true, force: true });
