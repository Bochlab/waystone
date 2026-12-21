import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'
import tailwindcss from '@tailwindcss/vite'

const backend = 'http://localhost:8080'
const routes = { '^/(api|auth|s)/': backend }

export default defineConfig({
  plugins: [react(), tailwindcss()],
  // Resolver misses return Go's embedded index. Only preview serves built assets locally.
  server: { proxy: { ...routes, '/assets/': backend } },
  preview: { proxy: routes },
})
