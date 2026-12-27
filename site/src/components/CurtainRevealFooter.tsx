import { LATEST, REPO } from '../lib/release';
import { useSite } from '../lib/site';
import { useLenis } from './SmoothScrollProvider';

/** Sits still under the page, which slides up off it like a curtain. */
export function CurtainRevealFooter() {
  const { t, lang, release } = useSite();
  const lenis = useLenis();
  const f = t.footer;
  const links = [
    [REPO, f.links.source],
    [LATEST, f.links.releases],
    [`${REPO}/blob/main/PRIVACY.md`, f.links.privacy],
    [`${REPO}/blob/main/SECURITY.md`, f.links.security],
    [`${REPO}/blob/main/LICENSE`, f.links.licence],
  ] as const;
  const ready = release && release !== 'failed' ? release : null;
  const biggest = Math.max(1, ...(ready?.files.map((file) => file.size) ?? []));

  // Keyboard focus can land here while the page still covers the footer.
  const uncover = () => {
    if (lenis) lenis.scrollTo('bottom');
    else window.scrollTo(0, document.documentElement.scrollHeight);
  };

  return (
    <footer onFocus={(event) => event.target.matches(':focus-visible') && uncover()} className="curtain overflow-hidden bg-canvas">
      <div className="wrap flex min-h-[78svh] flex-col justify-between gap-10 pt-16 pb-6">
        <div className="swiss gap-y-10">
          <ul className="max-md:order-last md:col-span-3">
            {links.map(([href, label]) => (
              <li key={href}>
                <a href={href} target="_blank" rel="noopener noreferrer" className="inline-flex min-h-11 items-center text-muted transition-colors hover:text-ink">{label}</a>
              </li>
            ))}
          </ul>
          <p className="max-w-[15ch] text-[clamp(2.2rem,10vw,3rem)] leading-[0.95] font-medium tracking-[-0.045em] md:col-span-9 md:text-[clamp(3rem,5.6vw,6rem)]">{f.line}</p>
        </div>

        <div className="border-t border-line-strong pt-5 font-mono text-sm">
          {ready ? (
            <div className="grid gap-4 md:grid-cols-[1fr_auto] md:items-end">
              <div>
                <p>
                  <span className="text-muted">{f.release} </span>
                  <span className="text-signal">{ready.version}</span>
                  {ready.date && <span className="text-muted"> · {new Date(ready.date).toLocaleDateString(lang, { day: 'numeric', month: 'long', year: 'numeric' })}</span>}
                </p>
                <p className="mt-1 text-muted">
                  {ready.files.filter((file) => file.hashed).length} {f.of} {ready.files.length} {f.hashed}
                </p>
              </div>
              <div role="img" aria-label={f.files} className="flex h-12 items-end gap-1">
                {ready.files.map((file) => (
                  <i key={file.name} title={file.name} className={`w-1.5 ${file.hashed ? 'bg-signal' : 'bg-muted'}`} style={{ height: `${8 + 92 * (Math.log1p(file.size) / Math.log1p(biggest)) ** 3}%` }} />
                ))}
              </div>
            </div>
          ) : (
            <p className="text-muted">{release === 'failed' ? f.failed : f.loading}</p>
          )}
        </div>

        <div>
          <p aria-hidden="true" className="-ml-[0.05em] text-[clamp(4.5rem,30vw,32.5rem)] leading-[0.8] font-medium tracking-[-0.075em] select-none">ozevpn</p>
          <div className="mt-8 flex items-center justify-between text-sm text-muted">
            <span>© 2026 OzeVPN</span>
            <a href="#top" className="inline-flex min-h-11 items-center transition-colors hover:text-signal">{f.top}</a>
          </div>
        </div>
      </div>
    </footer>
  );
}
