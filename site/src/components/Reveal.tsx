import { useRef } from 'react';
import { gsap, MOVES, SplitText, useGSAP } from '../lib/motion';

type Props = { as?: 'h2' | 'h3' | 'p'; id?: string; className?: string; children: string };

/** Text that rises line by line out of an invisible mask when it comes into view. */
export function Reveal({ as: Tag = 'h2', id, className, children }: Props) {
  const root = useRef<HTMLHeadingElement & HTMLParagraphElement>(null);
  useGSAP(
    () => {
      const media = gsap.matchMedia();
      media.add(MOVES, () => {
        const split = SplitText.create(root.current, {
          type: 'lines',
          mask: 'lines',
          linesClass: 'line',
          aria: 'none',
          autoSplit: true,
          onSplit: ({ lines }) =>
            gsap.from(lines, {
              yPercent: 130, duration: 1.4, ease: 'expo.out', stagger: 0.1,
              scrollTrigger: { trigger: root.current, start: 'top 86%', once: true },
            }),
        });
        return () => split.revert();
      });
      return () => media.revert();
    },
    { dependencies: [children], revertOnUpdate: true },
  );
  // The split rewrites the element's children, so new text gets a new element.
  return <Tag key={children} ref={root} id={id} className={className}>{children}</Tag>;
}
