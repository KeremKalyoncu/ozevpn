import { useEffect, useRef, useState } from 'react';
import { useSite } from '../lib/site';
import { Cipher } from './Cipher';
import { Magnetic } from './Magnetic';

/** Clear at the top, away while reading down, back as a floating pill on the way up. */
export function SmartNavbar() {
  const { t, lang, setLang, encrypted } = useSite();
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
    ['#faq', t.nav.faq],
  ] as const;

  return (
    <header
      onFocus={() => setHidden(false)}
      className={`fixed inset-x-0 top-0 z-40 px-3 transition-transform duration-500 ease-out-expo ${hidden ? '-translate-y-[130%]' : ''}`}
    >
      <div
        className={`mx-auto flex items-center gap-3 border transition-[max-width,margin,padding,background-color,border-color] duration-500 ease-out-expo ${
          top
            ? 'mt-3 max-w-[84rem] border-transparent px-2 py-2 md:px-8'
            : 'mt-3 max-w-[60rem] rounded-full border-line-strong bg-canvas/75 px-3 py-2 backdrop-blur-xl'
        }`}
      >
        <a href="#top" aria-label={t.nav.home} className="flex min-h-11 shrink-0 items-center gap-2 rounded-full pr-1 text-lg font-medium tracking-tight">
          <img src="/lynx.png" width="34" height="34" alt="" />
          <span className="max-[400px]:hidden">ozevpn</span>
        </a>
        <span className="flex items-center gap-2 font-mono text-xs text-muted">
          <i className={`size-2 rounded-full transition-colors duration-500 ${encrypted ? 'bg-signal shadow-[0_0_12px_var(--color-signal)]' : 'bg-muted'}`} />
          <span className="max-lg:hidden">{encrypted ? t.nav.sealed : t.nav.open}</span>
        </span>
        <nav aria-label={t.nav.label} className="ml-auto hidden gap-1 lg:flex">
          {links.map(([href, label]) => (
            <a key={href} href={href} className="flex min-h-11 items-center rounded-full px-3 text-[0.95rem] text-muted transition-colors hover:text-ink">
              <Cipher>{label}</Cipher>
            </a>
          ))}
        </nav>
        <button
          type="button"
          onClick={() => setLang(lang === 'tr' ? 'en' : 'tr')}
          aria-label={t.nav.language}
          className="size-11 rounded-full font-mono text-sm text-muted transition-colors hover:text-ink max-lg:ml-auto"
        >
          {lang === 'tr' ? 'EN' : 'TR'}
        </button>
        <Magnetic>
          <a href="#download" className="flex min-h-11 items-center rounded-full bg-ink px-5 font-medium text-canvas transition-colors hover:bg-signal">
            <Cipher>{t.nav.download}</Cipher>
          </a>
        </Magnetic>
      </div>
    </header>
  );
}
