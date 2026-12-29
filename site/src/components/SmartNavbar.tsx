import { useEffect, useRef, useState } from 'react';
import { useSite } from '../lib/site';
import { Cipher } from './Cipher';
import { Magnetic } from './Magnetic';

/** Clear at the top, away while reading down, back as a flat bar on the way up. */
export function SmartNavbar() {
  const { t, lang, setLang } = useSite();
  const [top, setTop] = useState(true);
  const [hidden, setHidden] = useState(false);
  const last = useRef(0);

  useEffect(() => {
    const onScroll = () => {
      const y = window.scrollY;
      setTop(y < 40);
      if (Math.abs(y - last.current) < 6) return;
      setHidden(y > last.current && y > 160);
      last.current = y;
    };
    onScroll();
    window.addEventListener('scroll', onScroll, { passive: true });
    return () => window.removeEventListener('scroll', onScroll);
  }, []);

  const links = [
    ['#story', t.nav.story],
    ['#network', t.nav.network],
    ['#product', t.nav.product],
    ['#maker', t.nav.maker],
    ['#faq', t.nav.faq],
  ] as const;

  return (
    <header
      onFocus={() => setHidden(false)}
      className={`fixed inset-x-0 top-0 z-40 border-b transition-transform duration-700 ease-out-expo ${top ? 'border-transparent' : 'border-line-strong bg-canvas'} ${hidden ? '-translate-y-full' : ''}`}
    >
      <div className="wrap flex h-16 items-center gap-4">
        <a href="#top" aria-label={t.nav.home} className="flex min-h-11 shrink-0 items-center gap-2.5 text-lg font-medium tracking-tight">
          <img src="/lynx.png" width="34" height="34" alt="" />
          <span className="max-[400px]:hidden">ozevpn</span>
        </a>
        <nav aria-label={t.nav.label} className="ml-auto hidden gap-7 lg:flex">
          {links.map(([href, label]) => (
            <a key={href} href={href} className="flex min-h-11 items-center text-[0.95rem] text-muted transition-colors hover:text-ink">
              <Cipher>{label}</Cipher>
            </a>
          ))}
        </nav>
        <a
          href={lang === 'tr' ? '/en/' : '/'}
          hrefLang={lang === 'tr' ? 'en' : 'tr'}
          onClick={(event) => {
            event.preventDefault();
            setLang(lang === 'tr' ? 'en' : 'tr');
          }}
          aria-label={t.nav.language}
          className="flex size-11 items-center justify-center font-mono text-xs text-muted transition-colors hover:text-ink max-lg:ml-auto"
        >
          {lang === 'tr' ? 'EN' : 'TR'}
        </a>
        <Magnetic>
          <a href="#download" className="flex min-h-11 items-center bg-ink px-5 font-medium text-canvas transition-colors hover:bg-signal hover:text-on-signal">
            <Cipher>{t.nav.download}</Cipher>
          </a>
        </Magnetic>
      </div>
    </header>
  );
}
