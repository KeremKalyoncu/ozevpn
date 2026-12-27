import { useRef, type ReactNode } from 'react';
import { gsap, MOVES, useGSAP } from '../lib/motion';
import { useSite } from '../lib/site';
import { Reveal } from './Reveal';
import { SectionHead } from './SectionHead';

// Seconds, best of 3 tries: docs/VERIFICATION.md, v6.6.0 checks (2026-12-24).
const SPEED = [15.3, 3.7, 2.3];
// Tenths of the traffic that enter the tunnel; labelled as illustrative.
const SHARE = [9, 6, 2];

function Row({ label, children }: { label: string; children: ReactNode }) {
  return (
    <div className="swiss gap-y-6 border-t border-line-strong pt-5 pb-20 md:pb-32">
      <p className="meta md:col-span-3">{label}</p>
      <div className="md:col-span-9">{children}</div>
    </div>
  );
}

const FIGURE = '-ml-[0.05em] block text-[clamp(6.5rem,34vw,9rem)] leading-[0.8] font-medium tracking-[-0.07em] tabular-nums md:text-[clamp(9rem,21vw,21rem)]';

export function Measurements() {
  const { t, lang } = useSite();
  const m = t.measured;
  const root = useRef<HTMLDivElement>(null);
  const number = (value: number) => value.toLocaleString(lang, { minimumFractionDigits: 1 });

  useGSAP(
    () => {
      const media = gsap.matchMedia();
      media.add(MOVES, () => {
        gsap.utils.toArray<HTMLElement>('.grow', root.current).forEach((bar) =>
          gsap.from(bar, { scaleX: 0, duration: 1.8, ease: 'expo.out', scrollTrigger: { trigger: bar, start: 'top 90%', once: true } }),
        );
      });
      return () => media.revert();
    },
    { scope: root },
  );

  return (
    <section id="product" aria-labelledby="product-title" className="pt-28 md:pt-48">
      <SectionHead index="04" label={m.label} id="product-title" title={m.title} lead={m.lead} />
      <div ref={root} className="wrap mt-20 md:mt-36">
        <Row label={m.speed.label}>
          <div className="grid gap-x-6 gap-y-8 md:grid-cols-9 md:items-end">
            <p className="md:col-span-6">
              <span className={FIGURE}>{number(SPEED[1]!)}</span>
            </p>
            <div className="md:col-span-3">
              <h3 className="text-2xl leading-tight font-medium tracking-tight">{m.speed.title}</h3>
              <p className="mt-3 leading-relaxed text-muted">{m.speed.text}</p>
            </div>
          </div>
          <dl className="mt-14 font-mono text-sm md:mt-20">
            {m.speedRows.map((name, i) => (
              <div key={i} className="grid grid-cols-[1fr_auto] gap-x-4 border-t border-line pt-2 pb-4">
                <dt>{name}</dt>
                <dd className="tabular-nums">{number(SPEED[i]!)} {m.seconds}</dd>
                <dd aria-hidden="true" className="col-span-2 mt-3">
                  <div className={`grow h-7 origin-left ${['bg-raise', 'bg-signal', 'bg-ink'][i]}`} style={{ width: `${(SPEED[i]! / SPEED[0]!) * 100}%` }} />
                </dd>
              </div>
            ))}
          </dl>
        </Row>

        <Row label={m.kill.label}>
          <div className="grid gap-x-6 gap-y-10 md:grid-cols-9">
            <div className="md:col-span-3">
              <h3 className="text-2xl leading-tight font-medium tracking-tight">{m.kill.title}</h3>
              <p className="mt-3 leading-relaxed text-muted">{m.kill.text}</p>
              <p className="mt-6 font-mono text-xs text-muted">{m.killDate}</p>
            </div>
            <ul className="md:col-span-6">
              {m.killChecks.map((name) => (
                <li key={name} className="flex items-baseline justify-between border-b border-line py-3 text-2xl tracking-tight first:pt-0 md:text-4xl">
                  {name}
                  <span className="font-mono text-sm tracking-normal text-signal">{m.passed}</span>
                </li>
              ))}
            </ul>
          </div>
        </Row>

        <Row label={m.bank.label}>
          <Reveal as="h3" className="max-w-[14ch] text-[clamp(2.4rem,11vw,3.4rem)] leading-[0.94] font-medium tracking-[-0.045em] md:text-[clamp(3.4rem,6.6vw,7rem)]">{m.bank.title}</Reveal>
          <div className="mt-12 grid gap-x-6 gap-y-8 md:grid-cols-9">
            <p className="leading-relaxed text-muted md:col-span-3">{m.bank.text}</p>
            <dl className="font-mono text-sm md:col-span-6">
              {m.bankRows.map(([name, route], i) => (
                <div key={i} className="grid grid-cols-[8rem_1fr_auto] items-center gap-4 border-b border-line py-3">
                  <dt>{name}</dt>
                  <dd aria-hidden="true" className={`h-px ${i < 2 ? 'bg-line-strong' : 'bg-signal'}`} />
                  <dd className={i < 2 ? 'text-muted' : 'text-signal'}>{route}</dd>
                </div>
              ))}
            </dl>
          </div>
        </Row>

        <Row label={m.modes.label}>
          <div className="grid gap-x-6 gap-y-10 md:grid-cols-9">
            <div className="md:col-span-3">
              <h3 className="text-2xl leading-tight font-medium tracking-tight">{m.modes.title}</h3>
              <p className="mt-3 leading-relaxed text-muted">{m.modes.text}</p>
            </div>
            <ul className="grid gap-6 font-mono text-sm md:col-span-6">
              {m.modeRows.map((name, i) => (
                <li key={i}>
                  {name}
                  <span aria-hidden="true" className="mt-2 grid grid-cols-10 gap-px">
                    {Array.from({ length: 10 }, (_, cell) => (
                      <i key={cell} className={`h-12 md:h-16 ${cell < SHARE[i]! ? 'bg-ink' : 'bg-surface'}`} />
                    ))}
                  </span>
                </li>
              ))}
            </ul>
          </div>
        </Row>

        <figure className="swiss gap-y-4 border-t border-line-strong pt-5 pb-28 md:pb-48">
          <figcaption className="md:col-span-3">
            <span className="meta">{m.window.label}</span>
            <span className="mt-4 block max-w-[24ch] leading-relaxed text-muted max-md:mb-4">{m.window.text}</span>
          </figcaption>
          <img src={m.windowShot} alt={m.windowAlt} width="884" height="681" loading="lazy" decoding="async" className="h-auto w-full border border-line md:col-span-7" />
        </figure>
      </div>
    </section>
  );
}
