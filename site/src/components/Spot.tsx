import type { PointerEvent, ReactNode } from 'react';

const follow = (event: PointerEvent<HTMLDivElement>) => {
  const box = event.currentTarget.getBoundingClientRect();
  event.currentTarget.style.setProperty('--x', `${event.clientX - box.left}px`);
  event.currentTarget.style.setProperty('--y', `${event.clientY - box.top}px`);
};

/** A card whose border lights up under the pointer. */
export function Spot({ children, className = '' }: { children: ReactNode; className?: string }) {
  return (
    <div onPointerMove={follow} className={`spot ${className}`}>
      {children}
    </div>
  );
}
