import { useGSAP } from '@gsap/react';
import gsap from 'gsap';
import { ScrollTrigger } from 'gsap/ScrollTrigger';
import { SplitText } from 'gsap/SplitText';

if (typeof window !== 'undefined') gsap.registerPlugin(ScrollTrigger, SplitText, useGSAP);

export const MOVES = '(prefers-reduced-motion: no-preference)';
export const prefersStill = () => window.matchMedia('(prefers-reduced-motion: reduce)').matches;

/** Calls back when the element enters or leaves the viewport. */
export function whileVisible(element: Element, change: (visible: boolean) => void): () => void {
  const observer = new IntersectionObserver(([entry]) => change(!!entry?.isIntersecting));
  observer.observe(element);
  return () => observer.disconnect();
}

export { gsap, ScrollTrigger, SplitText, useGSAP };
