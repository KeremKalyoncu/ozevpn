import { useEffect, useRef, type RefObject } from 'react';
import { glyph } from '../lib/cipher';
import { gsap, prefersStill, whileVisible } from '../lib/motion';
import { useSite } from '../lib/site';
import { DownloadLink } from './DownloadLink';

// Each row is one app's traffic: what it says on the wire, its speed, and
// whether it stays readable. Banks do, because OzeVPN never tunnels them.
const ROWS = [
  { text: 'discord.com  gateway.discord.gg  cdn.discordapp.com  ', speed: 34, direct: false },
  { text: 'youtube.com  i.ytimg.com  googlevideo.com  ', speed: 52, direct: false },
  { text: 'banka.example  sube.banka.example  ', speed: 26, direct: true },
  { text: 'roblox.com  apis.roblox.com  rbxcdn.com  ', speed: 44, direct: false },
  { text: 'wattpad.com  a.wattpad.com  ', speed: 38, direct: false },
];

const wrapIndex = (value: number, length: number) => ((value % length) + length) % length;

/** Names flow left to right behind the lynx; when it is on they leave it as cipher. */
function Wire({ on, gate }: { on: boolean; gate: RefObject<HTMLElement | null> }) {
  const canvas = useRef<HTMLCanvasElement>(null);
  const reach = useRef({ value: 0 });
  const redraw = useRef<() => void>(() => {});

  useEffect(() => {
    const still = prefersStill();
    gsap.to(reach.current, {
      value: on ? 1 : 0,
      duration: still ? 0 : 1.8,
      ease: 'expo.out',
      overwrite: true,
      onUpdate: () => still && redraw.current(),
    });
  }, [on]);

  useEffect(() => {
    const node = canvas.current;
    const ctx = node?.getContext('2d');
    if (!node || !ctx) return;
    let width = 0;
    let height = 0;
    let clock = 0;

    const draw = () => {
      const size = width < 640 ? 15 : 22;
      ctx.clearRect(0, 0, width, height);
      ctx.font = `500 ${size}px "JetBrains Mono", monospace`;
      ctx.textBaseline = 'middle';
      const cell = ctx.measureText('0').width;
      const middle = gate.current ? gate.current.offsetLeft + gate.current.offsetWidth / 2 : width / 2;
      const front = middle + reach.current.value * (width - middle + cell);
      ROWS.forEach((row, r) => {
        const y = (height / ROWS.length) * (r + 0.5);
        const moved = (clock * row.speed) / cell;
        const shift = Math.floor(moved);
        let plain = '';
        let sealed = '';
        let sealedAt = 0;
        let tail = '';
        let tailAt = 0;
        const x0 = (moved - shift - 1) * cell;
        for (let c = 0; c * cell + x0 < width; c++) {
          const index = c - shift;
          const char = row.text.charAt(wrapIndex(index, row.text.length));
          const x = c * cell + x0;
          if (x < middle) plain += char;
          else if (!row.direct && x < front) {
            if (!sealed) sealedAt = x;
            sealed += glyph(index, Math.floor(clock * 2 + c * 0.3));
          } else {
            if (!tail) tailAt = x;
            tail += char;
          }
        }
        ctx.fillStyle = 'rgba(236,235,229,0.62)';
        ctx.fillText(plain, x0, y);
        if (tail) {
          ctx.fillStyle = row.direct ? 'rgba(236,235,229,0.62)' : 'rgba(236,235,229,0.95)';
          ctx.fillText(tail, tailAt, y);
        }
        if (sealed) {
          ctx.fillStyle = 'rgba(0,255,148,0.85)';
          ctx.fillText(sealed, sealedAt, y);
        }
      });
    };
    redraw.current = draw;

    const resize = new ResizeObserver(() => {
      const ratio = Math.min(2, window.devicePixelRatio || 1);
      width = node.clientWidth;
      height = node.clientHeight;
      node.width = width * ratio;
      node.height = height * ratio;
      ctx.setTransform(ratio, 0, 0, ratio, 0, 0);
      draw();
    });
    resize.observe(node);
    void document.fonts.load('500 18px "JetBrains Mono"').then(draw);

    const tick = (_time: number, delta: number) => {
      clock += Math.min(delta, 50) / 1000;
      draw();
    };
    const stopWatching = prefersStill()
      ? () => {}
      : whileVisible(node, (visible) => (visible ? gsap.ticker.add(tick) : gsap.ticker.remove(tick)));
    return () => {
      resize.disconnect();
      stopWatching();
      gsap.ticker.remove(tick);
    };
  }, [gate]);

  return <canvas ref={canvas} aria-hidden="true" className="wire absolute inset-0 size-full" />;
}

