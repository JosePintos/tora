import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

// https://vite.dev/config/
export default defineConfig({
  plugins: [react()],
  server: {
    // Forward GraphQL calls to the Go API. The browser only ever talks to the
    // Vite origin, so it's same-origin and the API needs no CORS setup in dev.
    proxy: {
      '/query': 'http://localhost:8080',
    },
  },
})
