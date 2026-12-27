import createGlobe, { type Globe } from 'cobe';
import { useEffect, useRef, useState, type PointerEvent } from 'react';
import { distanceKm, facing, fibreFloorMs, nearestTurn, project, type Place } from '../lib/geo';
import { gsap, prefersStill, whileVisible } from '../lib/motion';
import { useSite } from '../lib/site';
import { SectionHead } from './SectionHead';

type City = { place: Place; centre: string; tor: string | null };
// Data centre codes are Cloudflare's; Tor countries are the ones the app offers.
const CITIES: City[] = [
  { place: [41.01, 28.98], centre: 'IST', tor: null },
  { place: [47.38, 8.54], centre: 'ZRH', tor: 'CH' },
  { place: [50.11, 8.68], centre: 'FRA', tor: 'DE' },
  { place: [35.68, 139.69], centre: 'NRT', tor: null },
  { place: [40.71, -74.01], centre: 'EWR', tor: 'US' },
];
const HOME = CITIES[0]!.place;
const SIGNAL: [number, number, number] = [0, 1, 0.58];
const SCALE = 1.12;
const RADIUS = 0.4 * SCALE;
const degrees = ([lat, lng]: Place) => `${Math.abs(lat).toFixed(2)}${lat < 0 ? 'S' : 'N'} ${Math.abs(lng).toFixed(2)}${lng < 0 ? 'W' : 'E'}`;
const list = (place: Place): [number, number] => [place[0], place[1]];

/** Small print on a plate of the page's colour, so the map cannot run through it. */
const label = (ctx: CanvasRenderingContext2D, text: string, x: number, y: number) => {
  const color = ctx.fillStyle;
  ctx.fillStyle = '#0c0d0e';
  ctx.fillRect(x - 6, y - 13, ctx.measureText(text).width + 12, 19);
  ctx.fillStyle = color;
  ctx.fillText(text, x, y);
};

/** The survey drawing over the globe: graticule, exit points, and a cross-hair on the chosen one. */
function survey(ctx: CanvasRenderingContext2D, size: number, phi: number, theta: number, active: number) {
  const at = (place: Place) => {
    const p = project(place, phi, theta);
    return { x: size * (0.5 + p.x * RADIUS), y: size * (0.5 - p.y * RADIUS), near: p.z > 0 };
  };
  const trace = (point: (step: number) => Place, steps: number) => {
    let down = false;
    for (let i = 0; i <= steps; i++) {
      const { x, y, near } = at(point(i));
      if (near && down) ctx.lineTo(x, y);
      else if (near) ctx.moveTo(x, y);
      down = near;
    }
  };
  ctx.clearRect(0, 0, size, size);
  ctx.lineWidth = 1;
  ctx.strokeStyle = 'rgba(236,235,229,0.13)';
  ctx.beginPath();
  for (let lng = -180; lng < 180; lng += 15) trace((i) => [-75 + i * 5, lng], 30);
  for (let lat = -75; lat <= 75; lat += 15) trace((i) => [lat, i * 5], 72);
  ctx.stroke();
  ctx.strokeStyle = 'rgba(236,235,229,0.4)';
  ctx.beginPath();
  ctx.arc(size / 2, size / 2, size * RADIUS, 0, Math.PI * 2);
  ctx.stroke();

  ctx.font = '500 12px "JetBrains Mono", monospace';
  CITIES.forEach((city, i) => {
    const { x, y, near } = at(city.place);
    if (!near) return;
    const chosen = i === active;
    ctx.strokeStyle = ctx.fillStyle = chosen ? '#00ff94' : '#ecebe5';
    const arm = chosen ? size : 7;
    ctx.globalAlpha = chosen ? 0.45 : 1;
    ctx.beginPath();
    ctx.moveTo(x - arm, y);
    ctx.lineTo(x + arm, y);
    ctx.moveTo(x, y - arm);
    ctx.lineTo(x, y + arm);
    ctx.stroke();
    ctx.globalAlpha = 1;
    if (chosen) {
      ctx.strokeRect(x - 9, y - 9, 18, 18);
      label(ctx, `${city.centre}  ${degrees(city.place)}`, x + 22, y - 16);
    } else if (active !== 2 || city.centre !== 'ZRH') label(ctx, city.centre, x + 16, y + 20);
  });
}

