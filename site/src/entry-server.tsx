import { renderToString } from 'react-dom/server';
import { App } from './App';
import { copy, type Lang } from './lib/copy';
import { llmsFullTxt, llmsTxt, pageUrl, SITE_URL, sitemapXml, structuredData } from './lib/seo';

export const render = (lang: Lang = 'tr') => renderToString(<App initialLang={lang} />);

export { copy, llmsFullTxt, llmsTxt, pageUrl, SITE_URL, sitemapXml, structuredData };
