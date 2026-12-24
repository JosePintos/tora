import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

// https://vite.dev/config/
export default defineConfig({
  plugins: [react()],
  build: {
    // Never embed a font in the CSS: the Content Security Policy blocks `data:`
    // addresses. Everything else keeps Vite's default size limit.
    assetsInlineLimit: (file) => (/\.woff2?$/.test(file) ? false : undefined),
  },
  server: {
    // Forward GraphQL calls to the Go API. The browser only ever talks to the
    // Vite origin, so it's same-origin and the API needs no CORS setup in dev.
    // Set TORA_API_URL to point at an API on another host or port. This only
    // affects `vite dev`: a production build calls /query on its own origin,
    // so the deployment must route /query to the API.
    proxy: {
      '/query': process.env.TORA_API_URL ?? 'http://localhost:8080',
    },
  },
})