export function GlobalNetworkGlobe() {
  const { t, lang } = useSite();
  const [active, setActive] = useState(2);
  const canvas = useRef<HTMLCanvasElement>(null);
  const overlay = useRef<HTMLCanvasElement>(null);
  const chosen = useRef(2);
  const view = useRef({ ...facing(CITIES[2]!.place), arc: 1 });
  const target = useRef(CITIES[2]!.place);
  const drag = useRef<{ x: number; phi: number } | null>(null);
  const paint = useRef<() => void>(() => {});
  const figures = useRef({ km: distanceKm(HOME, CITIES[2]!.place) });
  const kmText = useRef<HTMLElement>(null);
  const msText = useRef<HTMLElement>(null);

  useEffect(() => {
    const node = canvas.current;
    const lines = overlay.current;
    const ctx = lines?.getContext('2d');
    if (!node || !lines || !ctx) return;
    let globe: Globe | null = null;
    let size = lines.clientWidth;
    const sharp = Math.min(2, window.devicePixelRatio || 1);
    // The globe fills the screen, so its pixels are capped; the drawing on top stays sharp.
    const ratio = Math.min(sharp, 1500 / size);
    try {
      globe = createGlobe(node, {
        devicePixelRatio: ratio,
        width: size,
        height: size,
        phi: view.current.phi,
        theta: view.current.theta,
        dark: 1,
        diffuse: 1.1,
        mapSamples: size < 900 ? 16000 : 36000,
        mapBrightness: 2.6,
        baseColor: [0.2, 0.205, 0.2],
        markerColor: SIGNAL,
        glowColor: [0.047, 0.051, 0.055],
        arcColor: SIGNAL,
        arcWidth: 0.35,
        arcHeight: 0.28,
        scale: SCALE,
        markers: [],
        markerElevation: 0,
        arcs: [],
      });
    } catch {
      // No WebGL: the drawing, the list and the figures carry the same information.
    }
    paint.current = () => {
      const { phi, theta, arc } = view.current;
      const place = target.current;
      globe?.update({
        phi,
        theta,
        width: size,
        height: size,
        arcs: place === HOME ? [] : [{ from: list(HOME), to: list(place), progress: arc }],
      });
      survey(ctx, size, phi, theta, chosen.current);
    };
    const resize = new ResizeObserver(() => {
      size = lines.clientWidth;
      lines.width = lines.height = size * sharp;
      ctx.setTransform(sharp, 0, 0, sharp, 0, 0);
      paint.current();
    });
    resize.observe(lines);
    const tick = () => paint.current();
    const stopWatching = whileVisible(node, (visible) => (visible ? gsap.ticker.add(tick) : gsap.ticker.remove(tick)));
    return () => {
      stopWatching();
      resize.disconnect();
      gsap.ticker.remove(tick);
      globe?.destroy();
    };
  }, []);

  const write = () => {
    const number = (value: number, digits = 0) => value.toLocaleString(lang, { maximumFractionDigits: digits });
    if (kmText.current) kmText.current.textContent = `${number(figures.current.km)} km`;
    if (msText.current) msText.current.textContent = `${number(fibreFloorMs(figures.current.km), 1)} ms`;
  };
  useEffect(write);

  const go = (index: number) => {
    const city = CITIES[index];
    if (!city) return;
    setActive(index);
    chosen.current = index;
    target.current = city.place;
    const still = prefersStill();
    const { phi, theta } = facing(city.place);
    gsap.to(view.current, { phi: nearestTurn(view.current.phi, phi), theta, duration: still ? 0 : 2.4, ease: 'expo.inOut', overwrite: true });
    gsap.fromTo(view.current, { arc: 0 }, { arc: 1, duration: still ? 0 : 2, delay: still ? 0 : 0.6, ease: 'expo.inOut', overwrite: 'auto' });
    gsap.to(figures.current, { km: distanceKm(HOME, city.place), duration: still ? 0 : 2, ease: 'expo.out', overwrite: true, onUpdate: write });
  };

  const move = (event: PointerEvent<HTMLCanvasElement>) => {
    if (drag.current) view.current.phi = drag.current.phi + (event.clientX - drag.current.x) / 480;
  };
  const city = CITIES[active]!;

  return (
    <section id="network" aria-labelledby="network-title" className="relative overflow-hidden pt-28 md:pt-48">
      <div className="pointer-events-none relative z-10">
        <SectionHead index="03" label={t.network.label} id="network-title" title={t.network.title} />
      </div>
      <div className="relative h-[118vw] md:h-[68vw]">
        <div className="absolute top-1/2 left-1/2 aspect-square w-[150vw] -translate-x-1/2 -translate-y-1/2 md:w-[108vw]">
          {/* cobe wraps its canvas in an element of its own. */}
          <div className="absolute inset-0"><canvas ref={canvas} aria-hidden="true" className="size-full" /></div>
          <canvas
            ref={overlay}
            role="img"
            aria-label={t.network.globe}
            onPointerDown={(event) => {
              gsap.killTweensOf(view.current, 'phi,theta');
              drag.current = { x: event.clientX, phi: view.current.phi };
              event.currentTarget.setPointerCapture(event.pointerId);
            }}
            onPointerMove={move}
            onPointerUp={() => (drag.current = null)}
            onPointerCancel={() => (drag.current = null)}
            className="absolute inset-0 size-full cursor-grab touch-pan-y active:cursor-grabbing"
          />
        </div>
      </div>

      <div className="relative z-10 border-t border-line-strong bg-canvas">
        <div role="group" aria-label={t.network.choose} className="wrap grid md:grid-cols-5">
          {t.network.cities.map((name, i) => (
            <button
              key={i}
              type="button"
              aria-pressed={i === active}
              onClick={() => go(i)}
              className={`group flex items-baseline justify-between border-b border-line py-3 text-left transition-colors duration-500 hover:text-ink md:block md:border-b-0 md:border-l md:py-6 md:pl-4 ${i === active ? 'text-signal hover:text-signal' : 'text-muted'}`}
            >
              <span className="block text-4xl leading-none font-medium tracking-[-0.05em] md:text-[clamp(2.6rem,5.4vw,6rem)]">{CITIES[i]!.centre}</span>
              <span className="mt-3 block font-mono text-xs">{name}</span>
            </button>
          ))}
        </div>
        <div className="wrap swiss gap-y-10 border-t border-line pt-6">
          <p className="lead md:col-span-4 md:pr-6">{t.network.lead}</p>
          <div className="md:col-span-8">
          <dl aria-live="polite" className="grid grid-cols-2 gap-x-6 gap-y-6 md:grid-cols-4">
            <div>
              <dt className="meta">{t.network.from}</dt>
              <dd ref={kmText} className="mt-3 text-3xl tracking-tight tabular-nums" />
            </div>
            <div>
              <dt className="meta">{t.network.floor}</dt>
              <dd ref={msText} className="mt-3 text-3xl tracking-tight tabular-nums" />
            </div>
            <div className="col-span-2">
              <dt className="meta">{t.network.route}</dt>
              <dd className="mt-3 text-xl leading-snug tracking-tight">
                {t.network.warp}
                {city.tor && <span className="block">{t.network.tor} · {city.tor}</span>}
              </dd>
            </div>
          </dl>
          <p className="mt-6 font-mono text-xs leading-relaxed text-muted">{t.network.note}</p>
          </div>
        </div>
      </div>
    </section>
  );
}
