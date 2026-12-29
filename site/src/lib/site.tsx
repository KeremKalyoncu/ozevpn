import { createContext, use, useCallback, useEffect, useMemo, useState, type ReactNode } from 'react';
import { copy, type Copy, type Lang } from './copy';
import { parseRelease, type Release } from './release';

type Site = {
  lang: Lang;
  t: Copy;
  setLang: (lang: Lang) => void;
  encrypted: boolean;
  setEncrypted: (on: boolean) => void;
  release: Release | null | 'failed';
};

const KEY = 'ozevpn_site_language';
const SITE_URL = 'https://ozevpn.tech';
const SiteContext = createContext<Site | null>(null);

const detectLang = (initial?: Lang): Lang => {
  if (initial) return initial;
  if (typeof window !== 'undefined' && /^\/en(\/|$)/.test(window.location.pathname)) return 'en';
  return 'tr';
};

export function useSite(): Site {
  const site = use(SiteContext);
  if (!site) throw new Error('useSite needs SiteProvider');
  return site;
}

export function SiteProvider({ children, initialLang }: { children: ReactNode; initialLang?: Lang }) {
  const [lang, applyLang] = useState<Lang>(() => detectLang(initialLang));
  const [encrypted, setEncrypted] = useState(false);
  const [release, setRelease] = useState<Release | null | 'failed'>(null);

  useEffect(() => {
    const onPopState = () => applyLang(detectLang());
    window.addEventListener('popstate', onPopState);
    const stop = new AbortController();
    fetch('https://api.github.com/repos/KeremKalyoncu/ozevpn/releases/latest', {
      headers: { Accept: 'application/vnd.github+json' },
      signal: stop.signal,
    })
      .then((response) => (response.ok ? response.json() : null))
      .then((data: unknown) => setRelease(parseRelease(data) ?? 'failed'))
      .catch(() => {
        if (!stop.signal.aborted) setRelease('failed');
      });
    return () => {
      window.removeEventListener('popstate', onPopState);
      stop.abort();
    };
  }, []);

  const t = copy[lang];
  useEffect(() => {
    const url = lang === 'en' ? `${SITE_URL}/en/` : `${SITE_URL}/`;
    document.documentElement.lang = lang;
    document.title = t.title;
    document.querySelector('meta[name="description"]')?.setAttribute('content', t.description);
    document.querySelector('meta[property="og:title"]')?.setAttribute('content', t.title);
    document.querySelector('meta[property="og:description"]')?.setAttribute('content', t.description);
    document.querySelector('meta[property="og:url"]')?.setAttribute('content', url);
    document.querySelector('meta[property="og:locale"]')?.setAttribute('content', lang === 'en' ? 'en_US' : 'tr_TR');
    document.querySelector('meta[property="og:locale:alternate"]')?.setAttribute('content', lang === 'en' ? 'tr_TR' : 'en_US');
    document.querySelector('meta[name="twitter:title"]')?.setAttribute('content', t.title);
    document.querySelector('meta[name="twitter:description"]')?.setAttribute('content', t.description);
    document.querySelector('link[rel="canonical"]')?.setAttribute('href', url);
  }, [lang, t]);
  useEffect(() => {
    document.documentElement.dataset.encrypted = String(encrypted);
  }, [encrypted]);

  const setLang = useCallback((next: Lang) => {
    applyLang(next);
    try {
      localStorage.setItem(KEY, next);
    } catch {
      // The choice then lasts for this visit only.
    }
    const { pathname, hash } = window.location;
    if (pathname === '/' || pathname === '/en' || pathname === '/en/') {
      const target = (next === 'en' ? '/en/' : '/') + hash;
      if (window.location.pathname + hash !== target) window.history.pushState(null, '', target);
    }
  }, []);

  const site = useMemo(() => ({ lang, t, setLang, encrypted, setEncrypted, release }), [lang, t, setLang, encrypted, release]);
  return <SiteContext value={site}>{children}</SiteContext>;
}
