const GLYPHS = '0123456789ABCDEF#%$&';

/** A stable cipher glyph for a position; `turn` changes it over time. */
export function glyph(index: number, turn = 0): string {
  const mixed = Math.imul(index + 1, 2654435761) ^ Math.imul(turn + 7, 1597334677);
  return GLYPHS.charAt((mixed >>> 9) % GLYPHS.length);
}

/** Text part of the way through settling: progress 0 is all cipher, 1 is all text. */
export function scramble(text: string, progress: number, turn = 0): string {
  const chars = [...text];
  const settled = Math.floor(chars.length * Math.min(1, Math.max(0, progress)));
  return chars.map((char, i) => (i < settled || char === ' ' ? char : glyph(i, turn))).join('');
}
