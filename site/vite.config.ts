import tailwindcss from '@tailwindcss/vite';
import react from '@vitejs/plugin-react';
import { defineConfig } from 'vite';

// docs/ is what GitHub Pages serves. It also holds the project documents and
// images, so the build writes beside them and never empties the folder.
export default defineConfig({
  plugins: [react(), tailwindcss()],
  publicDir: '../docs',
  build: { outDir: '../docs', emptyOutDir: false, copyPublicDir: false, assetsDir: 'app' },
});
