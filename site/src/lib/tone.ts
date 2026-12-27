import { gsap, MOVES, ScrollTrigger } from './motion';

/** The page's colours while the light part is on screen; the dark ones are in globals.css. */
const BONE = {
  '--color-canvas': '#f2f1ec',
  '--color-surface': '#e6e4dc',
  '--color-raise': '#d6d3c8',
  '--color-grid': 'rgba(10, 10, 10, 0.07)',
  '--color-line': 'rgba(10, 10, 10, 0.18)',
  '--color-line-strong': 'rgba(10, 10, 10, 0.5)',
  '--color-ink': '#0a0a0a',
  '--color-muted': '#55564f',
  '--color-signal': '#00613a',
  '--color-on-signal': '#f2f1ec',
};

/** Turns the whole page to bone while `section` fills the screen. Returns the undo. */
export function flipTone(section: HTMLElement): () => void {
  const media = gsap.matchMedia();
  media.add(MOVES, () => {
    const page = document.documentElement;
    const style = getComputedStyle(page);
    const dark = Object.fromEntries(Object.keys(BONE).map((name) => [name, style.getPropertyValue(name).trim()]));
    ScrollTrigger.create({
      trigger: section,
      start: 'top 55%',
      end: 'bottom 45%',
      onToggle: ({ isActive }) => {
        page.dataset.tone = isActive ? 'bone' : 'dark';
        gsap.to(page, { ...(isActive ? BONE : dark), duration: 1.1, ease: 'expo.out', overwrite: true });
      },
    });
    return () => delete page.dataset.tone;
  });
  // Without motion the section is simply light and the rest stays dark.
  media.add('(prefers-reduced-motion: reduce)', () => {
    gsap.set(section, { ...BONE, backgroundColor: BONE['--color-canvas'], color: BONE['--color-ink'] });
  });
  return () => media.revert();
}
