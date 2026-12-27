import { useEffect, useRef } from 'react';
import { glyph } from '../lib/cipher';
import { gsap, MOVES, ScrollTrigger, useGSAP } from '../lib/motion';
import { useSite } from '../lib/site';
import { SectionHead } from './SectionHead';

const NAME = [...'discord.com'];
const TILE = 40;
const START = 380;
const END = 4240;
const GATE = 1240;
const PIPE = [1980, 3960] as const;
const RELAYS = [2820, 3220, 3620];
const LAYERS = [0, 1, 2];

/** The camera follows one packet through the three routes as the reader scrolls. */
export function PinnedEncryptionStory() {
  const { t, lang } = useSite();
  const root = useRef<HTMLElement>(null);

  useGSAP(
    () => {
      const media = gsap.matchMedia();
      media.add(MOVES, () => {
        const q = gsap.utils.selector(root);
        const stages = q('.stage');
        const lines = (i: number) => gsap.utils.selector(stages[i] ?? null)('.rise');
        gsap.set(stages.slice(1), { autoAlpha: 0 });
        [1, 2].forEach((i) => gsap.set(lines(i), { yPercent: 130 }));
        gsap.set(q('.tile-cipher'), { opacity: 0 });
        gsap.set(q('.layer'), { strokeDashoffset: 1, opacity: 0 });
        gsap.set(q('.miss, .site-name'), { opacity: 0 });

        const line = gsap.timeline({
          defaults: { ease: 'none' },
          scrollTrigger: { trigger: '.pin', start: 'top top', end: '+=320%', pin: true, scrub: 1, invalidateOnRefresh: true },
        });
        // One unit of time is 1% of the journey.
        const at = (x: number) => ((x - START) / (END - START)) * 100;
        line.to(q('.world'), { x: 720 - END, duration: 100 }, 0);
        line.to(q('.progress'), { scaleX: 1, duration: 100 }, 0);

        // Route 1: the name is split before the filter and closes up after it.
        line.to(q('.tile'), { x: (i: number) => (i - 5) * 9, y: (i: number) => (i % 2 ? 30 : -30), duration: 7, ease: 'power2.inOut' }, at(GATE) - 13);
        line.to(q('.miss'), { opacity: 1, duration: 2 }, at(GATE) - 1);
        line.to(q('.tile'), { x: 0, y: 0, duration: 7, ease: 'power2.inOut' }, at(GATE) + 6);

        // Route 2: every tile turns to cipher and three layers close around it.
        const seal = at(PIPE[0]) - 3;
        line.to(q('.tile-plain'), { opacity: 0, duration: 1, stagger: 0.5 }, seal);
        line.to(q('.tile-cipher'), { opacity: 1, duration: 1, stagger: 0.5 }, seal + 0.4);
        line.to(q('.tile-box'), { stroke: '#00ff94', fill: '#04170f', duration: 1, stagger: 0.5 }, seal);
        line.to(q('.layer'), { strokeDashoffset: 0, opacity: 1, duration: 5, stagger: 1.4 }, seal + 3);

        // Route 3: each relay takes one layer off.
        RELAYS.forEach((x, i) => {
          line.to(q(`.relay-${i} circle`), { stroke: '#00ff94', fill: '#04170f', duration: 1.5 }, at(x) - 3);
          line.to(q(`.layer-${2 - i}`), { opacity: 0, scale: 1.35, transformOrigin: '50% 50%', duration: 3 }, at(x));
        });
        const open = at(PIPE[1]) - 1;
        line.to(q('.tile-cipher'), { opacity: 0, duration: 1, stagger: 0.2 }, open);
        line.to(q('.tile-plain'), { opacity: 1, duration: 1, stagger: 0.2 }, open + 0.3);
        line.to(q('.tile-box'), { stroke: '#6b6f70', fill: '#141617', duration: 1, stagger: 0.2 }, open);

        [at(1640), at(2560)].forEach((time, i) => {
          line.to(lines(i), { yPercent: -130, duration: 3, ease: 'power2.in' }, time);
          line.set(stages[i]!, { autoAlpha: 0 }, time + 3).set(stages[i + 1]!, { autoAlpha: 1 }, time + 3);
          line.to(lines(i + 1), { yPercent: 0, duration: 4, ease: 'expo.out' }, time + 3);
        });
      });
      return () => media.revert();
    },
    { scope: root },
  );

  // The other language has other line breaks above the scene, which moves its start.
  useEffect(() => ScrollTrigger.refresh(), [lang]);

  return (
    <section id="story" ref={root} aria-labelledby="story-title" className="relative pt-28 md:pt-48">
      <SectionHead index="01" label={t.story.label} id="story-title" title={t.story.title} lead={t.story.lead} />
      <div className="pin flex min-h-svh flex-col justify-between gap-6 overflow-hidden pt-20 pb-8 motion-reduce:min-h-0 motion-reduce:justify-start">
        <svg viewBox="0 0 1440 460" preserveAspectRatio="xMidYMid slice" role="img" aria-label={t.story.scene} className="min-h-0 w-full flex-1 font-mono motion-reduce:h-80 motion-reduce:flex-none">
          <defs>
            <linearGradient id="pipe" x1="0" x2="1">
              <stop offset="0" stopColor="#00ff94" stopOpacity="0" />
              <stop offset="0.06" stopColor="#00ff94" stopOpacity="0.1" />
              <stop offset="0.94" stopColor="#00ff94" stopOpacity="0.1" />
              <stop offset="1" stopColor="#00ff94" stopOpacity="0" />
            </linearGradient>
          </defs>
          <g className="world" transform={`translate(${720 - START} 0)`} textAnchor="middle" fontSize="17">
            <line x1={START} x2={END} y1="230" y2="230" stroke="#fff" strokeOpacity="0.22" strokeDasharray="2 10" />

            <g fill="none" stroke="#fff" strokeOpacity="0.3">
              <rect x={START - 290} y="110" width="580" height="240" />
              <path d={`M${START - 80} 385h160M${START} 350v35`} />
            </g>
            <text x={START} y="82" fill="#979a98">{t.story.device}</text>

            <g>
              <path d={`M${GATE - 34} 40v380M${GATE + 34} 40v380`} stroke="#fff" strokeOpacity="0.4" />
              {Array.from({ length: 19 }, (_, i) => (
                <path key={i} d={`M${GATE - 34} ${50 + i * 20}h68`} stroke="#fff" strokeOpacity="0.14" />
              ))}
              <text x={GATE + 60} y="66" textAnchor="start" fill="#ecebe5" fontSize="20">{t.story.filter}</text>
              <text textAnchor="start" fill="#979a98">
                {t.story.rule.split(' ').map((part, i) => <tspan key={i} x={GATE + 60} y={94 + i * 24}>{part}</tspan>)}
              </text>
              <text className="miss" x={GATE + 60} y="400" textAnchor="start" fill="#00ff94" fontSize="20">{t.story.miss}</text>
            </g>

            <rect x={PIPE[0]} y="82" width={PIPE[1] - PIPE[0]} height="296" fill="url(#pipe)" />
            {Array.from({ length: 34 }, (_, i) => (
              <ellipse key={i} cx={PIPE[0] + 30 + i * 58} cy="230" rx="26" ry="148" fill="none" stroke="#00ff94" strokeOpacity={i % 4 ? 0.1 : 0.32} />
            ))}

            {RELAYS.map((x, i) => (
              <g key={x} className={`relay-${i}`}>
                <path d={`M${x} 82v-26`} stroke="#fff" strokeOpacity="0.4" />
                <circle cx={x} cy="44" r="13" fill="#141617" stroke="#6b6f70" strokeWidth="2" />
                <text x={x} y="418" fill="#979a98">{t.story.relays[i]}</text>
              </g>
            ))}

            <g fill="none" stroke="#fff" strokeOpacity="0.3">
              <rect x={END - 290} y="110" width="580" height="240" />
              <path d={`M${END - 290} 156h580`} />
            </g>
            <text x={END} y="82" fill="#979a98">{t.story.site}</text>
          </g>

          {/* The packet stays in the middle; the world moves past it. */}
          <g transform="translate(720 230)" textAnchor="middle" fontSize="22" fontWeight="600">
            <g className="max-md:scale-[0.66]">
            {LAYERS.map((i) => (
              <rect key={i} className={`layer motion-reduce:hidden layer-${i}`} x={-242 - i * 13} y={-40 - i * 13} width={484 + i * 26} height={80 + i * 26} rx={6 + i * 6} fill="none" stroke="#00ff94" strokeOpacity={0.95 - i * 0.25} strokeWidth="2" pathLength="1" strokeDasharray="1" />
            ))}
            {NAME.map((char, i) => (
              <g key={i} transform={`translate(${(i - 5) * TILE} 0)`}>
                <g className="tile">
                  <rect className="tile-box" x={-TILE / 2 + 1.5} y="-24" width={TILE - 3} height="48" fill="#141617" stroke="#6b6f70" />
                  <text className="tile-plain" y="8" fill="#ecebe5">{char}</text>
                  <text className="tile-cipher motion-reduce:hidden" y="8" fill="#00ff94" opacity="0">{glyph(i, 3)}</text>
                </g>
              </g>
            ))}
            </g>
          </g>
        </svg>

        <div className="wrap">
          <div className="mb-8 h-px bg-line-strong motion-reduce:hidden">
            <div className="progress h-[3px] origin-left -translate-y-px scale-x-0 bg-signal" />
          </div>
          <ol className="grid motion-reduce:gap-14">
            {t.story.stages.map((stage, i) => (
              // Keyed by position: a language change must keep the elements the timeline holds.
              <li key={i} className="stage swiss col-start-1 row-start-1 content-start gap-y-3 motion-reduce:col-auto motion-reduce:row-auto">
                <p className="meta text-signal md:col-span-3">{i + 1}/3 {stage.route}</p>
                <h3 className="line-mask overflow-hidden text-[clamp(1.9rem,8vw,2.6rem)] leading-[0.96] font-medium tracking-[-0.04em] md:col-span-5 md:text-[clamp(2.4rem,4.2vw,4.4rem)]">
                  <span className="rise block">{stage.title}</span>
                </h3>
                <div className="overflow-hidden md:col-span-4">
                  <p className="rise lead min-h-40 md:min-h-32">{stage.text}</p>
                </div>
              </li>
            ))}
          </ol>
        </div>
      </div>
    </section>
  );
}
