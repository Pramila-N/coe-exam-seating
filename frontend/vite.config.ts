import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

// The dev server proxies nothing: the frontend talks to the Go API directly
// through VITE_API_BASE_URL. This keeps the two deployables independent.
export default defineConfig({
  plugins: [react()],
  server: {
    port: 5173,
    strictPort: true,
  },
})
