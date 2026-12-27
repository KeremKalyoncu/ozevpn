import { useEffect, useRef } from 'react';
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
function Wire({ on }: { on: boolean }) {
  const canvas = useRef<HTMLCanvasElement>(null);
  const reach = useRef({ value: 0 });
  const redraw = useRef<() => void>(() => {});

  useEffect(() => {
    const still = prefersStill();
    gsap.to(reach.current, {
      value: on ? 1 : 0,
      duration: still ? 0 : 1.1,
      ease: 'power2.out',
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
      const size = width < 640 ? 14 : 18;
      ctx.clearRect(0, 0, width, height);
      ctx.font = `500 ${size}px "JetBrains Mono", monospace`;
      ctx.textBaseline = 'middle';
      const cell = ctx.measureText('0').width;
      const middle = width / 2;
      const front = middle + reach.current.value * (middle + cell);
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
        ctx.fillStyle = 'rgba(238,243,241,0.62)';
        ctx.fillText(plain, x0, y);
        if (tail) {
          ctx.fillStyle = row.direct ? 'rgba(238,243,241,0.62)' : 'rgba(238,243,241,0.95)';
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
  }, []);

  return <canvas ref={canvas} aria-hidden="true" className="wire absolute inset-0 size-full" />;
}

export function HeroTunnel() {
  const { t, encrypted, setEncrypted } = useSite();
  return (
    <section id="top" aria-labelledby="hero-title" className="relative flex min-h-svh flex-col justify-between gap-8 pt-28 pb-10 md:pt-32">
      <h1 id="hero-title" className="wrap text-[clamp(2.6rem,9.2vw,9.25rem)] leading-[0.92] font-medium tracking-[-0.05em]">
        {t.hero.lines.map((line) => (
          <span key={line} className="mask">
            <span>{line}</span>
          </span>
        ))}
      </h1>

      <div>
        <div className="wrap mb-3 flex justify-between gap-6 text-sm text-muted">
          <span>{t.hero.device}</span>
          <span className="text-right">{t.hero.provider}</span>
        </div>
        <div className="relative h-52 border-y border-line md:h-60">
          <Wire on={encrypted} />
          <button
            type="button"
            aria-pressed={encrypted}
            aria-label={t.hero.connect}
            aria-describedby="hero-hint"
            onClick={() => setEncrypted(!encrypted)}
            className="lynx absolute top-1/2 left-1/2 -mt-16 -ml-16 size-32 overflow-hidden rounded-[27%] border border-line-strong bg-canvas md:-mt-22 md:-ml-22 md:size-44"
          >
            <img src="/lynx.png" alt="" width="176" height="176" className="size-full" />
          </button>
        </div>
        <p id="hero-hint" aria-live="polite" className="wrap mt-3 text-center text-sm text-muted">
          {encrypted ? t.hero.hintOn : t.hero.hintOff}
        </p>
      </div>

      <div className="wrap grid items-end gap-8 lg:grid-cols-[1.3fr_1fr]">
        <div>
          <p className="lead">{t.hero.deck}</p>
          <div className="mt-6 flex flex-wrap gap-3">
            <DownloadLink platform="windows" label={t.hero.windows} primary />
            <DownloadLink platform="android" label={t.hero.android} />
          </div>
        </div>
        <div>
          <dl className="grid grid-cols-2 gap-6 border-t border-line pt-4 font-mono">
            <div>
              <dt className="font-sans text-sm text-muted">{t.hero.ip}</dt>
              <dd className={`mt-1 text-base transition-colors sm:text-lg ${encrypted ? 'text-signal' : ''}`}>{encrypted ? '198.51.100.7' : '203.0.113.24'}</dd>
            </div>
            <div>
              <dt className="font-sans text-sm text-muted">{t.hero.state}</dt>
              <dd className={`mt-1 text-base transition-colors sm:text-lg ${encrypted ? 'text-signal' : ''}`}>
                {encrypted ? t.hero.sealed : t.hero.open}
              </dd>
            </div>
          </dl>
          <p className="mt-4 text-sm text-muted">{t.hero.note}</p>
        </div>
      </div>
    </section>
  );
}
