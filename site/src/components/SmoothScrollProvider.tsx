import Lenis from 'lenis';
import 'lenis/dist/lenis.css';
import { createContext, use, useEffect, useState, type ReactNode } from 'react';
import { gsap, prefersStill, ScrollTrigger } from '../lib/motion';

const LenisContext = createContext<Lenis | null>(null);
export const useLenis = () => use(LenisContext);

/** Inertial scrolling, driven by the GSAP ticker so pinned scenes stay in step. */
export function SmoothScrollProvider({ children }: { children: ReactNode }) {
  const [lenis, setLenis] = useState<Lenis | null>(null);

  useEffect(() => {
    // Late fonts change the page height, and with it every trigger position.
    void document.fonts.ready.then(() => ScrollTrigger.refresh());
    if (prefersStill()) return;
    const instance = new Lenis({ anchors: { offset: -80 }, lerp: 0.11 });
    const tick = (seconds: number) => instance.raf(seconds * 1000);
    instance.on('scroll', ScrollTrigger.update);
    gsap.ticker.add(tick);
    gsap.ticker.lagSmoothing(0);
    setLenis(instance);
    return () => {
      gsap.ticker.remove(tick);
      instance.destroy();
    };
  }, []);

  return <LenisContext value={lenis}>{children}</LenisContext>;
}
