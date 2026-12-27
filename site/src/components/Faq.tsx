import { Plus } from 'lucide-react';
import { useSite } from '../lib/site';

export function Faq() {
  const { t } = useSite();
  return (
    <section id="faq" aria-labelledby="faq-title" className="border-t border-line">
      <div className="wrap grid gap-10 py-24 md:py-36 lg:grid-cols-[1fr_1.6fr]">
        <h2 id="faq-title" className="title">{t.faq.title}</h2>
        <div className="border-t border-line">
          {t.faq.items.map((item) => (
            <details key={item.title} className="group border-b border-line">
              <summary className="flex min-h-16 cursor-pointer list-none items-center justify-between gap-6 py-4 text-lg font-medium transition-colors hover:text-signal">
                {item.title}
                <Plus size={20} aria-hidden="true" className="shrink-0 transition-transform duration-300 group-open:rotate-45" />
              </summary>
              <p className="max-w-[65ch] pb-6 leading-relaxed text-muted">{item.text}</p>
            </details>
          ))}
        </div>
      </div>
    </section>
  );
}
