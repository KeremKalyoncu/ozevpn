import { useEffect, useRef } from 'react';
import { scramble } from '../lib/cipher';
import { prefersStill } from '../lib/motion';

const DURATION = 180;

/** Text that turns to cipher and settles again when its link or button is hovered. */
export function Cipher({ children }: { children: string }) {
  const real = useRef<HTMLSpanElement>(null);
  const noise = useRef<HTMLSpanElement>(null);

  useEffect(() => {
    const text = real.current;
    const cover = noise.current;
    const host = text?.closest('a, button');
    if (!text || !cover || !host) return;
    let frame = 0;
    const settle = () => {
      cancelAnimationFrame(frame);
      text.style.opacity = '';
      cover.textContent = '';
    };
    const run = () => {
      if (prefersStill()) return;
      cancelAnimationFrame(frame);
      const start = performance.now();
      text.style.opacity = '0';
      const step = (now: number) => {
        const progress = (now - start) / DURATION;
        if (progress >= 1) return settle();
        cover.textContent = scramble(children, progress, Math.floor(now / 40));
        frame = requestAnimationFrame(step);
      };
      frame = requestAnimationFrame(step);
    };
    host.addEventListener('pointerenter', run);
    host.addEventListener('focus', run);
    return () => {
      settle();
      host.removeEventListener('pointerenter', run);
      host.removeEventListener('focus', run);
    };
  }, [children]);

  return (
    <span className="relative inline-block whitespace-nowrap">
      <span ref={real}>{children}</span>
      <span ref={noise} aria-hidden="true" className="absolute inset-0 overflow-hidden" />
    </span>
  );
}
