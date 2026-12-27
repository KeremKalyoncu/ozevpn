# ozevpn.tech

Vite + React + Tailwind. `npm run build` prerenders the page into `../docs`, which GitHub Pages serves from `main`; commit `docs/index.html` and `docs/app/` together with the source.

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
| Colours and fonts | `@theme` in `src/globals.css`; the scene and the globe repeat the signal colour |
| Scroll scene | `src/components/PinnedEncryptionStory.tsx` |
| Globe and cities | `src/components/GlobalNetworkGlobe.tsx` |

Rules: every figure on the page has a source (`docs/VERIFICATION.md`, the GitHub API or a formula in `src/lib/geo.ts`). No invented node counts, server loads or audits. Fonts are bundled; the only outside request is the GitHub release API. `prefers-reduced-motion` turns off smooth scrolling, the pinned scene and the hover effects.
