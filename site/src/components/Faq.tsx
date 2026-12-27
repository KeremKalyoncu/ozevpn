import { useSite } from '../lib/site';
import { SectionHead } from './SectionHead';

export function Faq() {
  const { t } = useSite();
  return (
    <section id="faq" aria-labelledby="faq-title" className="pt-28 pb-28 md:pt-48 md:pb-48">
      <SectionHead index="07" label={t.faq.label} id="faq-title" title={t.faq.title} />
      <div className="wrap swiss mt-16 md:mt-28">
        <div className="border-b border-line-strong md:col-span-9 md:col-start-4">
          {t.faq.items.map((item, i) => (
            <details key={i} className="group border-t border-line-strong">
              <summary className="flex cursor-pointer list-none items-baseline justify-between gap-6 py-6 text-xl leading-snug tracking-tight transition-colors hover:text-signal md:py-7 md:text-3xl">
                {item.title}
                <span aria-hidden="true" className="font-mono text-2xl leading-none font-light transition-transform duration-700 ease-out-expo group-open:rotate-45">+</span>
              </summary>
              <p className="max-w-[60ch] pb-8 leading-relaxed text-muted md:text-lg">{item.text}</p>
            </details>
          ))}
        </div>
      </div>
    </section>
  );
}
