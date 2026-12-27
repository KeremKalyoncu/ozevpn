import { Check } from 'lucide-react';
import { motion } from 'framer-motion';
import { useRef, useState } from 'react';
import { REPO } from '../lib/release';
import { gsap, MOVES, useGSAP } from '../lib/motion';
import { useSite } from '../lib/site';
import { AuditDialog } from './AuditDialog';
import { Cipher } from './Cipher';
import { DownloadLink } from './DownloadLink';
import { Spot } from './Spot';

// Seconds, best of 3 tries: docs/VERIFICATION.md, v6.6.0 checks (2026-12-24).
const SPEED = [15.3, 3.7, 2.3];
// Tenths of the traffic that enter the tunnel; labelled as illustrative.
const SHARE = [9, 6, 2];

function CardText({ title, text }: { title: string; text: string }) {
  return (
    <>
      <h3 className="text-xl font-medium tracking-tight md:text-2xl">{title}</h3>
      <p className="mt-2 leading-relaxed text-muted">{text}</p>
    </>
  );
}

function Bento() {
  const { t, lang } = useSite();
  const b = t.bento;
  const root = useRef<HTMLDivElement>(null);
  const seconds = (value: number) => `${value.toLocaleString(lang, { minimumFractionDigits: 1, maximumFractionDigits: 1 })} ${b.seconds}`;

  useGSAP(
    () => {
      const media = gsap.matchMedia();
      media.add(MOVES, () => {
        const q = gsap.utils.selector(root);
        gsap.from(q('.card'), {
          y: 48, opacity: 0, duration: 0.9, ease: 'expo.out', stagger: 0.08, clearProps: 'transform,opacity',
          scrollTrigger: { trigger: root.current, start: 'top 78%', once: true },
        });
        q('.bar').forEach((bar, i) => {
          const label = q('.bar-value')[i];
          const value = SPEED[i] ?? 0;
          const state = { value: 0 };
          const scrollTrigger = { trigger: bar, start: 'top 88%', once: true };
          gsap.from(bar, { scaleX: 0, duration: 1.4, ease: 'expo.out', delay: i * 0.12, scrollTrigger });
          gsap.to(state, {
            value, duration: 1.4, ease: 'expo.out', delay: i * 0.12, scrollTrigger,
            onUpdate: () => {
              if (label) label.textContent = seconds(state.value);
            },
          });
        });
      });
      return () => media.revert();
    },
    { scope: root, dependencies: [lang], revertOnUpdate: true },
  );

  return (
    <div ref={root} className="mt-12 grid gap-4 md:grid-cols-6">
      <div className="card md:col-span-6 lg:col-span-4 lg:row-span-2">
        <Spot className="flex h-full flex-col overflow-hidden p-6 md:p-8">
          <CardText {...b.window} />
          <img src={b.windowShot} alt={b.windowAlt} width="884" height="681" loading="lazy" decoding="async" className="mt-8 -mb-24 w-full flex-1 rounded-t-xl border border-line object-cover object-top" />
        </Spot>
      </div>

      <div className="card md:col-span-3 lg:col-span-2">
        <Spot className="h-full p-6 md:p-8">
          <CardText {...b.kill} />
          <ul className="mt-5 flex flex-wrap gap-2 font-mono text-sm">
            {b.killChecks.map((name) => (
              <li key={name} className="flex items-center gap-1.5 rounded-md bg-raise px-2.5 py-1.5">
                <Check size={14} aria-hidden="true" className="text-signal" />
                {name}
              </li>
            ))}
          </ul>
          <p className="mt-4 text-sm text-muted">{b.killResult}</p>
        </Spot>
      </div>

      <div className="card md:col-span-3 lg:col-span-2">
        <Spot className="h-full p-6 md:p-8">
          <CardText {...b.bank} />
          <dl className="mt-5 font-mono text-sm">
            {b.bankRows.map(([name, route], i) => (
              <div key={name} className="flex items-center justify-between border-t border-line py-2.5">
                <dt>{name}</dt>
                <dd className={i < 2 ? 'text-muted' : 'text-signal'}>{route}</dd>
              </div>
            ))}
          </dl>
        </Spot>
      </div>

      <div className="card md:col-span-3">
        <Spot className="h-full p-6 md:p-8">
          <CardText {...b.speed} />
          <dl className="mt-6 grid gap-4 font-mono text-sm">
            {b.speedRows.map((name, i) => (
              <div key={name} className="grid grid-cols-[1fr_auto] gap-2">
                <dt>{name}</dt>
                <dd className="bar-value tabular-nums">{seconds(SPEED[i] ?? 0)}</dd>
                <dd aria-hidden="true" className="col-span-2 h-2.5 overflow-hidden rounded-full bg-raise">
                  <div className={`bar h-full origin-left rounded-full ${i ? 'bg-signal' : 'bg-muted'}`} style={{ width: `${((SPEED[i] ?? 0) / SPEED[0]!) * 100}%` }} />
                </dd>
              </div>
            ))}
          </dl>
        </Spot>
      </div>

      <div className="card md:col-span-3">
        <Spot className="h-full p-6 md:p-8">
          <CardText {...b.modes} />
          <ul className="mt-6 grid gap-4 font-mono text-sm">
            {b.modeRows.map((name, i) => (
              <li key={name}>
                {name}
                <span aria-hidden="true" className="mt-2 grid grid-cols-10 gap-1.5">
                  {Array.from({ length: 10 }, (_, cell) => (
                    <i key={cell} className={`h-2.5 rounded-sm ${cell < (SHARE[i] ?? 0) ? 'bg-signal' : 'bg-raise'}`} />
                  ))}
                </span>
              </li>
            ))}
          </ul>
        </Spot>
      </div>

      <div className="card md:col-span-6">
        <Spot className="flex flex-col gap-6 p-6 md:flex-row md:items-center md:justify-between md:p-8">
          <div className="max-w-[60ch]">
            <CardText {...b.audit} />
          </div>
          <div className="shrink-0">
            <AuditDialog />
          </div>
        </Spot>
      </div>
    </div>
  );
}

