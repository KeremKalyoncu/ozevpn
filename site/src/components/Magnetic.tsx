import { motion, useMotionValue, useReducedMotion, useSpring } from 'framer-motion';
import type { PointerEvent, ReactNode } from 'react';

const SPRING = { stiffness: 260, damping: 18, mass: 0.4 };

/** Leans its content toward the mouse. */
export function Magnetic({ children }: { children: ReactNode }) {
  const still = useReducedMotion();
  const x = useSpring(useMotionValue(0), SPRING);
  const y = useSpring(useMotionValue(0), SPRING);
  const move = (event: PointerEvent<HTMLDivElement>) => {
    if (still || event.pointerType !== 'mouse') return;
    const box = event.currentTarget.getBoundingClientRect();
    x.set((event.clientX - box.left - box.width / 2) * 0.28);
    y.set((event.clientY - box.top - box.height / 2) * 0.28);
  };
  const rest = () => {
    x.set(0);
    y.set(0);
  };
  return (
    <motion.div className="inline-block" style={{ x, y }} onPointerMove={move} onPointerLeave={rest}>
      {children}
    </motion.div>
  );
}
