import { useRef, type ReactNode } from 'react';
import { gsap, prefersStill, useGSAP } from '../lib/motion';

/** Leans its content toward the mouse, with weight: no spring, no overshoot. */
export function Magnetic({ children }: { children: ReactNode }) {
  const root = useRef<HTMLDivElement>(null);
  useGSAP(() => {
    const node = root.current;
    if (!node || prefersStill()) return;
    const x = gsap.quickTo(node, 'x', { duration: 1, ease: 'expo.out' });
    const y = gsap.quickTo(node, 'y', { duration: 1, ease: 'expo.out' });
    const move = (event: PointerEvent) => {
      if (event.pointerType !== 'mouse') return;
      const box = node.getBoundingClientRect();
      x((event.clientX - box.left - box.width / 2) * 0.2);
      y((event.clientY - box.top - box.height / 2) * 0.2);
    };
    const rest = () => {
      x(0);
      y(0);
    };
    node.addEventListener('pointermove', move);
    node.addEventListener('pointerleave', rest);
    return () => {
      node.removeEventListener('pointermove', move);
      node.removeEventListener('pointerleave', rest);
    };
  });
  return <div ref={root} className="inline-block">{children}</div>;
}
