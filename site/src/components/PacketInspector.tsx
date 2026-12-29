import { useRef, type CSSProperties, type PointerEvent } from 'react';
import { gsap, MOVES, prefersStill, useGSAP } from '../lib/motion';
import { bytes, inName, PLAIN, SEALED } from '../lib/packet';
import { useSite } from '../lib/site';
import { SectionHead } from './SectionHead';

const plain = bytes(PLAIN);
const sealed = bytes(SEALED);
const REST = 46;

function Dump({ hex, marked }: { hex: string[]; marked?: (index: number) => boolean }) {
  return (
    <div className="grid grid-cols-8 font-mono text-[clamp(1rem,4.6vw,1.4rem)] leading-none md:grid-cols-16 md:text-[clamp(1.1rem,2.1vw,2.2rem)]">
      {hex.map((byte, i) => (
        <span key={i} className={`flex h-[1.7em] items-center ${marked?.(i) ? 'text-signal' : ''}`}>{byte}</span>
      ))}
    </div>
  );
}

/** The same packet twice; a curtain under the pointer cuts between the two. */
export function PacketInspector() {
  const { t } = useSite();
  const p = t.packet;
  const stage = useRef<HTMLDivElement>(null);
  const slider = useRef<HTMLInputElement>(null);
  const cut = useRef({ value: REST });
  const dragging = useRef(false);

  const paint = () => {
    stage.current?.style.setProperty('--cut', `${cut.current.value}%`);
    if (slider.current && document.activeElement !== slider.current) slider.current.value = String(Math.round(cut.current.value));
  };

  const aim = (value: number) => {
    if (prefersStill()) {
      cut.current.value = value;
      paint();
    } else gsap.to(cut.current, { value, duration: 0.9, ease: 'expo.out', overwrite: true, onUpdate: paint });
  };

  // The curtain crosses once on its own, so the reader sees that it moves.
  useGSAP(() => {
    const media = gsap.matchMedia();
    media.add(MOVES, () => {
      cut.current.value = 100;
      paint();
      gsap.to(cut.current, {
        value: REST, duration: 2.2, ease: 'expo.inOut', onUpdate: paint,
        scrollTrigger: { trigger: stage.current, start: 'top 60%', once: true },
      });
    });
    return () => media.revert();
  });

  const follow = (event: PointerEvent<HTMLDivElement>) => {
    const box = event.currentTarget.getBoundingClientRect();
    aim(Math.min(100, Math.max(0, ((event.clientX - box.left) / box.width) * 100)));
  };

  return (
    <section id="packet" aria-labelledby="packet-title" className="pt-28 md:pt-48">
      <SectionHead id="packet-title" title={p.title} lead={p.lead} />

      <div
        ref={stage}
        role="img"
        aria-label={p.scene}
        onPointerDown={(event) => {
          dragging.current = true;
          event.currentTarget.setPointerCapture(event.pointerId);
          follow(event);
        }}
        onPointerMove={(event) => {
          if (dragging.current) follow(event);
        }}
        onPointerUp={() => (dragging.current = false)}
        onPointerCancel={() => (dragging.current = false)}
        style={{ '--cut': `${REST}%` } as CSSProperties}
        className="relative mt-14 touch-pan-y cursor-ew-resize overflow-hidden border-y border-line-strong select-none md:mt-24"
      >
        <div aria-hidden="true" className="bg-surface" style={{ clipPath: 'inset(0 calc(100% - var(--cut)) 0 0)' }}>
          <div className="wrap relative pt-6 pb-10 md:pt-8 md:pb-14">
            <p className="meta mb-8 md:mb-12">{p.plain}</p>
            <div className="relative min-h-[27.2em] text-[clamp(1rem,4.6vw,1.4rem)] md:min-h-[13.6em] md:text-[clamp(1.1rem,2.1vw,2.2rem)]">
              <Dump hex={plain} marked={inName} />
              <p className="absolute bottom-0 left-0 -ml-[0.05em] text-[clamp(3.6rem,17.6vw,17rem)] leading-[0.8] font-medium tracking-[-0.06em] md:text-[clamp(6rem,16.4vw,17rem)]">example.org</p>
            </div>
          </div>
        </div>
        <div aria-hidden="true" className="absolute inset-0 bg-signal text-on-signal" style={{ clipPath: 'inset(0 0 0 var(--cut))' }}>
          <div className="wrap pt-6 md:pt-8">
            <p className="meta mb-8 text-right text-on-signal md:mb-12">{p.sealed}</p>
            <Dump hex={sealed} />
          </div>
        </div>
        <i aria-hidden="true" className="absolute inset-y-0 w-px bg-ink" style={{ left: 'var(--cut)' }} />
      </div>

      <div className="wrap swiss gap-y-10 pt-6">
        <label className="md:col-span-3">
          <span className="meta">{p.hint}</span>
          <input ref={slider} type="range" min="0" max="100" defaultValue={REST} onChange={(event) => aim(Number(event.target.value))} className="cutter mt-1" />
        </label>
        {[p.plainFacts, p.sealedFacts].map((facts, side) => (
          <dl key={side} className={side ? 'md:col-span-5' : 'md:col-span-4'}>
            {facts.map((fact) => (
              <div key={fact.title} className="grid grid-cols-[8.5rem_1fr] gap-4 border-b border-line py-2.5 font-mono text-[0.8125rem]">
                <dt className="text-muted">{fact.title}</dt>
                <dd className={side ? '' : 'text-ink'}>{fact.text}</dd>
              </div>
            ))}
          </dl>
        ))}
        <p className="font-mono text-xs leading-relaxed text-muted md:col-span-9 md:col-start-4">{p.note}</p>
      </div>
    </section>
  );
}
