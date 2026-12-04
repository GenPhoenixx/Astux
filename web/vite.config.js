import { defineConfig } from 'vite';
import { svelte } from '@sveltejs/vite-plugin-svelte';

// En dev : `npm run dev` (port 5173) + `go run .` dans server/ (port 8080).
// Si le port 8080 est pris : `PORT=8099 go run .` et `API=http://localhost:8099 npm run dev`.
// En prod : le build part dans server/dist, embarqué dans le binaire Go (embed.FS).
const api = process.env.API ?? 'http://localhost:8080';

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