function Pricing() {
  const { t } = useSite();
  const p = t.pricing;
  const [period, setPeriod] = useState<'month' | 'year'>('month');

  return (
    <section id="download" aria-labelledby="pricing-title" className="wrap pb-24 md:pb-36">
      <div className="flex flex-wrap items-end justify-between gap-6">
        <div>
          <h2 id="pricing-title" className="title">{p.title}</h2>
          <p aria-live="polite" className="lead mt-4">{p.joke[period]}</p>
        </div>
        <fieldset className="flex rounded-full border border-line-strong p-1">
          <legend className="sr-only">{p.period}</legend>
          {(['month', 'year'] as const).map((value) => (
            <label key={value} className={`relative flex min-h-11 cursor-pointer items-center rounded-full px-5 transition-colors has-focus-visible:outline-2 has-focus-visible:outline-signal ${period === value ? 'text-on-signal' : 'text-muted hover:text-ink'}`}>
              <input type="radio" name="period" value={value} checked={period === value} onChange={() => setPeriod(value)} className="sr-only" />
              {period === value && <motion.span layoutId="period" transition={{ type: 'spring', stiffness: 420, damping: 36 }} className="absolute inset-0 rounded-full bg-signal" />}
              <span className="relative font-medium">{p[value]}</span>
            </label>
          ))}
        </fieldset>
      </div>

      <div className="mt-12 grid gap-4 lg:grid-cols-3">
        {p.plans.map((plan, i) => (
          <Spot key={plan.name} className="flex flex-col p-6 md:p-8">
            <h3 className="text-2xl font-medium tracking-tight">{plan.name}</h3>
            <p className="mt-1 text-muted lg:min-h-12">{plan.detail}</p>
            <p className="mt-6 flex items-baseline gap-2 font-mono">
              <span className="text-6xl font-medium tracking-tighter">₺0</span>
              <span className="grid overflow-hidden text-muted">
                <motion.span key={period} initial={{ y: '100%' }} animate={{ y: 0 }} transition={{ duration: 0.4, ease: [0.16, 1, 0.3, 1] }}>
                  {period === 'month' ? p.perMonth : p.perYear}
                </motion.span>
              </span>
            </p>
            <ul className="my-8 grid gap-3">
              {plan.points.map((point) => (
                <li key={point} className="flex items-start gap-3">
                  <Check size={18} aria-hidden="true" className="mt-0.5 shrink-0 text-signal" />
                  {point}
                </li>
              ))}
            </ul>
            {i < 2 ? (
              <DownloadLink platform={i ? 'android' : 'windows'} label={plan.action} primary={i === 0} className="mt-auto w-full" />
            ) : (
              <a href={`${REPO}/blob/main/vps/setup-vps.sh`} target="_blank" rel="noopener noreferrer" className="mt-auto inline-flex min-h-12 items-center justify-center rounded-full border border-line-strong px-6 font-medium transition-colors hover:border-signal hover:text-signal">
                <Cipher>{plan.action}</Cipher>
              </a>
            )}
          </Spot>
        ))}
      </div>
    </section>
  );
}

export function SecurityBentoAndPricing() {
  const { t } = useSite();
  return (
    <>
      <section id="product" aria-labelledby="product-title" className="border-t border-line">
        <div className="wrap py-24 md:py-36">
          <h2 id="product-title" className="title max-w-[16ch]">{t.bento.title}</h2>
          <p className="lead mt-6">{t.bento.lead}</p>
          <Bento />
        </div>
      </section>
      <Pricing />
    </>
  );
}
