import { fileURLToPath, URL } from 'node:url'
import { defineConfig } from 'vitest/config'
import vue from '@vitejs/plugin-vue'

export default defineConfig({
  plugins: [vue()],
  resolve: { alias: { '@': fileURLToPath(new URL('./src', import.meta.url)) } },
  server: {
    host: '0.0.0.0',
    port: 5173,
    proxy: { '/api': { target: 'http://127.0.0.1:50007', changeOrigin: false } },
  },
  build: { chunkSizeWarningLimit: 600 },
  test: { environment: 'jsdom', globals: true, include: ['src/**/*.test.ts'] },
})
