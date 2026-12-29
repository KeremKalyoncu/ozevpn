import { useSite } from '../lib/site';
import { DownloadLink } from './DownloadLink';

export function HeroTunnel() {
  const { t, lang, encrypted, setEncrypted } = useSite();
  const h = t.hero;

  return (
    <section id="top" aria-labelledby="hero-title" className="relative flex min-h-svh flex-col justify-between gap-10 pt-28 pb-8 md:pt-32">
      <div className="wrap"><div className="swiss relative gap-y-8">
        <h1 id="hero-title" className="display md:col-span-12 md:-ml-[0.05em]">
          {h.lines.map((line, i) => (
            <span key={`${lang}${line}`} className={`mask ${i === 1 ? 'md:pl-[16.5%]' : ''}`}>
              <span className={i === 1 ? 'pr-[0.1em] font-serif text-[1.12em] leading-[0.8] font-normal tracking-[-0.03em] italic' : ''}>{line}</span>
            </span>
          ))}
        </h1>
        <div className="max-[1400px]:grid max-[1400px]:gap-6 md:col-span-9 min-[1400px]:absolute min-[1400px]:right-0 min-[1400px]:bottom-[0.6vw] min-[1400px]:w-[24%]">
          <p className="max-w-[34ch] text-lg leading-snug">{h.deck}</p>
          <div className="grid gap-px max-[1400px]:sm:grid-cols-2 min-[1400px]:mt-7">
            <DownloadLink platform="windows" label={h.windows} primary />
            <DownloadLink platform="android" label={h.android} />
          </div>
        </div>
      </div></div>

      <div className="border-t border-line-strong pt-6 md:pt-8">
        <div className="wrap swiss gap-y-8">
          <div className="flex flex-col justify-between gap-4 md:col-span-3">
            <button
              type="button"
              aria-pressed={encrypted}
              aria-label={h.connect}
              aria-describedby="hero-hint"
              onClick={() => setEncrypted(!encrypted)}
              className="group flex items-center gap-4 text-left md:flex-col md:items-start"
            >
              <span className="lynx block size-20 shrink-0 overflow-hidden rounded-[22%] bg-surface md:size-24">
                <img src="/lynx.png" alt="" width="96" height="96" className="size-full" />
              </span>
              <span className="flex items-center gap-2.5 font-mono text-xs tracking-[0.14em] uppercase">
                <span aria-hidden="true" className={`size-2 shrink-0 transition-colors duration-500 ${encrypted ? 'bg-signal' : 'bg-line-strong'}`} />
                <span className={`transition-colors duration-500 ${encrypted ? 'text-signal' : 'text-muted'}`}>{encrypted ? h.stateOn : h.stateOff}</span>
              </span>
            </button>
            <p id="hero-hint" aria-live="polite" className="max-w-[28ch] text-sm leading-relaxed text-muted">{encrypted ? h.hintOn : h.hintOff}</p>
          </div>

          <div className="md:col-span-9">
            <div aria-hidden="true" className="meta hidden gap-4 border-b border-line-strong pb-3 sm:grid sm:grid-cols-[1.15fr_0.85fr_1.4fr]">
              <span>{h.colApp}</span>
              <span>{h.colRoute}</span>
              <span>{h.colState}</span>
            </div>
            <ul>
              {h.rows.map((row) => (
                <li
                  key={row.app}
                  className="grid grid-cols-[1fr_auto] items-baseline gap-x-4 gap-y-1 border-b border-line py-3.5 transition-colors duration-500 ease-out-expo sm:grid-cols-[1.15fr_0.85fr_1.4fr]"
                >
                  <span className="font-medium tracking-tight text-ink">{row.app}</span>
                  <span className={`font-mono text-xs transition-colors duration-500 sm:text-sm ${encrypted && !row.direct ? 'text-signal' : 'text-muted'}`}>{row.route}</span>
                  <span className={`col-span-2 font-mono text-xs transition-colors duration-500 sm:col-span-1 sm:text-sm ${encrypted && !row.direct ? 'text-ink' : 'text-muted'}`}>
                    {encrypted ? row.on : row.off}
                  </span>
                </li>
              ))}
            </ul>
            <p className="mt-3 font-mono text-xs text-muted">{h.note}</p>
          </div>
        </div>
      </div>
    </section>
  );
}
