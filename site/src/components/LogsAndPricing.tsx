import { useRef, useState } from 'react';
import { gsap, prefersStill, useGSAP } from '../lib/motion';
import { REPO } from '../lib/release';
import { useSite } from '../lib/site';
import { flipTone } from '../lib/tone';
import { Cipher } from './Cipher';
import { DownloadLink } from './DownloadLink';
import { SectionHead } from './SectionHead';

function Logs() {
  const { t } = useSite();
  const l = t.logs;
  const links = [
    [`${REPO}/blob/main/PRIVACY.md`, l.links.privacy],
    [`${REPO}/blob/main/docs/THREAT-MODEL.md`, l.links.threat],
    [`${REPO}/blob/main/docs/VERIFICATION.md`, l.links.tests],
    ['https://scorecard.dev/viewer/?uri=github.com/KeremKalyoncu/ozevpn', 'OpenSSF Scorecard'],
  ] as const;
  return (
    <section id="logs" aria-labelledby="logs-title" className="pt-28 md:pt-48">
      <SectionHead index="05" label={l.label} id="logs-title" title={l.title} />
      <div className="wrap mt-20 md:mt-36">
        <dl>
          {l.rows.map((row, i) => (
            <div key={i} className={`swiss gap-y-2 border-t border-line-strong py-6 md:py-8 ${i === l.rows.length - 1 ? '-mx-5 bg-ink px-5 text-canvas' : ''}`}>
              <dt className="text-xl font-medium tracking-tight md:col-span-4 md:text-2xl">{row.title}</dt>
              <dd className="max-w-[58ch] leading-relaxed md:col-span-7 md:col-start-6 md:text-lg">{row.text}</dd>
            </div>
          ))}
        </dl>
        <ul className="flex flex-wrap gap-x-8 pt-6">
          {links.map(([href, label]) => (
            <li key={href} className="flex min-h-11 items-center">
              <a href={href} target="_blank" rel="noopener noreferrer" className="link pb-0.5">{label}</a>
            </li>
          ))}
        </ul>
      </div>
    </section>
  );
}

function Pricing() {
  const { t } = useSite();
  const p = t.pricing;
  const [period, setPeriod] = useState<'month' | 'year'>('month');
  const unit = useRef<HTMLSpanElement>(null);

  return (
    <section id="download" aria-labelledby="pricing-title" className="wrap pt-28 pb-28 md:pt-56 md:pb-48">
      <div className="swiss gap-y-6 border-t border-line-strong pt-5">
        <div className="flex flex-col justify-between gap-8 md:col-span-3">
          <h2 id="pricing-title" className="meta">06 / {p.title}</h2>
          <div>
            <fieldset className="flex gap-6">
              <legend className="sr-only">{p.period}</legend>
              {(['month', 'year'] as const).map((value) => (
                <label key={value} className={`flex min-h-11 cursor-pointer items-center border-b-2 text-lg transition-colors has-focus-visible:outline-2 has-focus-visible:outline-signal ${period === value ? 'border-ink' : 'border-transparent text-muted hover:text-ink'}`}>
                  <input
                    type="radio"
                    name="period"
                    value={value}
                    checked={period === value}
                    onChange={() => {
                      setPeriod(value);
                      if (!prefersStill()) gsap.fromTo(unit.current, { yPercent: 120 }, { yPercent: 0, duration: 1.1, ease: 'expo.out' });
                    }}
                    className="sr-only"
                  />
                  {p[value]}
                </label>
              ))}
            </fieldset>
            <p aria-live="polite" className="mt-4 text-muted">{p.joke[period]}</p>
          </div>
        </div>
        <p className="flex items-end gap-[2vw] md:col-span-9">
          <span className="-ml-[0.04em] text-[clamp(9rem,50vw,15rem)] leading-[0.78] font-medium tracking-[-0.08em] md:text-[clamp(14rem,37vw,38rem)]">₺0</span>
          <span className="overflow-hidden pb-[0.4vw] text-xl md:text-4xl md:tracking-tight">
            <span ref={unit} className="block whitespace-nowrap">{period === 'month' ? p.perMonth : p.perYear}</span>
          </span>
        </p>
      </div>

      <div className="mt-20 md:mt-32">
        {p.plans.map((plan, i) => (
          <div key={i} className="swiss items-start gap-y-5 border-t border-line-strong py-7 md:py-9">
            <h3 className="text-3xl leading-none font-medium tracking-[-0.035em] md:col-span-3 md:text-4xl">{plan.name}</h3>
            <div className="md:col-span-5">
              <p>{plan.points}</p>
              <p className="mt-2 font-mono text-xs leading-relaxed text-muted">{plan.detail}</p>
            </div>
            <div className="grid md:col-span-4">
              {i < 2 ? (
                <DownloadLink platform={i ? 'android' : 'windows'} label={plan.action} primary={i === 0} />
              ) : (
                <a href={`${REPO}/blob/main/vps/setup-vps.sh`} target="_blank" rel="noopener noreferrer" className="inline-flex min-h-14 items-center border border-line-strong px-6 font-medium transition-colors hover:border-signal hover:text-signal">
                  <Cipher>{plan.action}</Cipher>
                </a>
              )}
            </div>
          </div>
        ))}
      </div>
    </section>
  );
}

/** The light part of the page: what we don't keep, and what it costs. */
export function LogsAndPricing() {
  const root = useRef<HTMLDivElement>(null);
  useGSAP(() => (root.current ? flipTone(root.current) : undefined));
  return (
    <div ref={root}>
      <Logs />
      <Pricing />
    </div>
  );
}
