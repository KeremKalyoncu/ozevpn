import { REPO } from '../lib/release';
import { useSite } from '../lib/site';
import { SectionHead } from './SectionHead';

/** Who is behind the program, and how to reach them. */
export function Maker() {
  const { t } = useSite();
  const m = t.maker;
  const links = [
    [`${REPO}/issues/new/choose`, m.links.report],
    ['https://github.com/KeremKalyoncu', m.links.profile],
    [REPO, m.links.star],
  ] as const;
  return (
    <section id="maker" aria-labelledby="maker-title" className="pt-28 md:pt-48">
      <SectionHead id="maker-title" title={m.title} />
      <div className="wrap swiss mt-16 gap-y-8 md:mt-28">
        <div className="border-t border-line-strong pt-5 md:col-span-4">
          <p className="text-3xl leading-none font-medium tracking-[-0.035em] md:text-4xl">Kerem Kalyoncu</p>
          <p className="mt-3 text-muted">{m.role}</p>
        </div>
        <div className="border-t border-line-strong pt-5 md:col-span-7 md:col-start-6">
          {m.text.map((line, i) => (
            <p key={i} className="mb-5 max-w-[52ch] text-xl leading-snug tracking-tight md:text-2xl">{line}</p>
          ))}
          <ul className="flex flex-wrap gap-x-8">
            {links.map(([href, label]) => (
              <li key={href} className="flex min-h-11 items-center">
                <a href={href} target="_blank" rel="noopener noreferrer" className="link pb-0.5">{label}</a>
              </li>
            ))}
          </ul>
        </div>
      </div>
    </section>
  );
}
