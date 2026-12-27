import { X } from 'lucide-react';
import { useRef } from 'react';
import { REPO } from '../lib/release';
import { useSite } from '../lib/site';
import { Cipher } from './Cipher';
import { useLenis } from './SmoothScrollProvider';

export function AuditDialog() {
  const { t } = useSite();
  const lenis = useLenis();
  const dialog = useRef<HTMLDialogElement>(null);
  const links = [
    [`${REPO}/blob/main/PRIVACY.md`, t.audit.links.privacy],
    [`${REPO}/blob/main/docs/THREAT-MODEL.md`, t.audit.links.threat],
    [`${REPO}/blob/main/docs/VERIFICATION.md`, t.audit.links.tests],
    ['https://scorecard.dev/viewer/?uri=github.com/KeremKalyoncu/ozevpn', 'OpenSSF Scorecard'],
  ] as const;

  return (
    <>
      <button
        type="button"
        aria-haspopup="dialog"
        onClick={() => {
          dialog.current?.showModal();
          lenis?.stop();
        }}
        className="min-h-12 rounded-full border border-line-strong px-6 font-medium transition-colors hover:border-signal hover:text-signal"
      >
        <Cipher>{t.bento.auditOpen}</Cipher>
      </button>
      <dialog
        ref={dialog}
        aria-labelledby="audit-title"
        data-lenis-prevent
        onClose={() => lenis?.start()}
        onClick={(event) => event.target === event.currentTarget && dialog.current?.close()}
        className="m-auto max-h-[86svh] w-[min(46rem,calc(100vw-2rem))] overflow-y-auto overscroll-contain rounded-3xl border border-line-strong bg-surface p-0 text-left text-ink"
      >
        <div className="p-6 md:p-10">
          <div className="flex items-start justify-between gap-6">
            <h2 id="audit-title" className="text-3xl font-medium tracking-tight">{t.audit.title}</h2>
            <button type="button" aria-label={t.audit.close} onClick={() => dialog.current?.close()} className="grid size-11 shrink-0 place-items-center rounded-full border border-line-strong transition-colors hover:border-signal hover:text-signal">
              <X size={18} aria-hidden="true" />
            </button>
          </div>
          <dl className="mt-6">
            {t.audit.rows.map((row) => (
              <div key={row.title} className="grid gap-1 border-t border-line py-4 md:grid-cols-[13rem_1fr] md:gap-6">
                <dt className="font-medium">{row.title}</dt>
                <dd className="leading-relaxed text-muted">{row.text}</dd>
              </div>
            ))}
          </dl>
          <ul className="flex flex-wrap gap-x-6 border-t border-line pt-3">
            {links.map(([href, label]) => (
              <li key={href}>
                <a href={href} target="_blank" rel="noopener noreferrer" className="inline-flex min-h-11 items-center text-signal underline-offset-4 hover:underline">{label}</a>
              </li>
            ))}
          </ul>
        </div>
      </dialog>
    </>
  );
}
