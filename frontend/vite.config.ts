import react from '@vitejs/plugin-react'
import tailwindcss from '@tailwindcss/vite'
import { loadEnv } from 'vite'
import { defineConfig } from 'vitest/config'

// Pengembangan: klien memakai alamat relatif /api/v1; /api diteruskan ke API_TARGET
// (.env.local). Bila kosong, ke mock Prism di port 4010.
export default defineConfig(({ mode }) => {
  const env = loadEnv(mode, process.cwd(), '')
  return {
    plugins: [react(), tailwindcss()],
    server: {
      port: 5173,
      proxy: {
        '/api': { target: env.API_TARGET || 'http://localhost:4010', changeOrigin: true },
      },
    },
    test: {
      environment: 'jsdom',
      setupFiles: ['./src/test/setup.ts'],
      // fetch milik Node tidak menerima alamat relatif; tes memakai alamat mutlak.
      env: { VITE_API_URL: 'http://localhost' },
    },
  }
})
