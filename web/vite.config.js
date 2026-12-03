import { defineConfig } from 'vite';
import { svelte } from '@sveltejs/vite-plugin-svelte';

// En dev : `npm run dev` (port 5173) + `go run .` dans server/ (port 8080).
// En prod : le build part dans server/dist, embarqué dans le binaire Go (embed.FS).
const api = 'http://localhost:8080';

export default defineConfig({
  plugins: [svelte()],
  build: {
    outDir: '../server/dist',
    emptyOutDir: true,
  },
  server: {
    proxy: {
      '/healthz': api,
      '/api': api,
      '/signal': { target: api, ws: true },
    },
  },
});
