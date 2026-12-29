# ozevpn.tech

Vite + React + Tailwind. `npm run build` prerenders `/` (TR), `/en/` (EN), `llms.txt`, `llms-full.txt` and `sitemap.xml` into `../docs`, which GitHub Pages serves from `main`; commit `docs/` output together with the source.

```powershell
npm install
npm run dev      # http://localhost:5173
npm test
npm run build
npm run preview  # the built page
```

| What | Where |
| :--- | :--- |
| Texts (TR and EN, same keys; a test checks it) | `src/lib/copy.ts` |
| Dark colours and fonts | `@theme` in `src/globals.css`; the scene and the globe repeat the signal colour |
| Light colours of the middle part | `src/lib/tone.ts` |
| Packet inspector (bytes, curtain) | `src/lib/packet.ts`, `src/components/PacketInspector.tsx` |
| Scroll scene | `src/components/PinnedEncryptionStory.tsx` |
| Globe and cities | `src/components/GlobalNetworkGlobe.tsx` |
| SEO, structured data and `llms.txt` | `src/lib/seo.ts`, `scripts/build.mjs` |

Look: monumental type at the left edge of a 12-column grid, matte surfaces, 1px lines, square corners. No section numbers or technical labels that say nothing, no pills, glow, glass, icon boxes or rows of equal cards; motion uses `expo` curves without bounce.

Rules: every figure on the page has a source (`docs/VERIFICATION.md`, the GitHub API or a formula in `src/lib/geo.ts`). No invented node counts, server loads or audits. The packet bytes are real and a test decrypts them. Fonts are bundled; the only outside request is the GitHub release API. `prefers-reduced-motion` turns off smooth scrolling, the pinned scene, the colour change and the hover effects.