export function HeroTunnel() {
  const { t, lang, encrypted, setEncrypted, release } = useSite();
  const gate = useRef<HTMLButtonElement>(null);
  const version = release && release !== 'failed' ? release.version : null;
  return (
    <section id="top" aria-labelledby="hero-title" className="relative flex min-h-svh flex-col justify-between gap-10 pt-28 pb-8 md:pt-32">
      <div className="wrap"><div className="swiss relative gap-y-8">
        <ul className="meta max-md:hidden md:col-span-3 md:pt-[1.4vw]">
          {t.hero.facts.map((fact) => <li key={fact}>{fact}</li>)}
          {version && <li>{version}</li>}
        </ul>
        <h1 id="hero-title" className="display md:col-span-9 md:-ml-[0.05em]">
          {t.hero.lines.map((line, i) => (
            <span key={`${lang}${line}`} className={`mask ${i === 1 ? 'md:pl-[16.5%]' : ''}`}>
              <span className={i === 1 ? 'pr-[0.1em] font-serif text-[1.12em] leading-[0.8] font-normal tracking-[-0.03em] italic' : ''}>{line}</span>
            </span>
          ))}
        </h1>
        <div className="max-[1400px]:grid max-[1400px]:gap-6 md:col-span-9 md:col-start-4 min-[1400px]:absolute min-[1400px]:right-0 min-[1400px]:bottom-[0.6vw] min-[1400px]:w-[24%]">
          <p className="max-w-[34ch] text-lg leading-snug">{t.hero.deck}</p>
          <div className="grid gap-px max-[1400px]:sm:grid-cols-2 min-[1400px]:mt-7">
            <DownloadLink platform="windows" label={t.hero.windows} primary />
            <DownloadLink platform="android" label={t.hero.android} />
          </div>
        </div>
      </div></div>

      <div>
        <div className="wrap swiss meta mb-3 max-md:grid-cols-2">
          <span className="md:col-span-3">{t.hero.device}</span>
          <span className="max-md:text-right md:col-span-9">{t.hero.provider}</span>
        </div>
        <div className="border-y border-line-strong">
          <div className="relative h-52 md:h-60">
            <Wire on={encrypted} gate={gate} />
            <button
              ref={gate}
              type="button"
              aria-pressed={encrypted}
              aria-label={t.hero.connect}
              aria-describedby="hero-hint"
              onClick={() => setEncrypted(!encrypted)}
              className="lynx absolute top-1/2 left-1/2 -mt-16 -ml-16 size-32 overflow-hidden rounded-[27%] bg-canvas md:left-[25.5%] md:-mt-22 md:-ml-22 md:size-44"
            >
              <img src="/lynx.png" alt="" width="176" height="176" className="size-full" />
            </button>
          </div>
        </div>
        <div className="wrap swiss mt-4 gap-y-3 text-sm text-muted">
          <p className="font-mono text-xs leading-5 md:col-span-3 md:pr-6">{t.hero.note}</p>
          <p id="hero-hint" aria-live="polite" className="text-ink max-md:order-first md:col-span-5">{encrypted ? t.hero.hintOn : t.hero.hintOff}</p>
          <p className="font-mono text-xs leading-5 md:col-span-4 md:text-right">
            {t.hero.ip} <span className={`transition-colors duration-500 ${encrypted ? 'text-signal' : 'text-ink'}`}>{encrypted ? '198.51.100.7' : '203.0.113.24'}</span>
          </p>
        </div>
      </div>
    </section>
  );
}
