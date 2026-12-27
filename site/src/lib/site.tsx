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
const SiteContext = createContext<Site | null>(null);

export function useSite(): Site {
  const site = use(SiteContext);
  if (!site) throw new Error('useSite needs SiteProvider');
  return site;
}

export function SiteProvider({ children }: { children: ReactNode }) {
  const [lang, applyLang] = useState<Lang>('tr');
  const [encrypted, setEncrypted] = useState(false);
  const [release, setRelease] = useState<Release | null | 'failed'>(null);

  // The prerendered page is Turkish, so the saved choice is applied after hydration.
  useEffect(() => {
    try {
      if (localStorage.getItem(KEY) === 'en') applyLang('en');
    } catch {
      // The page works without storage.
    }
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
    return () => stop.abort();
  }, []);

  const t = copy[lang];
  useEffect(() => {
    document.documentElement.lang = lang;
    document.title = t.title;
    document.querySelector('meta[name="description"]')?.setAttribute('content', t.description);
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
  }, []);

  const site = useMemo(() => ({ lang, t, setLang, encrypted, setEncrypted, release }), [lang, t, setLang, encrypted, release]);
  return <SiteContext value={site}>{children}</SiteContext>;
}
