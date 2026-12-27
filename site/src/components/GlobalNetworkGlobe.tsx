import createGlobe, { type Globe } from 'cobe';
import { useEffect, useRef, useState, type PointerEvent } from 'react';
import { distanceKm, facing, fibreFloorMs, nearestTurn, type Place } from '../lib/geo';
import { gsap, prefersStill, whileVisible } from '../lib/motion';
import { useSite } from '../lib/site';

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
const list = (place: Place): [number, number] => [place[0], place[1]];

export function GlobalNetworkGlobe() {
  const { t, lang } = useSite();
  const [active, setActive] = useState(2);
  const canvas = useRef<HTMLCanvasElement>(null);
  const view = useRef({ ...facing(CITIES[2]!.place), arc: 1 });
  const target = useRef(CITIES[2]!.place);
  const drag = useRef<{ x: number; phi: number } | null>(null);
  const paint = useRef<() => void>(() => {});
  const figures = useRef({ km: distanceKm(HOME, CITIES[2]!.place) });
  const kmText = useRef<HTMLElement>(null);
  const msText = useRef<HTMLElement>(null);

  useEffect(() => {
    const node = canvas.current;
    if (!node) return;
    let globe: Globe | null = null;
    let size = node.clientWidth;
    const ratio = Math.min(2, window.devicePixelRatio || 1);
    try {
      globe = createGlobe(node, {
        devicePixelRatio: ratio,
        width: size * ratio,
        height: size * ratio,
        phi: view.current.phi,
        theta: view.current.theta,
        dark: 1,
        diffuse: 1.1,
        mapSamples: size < 420 ? 11000 : 18000,
        mapBrightness: 5,
        baseColor: [0.32, 0.38, 0.42],
        markerColor: SIGNAL,
        glowColor: [0.05, 0.11, 0.1],
        arcColor: SIGNAL,
        arcWidth: 0.6,
        arcHeight: 0.28,
        scale: 1.12,
        markers: CITIES.map((city) => ({ location: list(city.place), size: 0.035 })),
        arcs: [],
      });
    } catch {
      // No WebGL: the list and the figures beside it carry the same information.
      return;
    }
    paint.current = () => {
      const { phi, theta, arc } = view.current;
      const place = target.current;
      globe?.update({
        phi,
        theta,
        width: size * ratio,
        height: size * ratio,
        arcs: place === HOME ? [] : [{ from: list(HOME), to: list(place), progress: arc }],
      });
    };
    const resize = new ResizeObserver(() => {
      size = node.clientWidth;
      paint.current();
    });
    resize.observe(node);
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
    target.current = city.place;
    const still = prefersStill();
    const { phi, theta } = facing(city.place);
    gsap.to(view.current, { phi: nearestTurn(view.current.phi, phi), theta, duration: still ? 0 : 1.5, ease: 'power3.inOut', overwrite: true });
    gsap.fromTo(view.current, { arc: 0 }, { arc: 1, duration: still ? 0 : 1.6, delay: still ? 0 : 0.35, ease: 'power2.inOut', overwrite: 'auto' });
    gsap.to(figures.current, { km: distanceKm(HOME, city.place), duration: still ? 0 : 1.2, ease: 'power2.out', overwrite: true, onUpdate: write });
  };

  const move = (event: PointerEvent<HTMLCanvasElement>) => {
    if (drag.current) view.current.phi = drag.current.phi + (event.clientX - drag.current.x) / 180;
  };
  const city = CITIES[active]!;

  return (
    <section id="network" aria-labelledby="network-title" className="border-t border-line py-24 md:py-36">
      <div className="wrap grid gap-12 lg:grid-cols-[1.15fr_1fr] lg:items-center">
        <canvas
          ref={canvas}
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
          className="mx-auto aspect-square w-full max-w-[42rem] cursor-grab touch-pan-y active:cursor-grabbing max-lg:order-last"
        />
        <div>
          <h2 id="network-title" className="title">{t.network.title}</h2>
          <p className="lead mt-6">{t.network.lead}</p>
          <div role="group" aria-label={t.network.choose} className="mt-8 border-t border-line">
            {t.network.cities.map((name, i) => (
              <button
                key={name}
                type="button"
                aria-pressed={i === active}
                onClick={() => go(i)}
                className={`flex min-h-13 w-full items-center justify-between border-b border-line text-left text-lg transition-[color,padding] duration-300 ease-out-expo hover:pl-3 hover:text-ink ${i === active ? 'pl-3 text-signal' : 'text-muted'}`}
              >
                {name}
                <span className="font-mono text-sm">{CITIES[i]!.centre}</span>
              </button>
            ))}
          </div>
          <dl aria-live="polite" className="mt-8 grid grid-cols-2 gap-x-6 gap-y-5">
            <div>
              <dt className="text-sm text-muted">{t.network.from}</dt>
              <dd ref={kmText} className="mt-1 font-mono text-xl tabular-nums" />
            </div>
            <div>
              <dt className="text-sm text-muted">{t.network.floor}</dt>
              <dd ref={msText} className="mt-1 font-mono text-xl tabular-nums" />
            </div>
            <div className="col-span-2">
              <dt className="text-sm text-muted">{t.network.route}</dt>
              <dd className="mt-1 font-mono text-base">
                {t.network.warp}
                {city.tor && <span className="block text-signal">{t.network.tor} · {city.tor}</span>}
              </dd>
            </div>
          </dl>
          <p className="mt-6 max-w-[52ch] text-sm text-muted">{t.network.note}</p>
        </div>
      </div>
    </section>
  );
}
